package social

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"math/big"
	"slices"
	"strings"
	"sync"
	"time"
)

// issuer là nơi cấp ID token của một provider.
type issuer struct {
	keysURL string
	issuers []string
}

var issuers = map[string]issuer{
	Google:   {"https://www.googleapis.com/oauth2/v3/certs", []string{"https://accounts.google.com", "accounts.google.com"}},
	Apple:    {"https://appleid.apple.com/auth/keys", []string{"https://appleid.apple.com"}},
	Facebook: {"https://www.facebook.com/.well-known/oauth/openid/jwks/", []string{"https://www.facebook.com"}},
}

const (
	clockSkew = time.Minute
	keysTTL   = time.Hour
	// keysRetry giãn cách các lần tải lại khi gặp kid lạ, để token rác không kéo request ra ngoài liên tục.
	keysRetry = time.Minute
)

type keySet struct {
	keys    map[string]*rsa.PublicKey
	fetched time.Time
}

// keyCache giữ khóa công khai của các provider.
type keyCache struct {
	mu   sync.Mutex
	sets map[string]keySet
}

// publicKey trả khóa theo kid; nil là provider không có khóa đó.
func (s *Service) publicKey(ctx context.Context, provider, kid string) (*rsa.PublicKey, error) {
	s.keys.mu.Lock()
	defer s.keys.mu.Unlock()
	set := s.keys.sets[provider]
	age := time.Since(set.fetched)
	if key := set.keys[kid]; key != nil && age < keysTTL {
		return key, nil
	}
	if set.keys != nil && age < keysRetry {
		return set.keys[kid], nil
	}
	keys, err := s.fetchKeys(ctx, issuers[provider].keysURL)
	if err != nil {
		// Còn khóa cũ thì dùng tiếp khi provider tạm lỗi.
		if key := set.keys[kid]; key != nil {
			return key, nil
		}
		return nil, err
	}
	if s.keys.sets == nil {
		s.keys.sets = map[string]keySet{}
	}
	s.keys.sets[provider] = keySet{keys, time.Now()}
	return keys[kid], nil
}

func (s *Service) fetchKeys(ctx context.Context, target string) (map[string]*rsa.PublicKey, error) {
	var doc struct {
		Keys []struct {
			Kty string `json:"kty"`
			Kid string `json:"kid"`
			N   string `json:"n"`
			E   string `json:"e"`
		} `json:"keys"`
	}
	if _, err := s.getJSON(ctx, target, &doc); err != nil {
		return nil, err
	}
	keys := map[string]*rsa.PublicKey{}
	for _, k := range doc.Keys {
		n, errN := base64.RawURLEncoding.DecodeString(k.N)
		e, errE := base64.RawURLEncoding.DecodeString(k.E)
		if k.Kty != "RSA" || errN != nil || errE != nil || len(e) == 0 || len(e) > 4 {
			continue
		}
		keys[k.Kid] = &rsa.PublicKey{N: new(big.Int).SetBytes(n), E: int(new(big.Int).SetBytes(e).Int64())}
	}
	if len(keys) == 0 {
		return nil, errors.New("key set is empty")
	}
	return keys, nil
}

// audience nhận cả dạng chuỗi lẫn mảng.
type audience []string

func (a *audience) UnmarshalJSON(data []byte) error {
	var one string
	if err := json.Unmarshal(data, &one); err == nil {
		*a = audience{one}
		return nil
	}
	return json.Unmarshal(data, (*[]string)(a))
}

func segment(v string, dst any) error {
	data, err := base64.RawURLEncoding.DecodeString(v)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, dst)
}

// idToken kiểm tra chữ ký RS256, issuer, audience và hạn của ID token.
func (s *Service) idToken(ctx context.Context, cfg Provider, token string) (Identity, error) {
	parts := strings.Split(token, ".")
	var header struct {
		Alg string `json:"alg"`
		Kid string `json:"kid"`
	}
	// Chỉ nhận RS256: không để token tự chọn thuật toán.
	if len(parts) != 3 || segment(parts[0], &header) != nil || header.Alg != "RS256" || header.Kid == "" {
		return Identity{}, errToken
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return Identity{}, errToken
	}
	key, err := s.publicKey(ctx, cfg.Provider, header.Kid)
	if err != nil {
		return Identity{}, unavailable(cfg.Provider, err)
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if key == nil || rsa.VerifyPKCS1v15(key, crypto.SHA256, digest[:], signature) != nil {
		return Identity{}, errToken
	}
	var claims struct {
		Issuer   string   `json:"iss"`
		Audience audience `json:"aud"`
		Subject  string   `json:"sub"`
		Expires  float64  `json:"exp"`
		Email    string   `json:"email"`
		// Apple trả chuỗi "true", Google trả bool.
		EmailVerified any    `json:"email_verified"`
		Name          string `json:"name"`
	}
	if segment(parts[1], &claims) != nil {
		return Identity{}, errToken
	}
	client := slices.IndexFunc(claims.Audience, func(a string) bool { return slices.Contains(cfg.ClientIDs, a) })
	expires := time.Unix(int64(claims.Expires), 0)
	if !slices.Contains(issuers[cfg.Provider].issuers, claims.Issuer) || claims.Subject == "" ||
		client < 0 ||
		time.Now().After(expires.Add(clockSkew)) {
		return Identity{}, errToken
	}
	// Facebook không gửi email_verified.
	if cfg.Provider != Facebook && claims.EmailVerified != true && claims.EmailVerified != "true" {
		claims.Email = ""
	}
	return Identity{Subject: claims.Subject, Email: claims.Email,
		EmailVerified: cfg.Provider != Facebook && claims.Email != "", Name: claims.Name, ClientID: claims.Audience[client]}, nil
}
