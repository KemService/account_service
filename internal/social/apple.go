package social

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/security"
)

const appleURL = "https://appleid.apple.com"

var appleIDPattern = regexp.MustCompile(`^[A-Z0-9]{10}$`)

// checkAppleIDs kiểm tra Team ID và Key ID; hai giá trị đi cùng nhau.
func checkAppleIDs(provider string, c Change) error {
	if c.TeamID == "" && c.KeyID == "" {
		if provider == Apple && c.Secret != nil && strings.TrimSpace(*c.Secret) != "" {
			return fault.Validation("team_id", "enter the Team ID and Key ID of the private key")
		}
		return nil
	}
	if provider != Apple {
		return fault.Validation("team_id", "only Apple uses a Team ID and Key ID")
	}
	if !appleIDPattern.MatchString(c.TeamID) {
		return fault.Validation("team_id", "Team ID must be 10 letters and digits")
	}
	if !appleIDPattern.MatchString(c.KeyID) {
		return fault.Validation("key_id", "Key ID must be 10 letters and digits")
	}
	return nil
}

func appleKey(text string) (*ecdsa.PrivateKey, error) {
	block, _ := pem.Decode([]byte(text))
	if block == nil {
		return nil, errors.New("private key is not PEM")
	}
	parsed, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, errors.New("private key is not PKCS#8")
	}
	key, ok := parsed.(*ecdsa.PrivateKey)
	if !ok || key.Curve != elliptic.P256() {
		return nil, errors.New("private key is not P-256")
	}
	return key, nil
}

func validAppleKey(text string) bool {
	if len(text) > maxKeyLen {
		return false
	}
	_, err := appleKey(text)
	return err == nil
}

// appleSecret ký client secret (JWT ES256) sống ngắn cho một lần gọi Apple.
func appleSecret(key *ecdsa.PrivateKey, teamID, keyID, clientID string, now time.Time) (string, error) {
	encode := func(v any) (string, error) {
		data, err := json.Marshal(v)
		return base64.RawURLEncoding.EncodeToString(data), err
	}
	header, err := encode(map[string]string{"alg": "ES256", "kid": keyID})
	if err != nil {
		return "", err
	}
	claims, err := encode(map[string]any{
		"iss": teamID, "iat": now.Unix(), "exp": now.Add(5 * time.Minute).Unix(), "aud": appleURL, "sub": clientID,
	})
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256([]byte(header + "." + claims))
	r, s, err := ecdsa.Sign(rand.Reader, key, digest[:])
	if err != nil {
		return "", err
	}
	// JWT dùng r và s nối nhau, mỗi số 32 byte.
	signature := make([]byte, 64)
	r.FillBytes(signature[:32])
	s.FillBytes(signature[32:])
	return header + "." + claims + "." + base64.RawURLEncoding.EncodeToString(signature), nil
}

// RevokeApple đổi authorization code mới lấy token rồi thu hồi, để app biến mất khỏi Apple ID của người chơi.
// identity là danh tính vừa xác minh. Trả false nếu chưa cấu hình private key.
func (s *Service) RevokeApple(ctx context.Context, identity Identity, code string) (bool, error) {
	cfg, err := s.get(ctx, Apple)
	if err != nil {
		return false, err
	}
	if !cfg.HasSecret || cfg.TeamID == "" || cfg.KeyID == "" {
		return false, nil
	}
	text, err := security.Decrypt(s.key, Apple, cfg.secretEnc)
	if err != nil {
		return false, unavailable(Apple, err)
	}
	key, err := appleKey(text)
	if err != nil {
		return false, unavailable(Apple, err)
	}
	secret, err := appleSecret(key, cfg.TeamID, cfg.KeyID, identity.ClientID, time.Now())
	if err != nil {
		return false, unavailable(Apple, err)
	}

	form := url.Values{"client_id": {identity.ClientID}, "client_secret": {secret}, "grant_type": {"authorization_code"}, "code": {code}}
	var tokens struct {
		RefreshToken string `json:"refresh_token"`
		IDToken      string `json:"id_token"`
	}
	reason, err := s.applePost(ctx, "/auth/token", form, &tokens)
	if reason == "invalid_grant" {
		return false, errToken
	}
	if err != nil {
		return false, unavailable(Apple, err)
	}
	// Nhận trực tiếp từ Apple qua TLS nên chỉ cần đọc, không phải kiểm tra chữ ký.
	var claims struct {
		Subject string `json:"sub"`
	}
	if parts := strings.Split(tokens.IDToken, "."); len(parts) != 3 || segment(parts[1], &claims) != nil || tokens.RefreshToken == "" {
		return false, unavailable(Apple, errors.New("token response is incomplete"))
	}
	if claims.Subject != identity.Subject {
		return false, errToken
	}

	form = url.Values{"client_id": {identity.ClientID}, "client_secret": {secret}, "token": {tokens.RefreshToken}, "token_type_hint": {"refresh_token"}}
	if _, err := s.applePost(ctx, "/auth/revoke", form, nil); err != nil {
		return false, unavailable(Apple, err)
	}
	return true, nil
}

// applePost gửi form và đọc JSON vào dst (nil là bỏ qua body). reason là mã lỗi của Apple.
func (s *Service) applePost(ctx context.Context, path string, form url.Values, dst any) (reason string, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, appleURL+path, strings.NewReader(form.Encode()))
	if err != nil {
		return "", errors.New("build request failed")
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	res, err := s.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request to %s failed: %w", path, err)
	}
	defer res.Body.Close()
	body := json.NewDecoder(io.LimitReader(res.Body, maxResponse))
	if res.StatusCode != http.StatusOK {
		var failure struct {
			Error string `json:"error"`
		}
		_ = body.Decode(&failure) // Không đọc được thì chỉ báo status.
		return failure.Error, fmt.Errorf("%s returned status %d %q", path, res.StatusCode, failure.Error)
	}
	if dst != nil && body.Decode(dst) != nil {
		return "", fmt.Errorf("%s returned invalid JSON", path)
	}
	return "", nil
}
