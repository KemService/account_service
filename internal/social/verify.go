package social

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/security"
)

const (
	graphURL    = "https://graph.facebook.com"
	maxResponse = 1 << 20
)

var (
	errDisabled = fault.New(fault.Forbidden, fault.CodeProviderDisabled, "this sign-in method is not available")
	errToken    = fault.New(fault.Unauthorized, fault.CodeSocialTokenInvalid, "the sign-in token is invalid or expired")
	// errUnavailable là lỗi phía provider hoặc cấu hình, không phải do người chơi.
	errUnavailable = fault.New(fault.Unavailable, fault.CodeServiceUnavailable, "this sign-in method is temporarily unavailable")
)

// unavailable ghi nguyên nhân rồi trả lỗi chung. cause không được chứa token hay secret.
func unavailable(provider string, cause error) error {
	slog.Warn("social sign-in unavailable", "provider", provider, "error", cause.Error())
	return errUnavailable
}

// Verify kiểm tra token do SDK của provider cấp cho game và trả danh tính.
func (s *Service) Verify(ctx context.Context, provider, token string) (Identity, error) {
	if !Known(provider) {
		return Identity{}, fault.Missing("provider")
	}
	cfg, err := s.get(ctx, provider)
	if err != nil {
		return Identity{}, err
	}
	if !cfg.Enabled || len(cfg.ClientIDs) == 0 {
		return Identity{}, errDisabled
	}
	if token == "" {
		return Identity{}, fault.Validation("token", "token is required")
	}
	// Facebook có hai loại token: JWT (Limited Login trên iOS) và access token.
	if provider == Facebook && strings.Count(token, ".") != 2 {
		return s.facebookAccess(ctx, cfg, token)
	}
	return s.idToken(ctx, cfg, token)
}

// getJSON gọi GET và đọc JSON. Lỗi trả về không chứa URL vì URL có thể mang token.
func (s *Service) getJSON(ctx context.Context, target string, dst any) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		return 0, errors.New("build request failed")
	}
	res, err := s.client.Do(req)
	if err != nil {
		var u *url.Error
		if errors.As(err, &u) {
			err = u.Err
		}
		return 0, fmt.Errorf("request to %s failed: %w", req.URL.Host, err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return res.StatusCode, fmt.Errorf("%s returned status %d", req.URL.Host, res.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxResponse)).Decode(dst); err != nil {
		return res.StatusCode, fmt.Errorf("%s returned invalid JSON", req.URL.Host)
	}
	return res.StatusCode, nil
}

// facebookAccess kiểm tra access token thuộc đúng app rồi lấy hồ sơ.
func (s *Service) facebookAccess(ctx context.Context, cfg Provider, token string) (Identity, error) {
	// Không có App Secret thì chỉ nhận token Limited Login.
	if !cfg.HasSecret {
		return Identity{}, errDisabled
	}
	secret, err := security.Decrypt(s.key, Facebook, cfg.secretEnc)
	if err != nil {
		return Identity{}, unavailable(Facebook, err)
	}
	appID := cfg.ClientIDs[0]

	var debug struct {
		Data struct {
			AppID     string `json:"app_id"`
			UserID    string `json:"user_id"`
			IsValid   bool   `json:"is_valid"`
			ExpiresAt int64  `json:"expires_at"`
		} `json:"data"`
	}
	query := url.Values{"input_token": {token}, "access_token": {appID + "|" + secret}}
	if _, err := s.getJSON(ctx, graphURL+"/debug_token?"+query.Encode(), &debug); err != nil {
		// Token sai vẫn trả 200; lỗi ở đây là do cấu hình app hoặc Facebook.
		return Identity{}, unavailable(Facebook, err)
	}
	d := debug.Data
	// expires_at 0 là token không hết hạn.
	if !d.IsValid || d.AppID != appID || d.UserID == "" || (d.ExpiresAt != 0 && time.Unix(d.ExpiresAt, 0).Before(time.Now())) {
		return Identity{}, errToken
	}

	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(token))
	var me struct {
		ID    string `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	query = url.Values{"fields": {"id,name,email"}, "access_token": {token}, "appsecret_proof": {hex.EncodeToString(mac.Sum(nil))}}
	status, err := s.getJSON(ctx, graphURL+"/me?"+query.Encode(), &me)
	if status >= 400 && status < 500 {
		return Identity{}, errToken
	}
	if err != nil {
		return Identity{}, unavailable(Facebook, err)
	}
	if me.ID != d.UserID {
		return Identity{}, errToken
	}
	return Identity{Subject: me.ID, Email: me.Email, Name: me.Name, ClientID: appID}, nil
}
