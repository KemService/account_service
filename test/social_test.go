package test

import (
	"bytes"
	"context"
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"io"
	"math/big"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/KemService/account_service/internal/platform/config"
)

// fakeProviders giả Google, Apple, Facebook: phát khóa công khai và trả lời Graph API.
type fakeProviders struct {
	t   *testing.T
	key *rsa.PrivateKey
}

const (
	fbAppID  = "1234567890"
	fbSecret = "fb-app-secret"
)

func b64(v []byte) string { return base64.RawURLEncoding.EncodeToString(v) }

func (f fakeProviders) RoundTrip(r *http.Request) (*http.Response, error) {
	respond := func(status int, body any) (*http.Response, error) {
		data, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(bytes.NewReader(data)), Request: r}, nil
	}
	q := r.URL.Query()
	switch {
	case r.URL.Host == "graph.facebook.com" && r.URL.Path == "/debug_token":
		if q.Get("access_token") != fbAppID+"|"+fbSecret {
			return respond(400, m{})
		}
		token := q.Get("input_token")
		appID := fbAppID
		if token == "other-app" {
			appID = "999"
		}
		return respond(200, m{"data": m{"app_id": appID, "user_id": "fb-1", "is_valid": token != "bad", "expires_at": 0}})
	case r.URL.Host == "graph.facebook.com" && r.URL.Path == "/me":
		mac := hmac.New(sha256.New, []byte(fbSecret))
		mac.Write([]byte(q.Get("access_token")))
		if q.Get("appsecret_proof") != hex.EncodeToString(mac.Sum(nil)) {
			return respond(400, m{})
		}
		return respond(200, m{"id": "fb-1", "name": "Face Player"})
	default:
		return respond(200, m{"keys": []m{{"kty": "RSA", "kid": "k1", "n": b64(f.key.N.Bytes()), "e": b64(big.NewInt(int64(f.key.E)).Bytes())}}})
	}
}

// token ký ID token Google mặc định; claims ghi đè, header đổi alg.
func (f fakeProviders) token(key *rsa.PrivateKey, alg string, claims m) string {
	f.t.Helper()
	all := m{"iss": "https://accounts.google.com", "aud": "google-web", "sub": "g-1", "exp": time.Now().Add(time.Hour).Unix(),
		"email": "social@example.com", "email_verified": true, "name": "Google Player"}
	for k, v := range claims {
		all[k] = v
	}
	encode := func(v any) string {
		data, err := json.Marshal(v)
		if err != nil {
			f.t.Fatal(err)
		}
		return b64(data)
	}
	signed := encode(m{"alg": alg, "kid": "k1"}) + "." + encode(all)
	digest := sha256.Sum256([]byte(signed))
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, digest[:])
	if err != nil {
		f.t.Fatal(err)
	}
	return signed + "." + b64(sig)
}

type socialResult struct {
	Player struct {
		ID          string `json:"id"`
		Username    string `json:"username"`
		DisplayName string `json:"display_name"`
		Email       string `json:"email"`
	} `json:"player"`
	AccessToken string `json:"access_token"`
	Created     bool   `json:"created"`
}

type identities struct {
	HasPassword bool     `json:"has_password"`
	Providers   []string `json:"providers"`
}

func TestSocialLogin(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	fake := fakeProviders{t, key}
	secretsKey := bytes.Repeat([]byte{7}, 32)
	e := setup(t, func(c *config.Config) {
		c.SecretsKey = secretsKey
		c.OutboundHTTP = &http.Client{Transport: fake}
	})
	c := http.DefaultClient
	root, staff := browser(t), browser(t)
	api := e.public.URL + "/api/v1"
	adm := e.admin.URL + "/api/admin"
	expect(t, call(t, root, "POST", adm+"/auth/login", "", m{"username": "root", "password": "root-password"}), 200, "OK")

	google := func(claims m) string { return fake.token(key, "RS256", claims) }
	social := func(provider, token string) response {
		return call(t, c, "POST", api+"/auth/social", "", m{"provider": provider, "token": token})
	}

	// Chưa cấu hình là tắt.
	expect(t, social("google", google(nil)), 403, "PROVIDER_DISABLED")
	expect(t, social("twitter", "x"), 404, "NOT_FOUND")

	providers := adm + "/social-providers"
	save := func(provider string, body m) response {
		return call(t, root, "PUT", providers+"/"+provider, "", body)
	}
	expect(t, save("google", m{"enabled": true, "client_ids": []string{}}), 400, "VALIDATION_ERROR")
	expect(t, save("google", m{"enabled": true, "client_ids": []string{"google-web"}, "secret": "x"}), 400, "VALIDATION_ERROR")
	expect(t, save("google", m{"enabled": true, "client_ids": []string{"google-web", "google-ios"}}), 200, "OK")
	expect(t, save("apple", m{"enabled": true, "client_ids": []string{"com.example.game"}}), 200, "OK")
	expect(t, save("facebook", m{"enabled": true, "client_ids": []string{fbAppID, "2"}}), 400, "VALIDATION_ERROR")
	expect(t, save("facebook", m{"enabled": true, "client_ids": []string{fbAppID}}), 200, "OK")

	// Chưa có App Secret thì không nhận access token.
	expect(t, social("facebook", "access-token"), 403, "PROVIDER_DISABLED")
	saved := expect(t, save("facebook", m{"enabled": true, "client_ids": []string{fbAppID}, "secret": fbSecret}), 200, "OK")
	// Không gửi secret là giữ nguyên; API và DB không lộ bản rõ.
	expect(t, save("facebook", m{"enabled": true, "client_ids": []string{fbAppID}}), 200, "OK")
	list := expect(t, call(t, root, "GET", providers, "", nil), 200, "OK")
	logs := expect(t, call(t, root, "GET", adm+"/audit-logs", "", nil), 200, "OK")
	var stored string
	if err := e.db.Pool.QueryRow(context.Background(), `SELECT secret_enc FROM social_providers WHERE provider='facebook'`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	for _, text := range []string{string(saved.Data), string(list.Data), string(logs.Data), stored} {
		if strings.Contains(text, fbSecret) {
			t.Fatalf("secret leaked: %s", text)
		}
	}
	if !bytes.Contains(list.Data, []byte(`"has_secret":true`)) {
		t.Fatalf("list = %s", list.Data)
	}

	// Cần quyền quản lý key; quyền ghi không đủ.
	user := decode[item](t, expect(t, call(t, staff, "POST", adm+"/auth/register", "",
		m{"username": "staff", "password": "staff-password", "display_name": "Staff", "email": "staff@example.com"}), 201, "OK"))
	expect(t, call(t, root, "POST", adm+"/admins/"+user.ID+"/approve", "", nil), 200, "OK")
	expect(t, call(t, root, "PATCH", adm+"/admins/"+user.ID+"/permissions", "", m{"can_write": true}), 200, "OK")
	expect(t, call(t, staff, "GET", providers, "", nil), 403, "FORBIDDEN")
	expect(t, call(t, staff, "PUT", providers+"/google", "", m{"enabled": false}), 403, "FORBIDDEN")

	// Token không hợp lệ.
	for name, token := range map[string]string{
		"audience":  google(m{"aud": "someone-else"}),
		"issuer":    google(m{"iss": "https://evil.example"}),
		"expired":   google(m{"exp": time.Now().Add(-time.Hour).Unix()}),
		"subject":   google(m{"sub": ""}),
		"signature": fake.token(other, "RS256", nil),
		"algorithm": fake.token(key, "HS256", nil),
		"garbage":   "not-a-token",
	} {
		if r := social("google", token); r.Status != 401 || *r.ErrorCode != "SOCIAL_TOKEN_INVALID" {
			t.Errorf("%s: %d %s", name, r.Status, *r.ErrorCode)
		}
	}
	expect(t, social("google", ""), 400, "VALIDATION_ERROR")

	// Lần đầu tạo tài khoản, lần sau vào đúng tài khoản đó.
	first := decode[socialResult](t, expect(t, social("google", google(nil)), 201, "OK"))
	if !first.Created || !strings.HasPrefix(first.Player.Username, "user_") ||
		first.Player.DisplayName != "Google Player" || first.Player.Email != "social@example.com" {
		t.Fatalf("first = %+v", first)
	}
	again := decode[socialResult](t, expect(t, social("google", google(nil)), 200, "OK"))
	if again.Created || again.Player.ID != first.Player.ID {
		t.Fatalf("again = %+v", again)
	}
	expect(t, call(t, c, "GET", api+"/me", again.AccessToken, nil), 200, "OK")

	// Email trùng không gộp; email chưa xác minh không lưu.
	apple := decode[socialResult](t, expect(t, social("apple",
		google(m{"iss": "https://appleid.apple.com", "aud": "com.example.game", "sub": "a-1", "email_verified": "true", "name": ""})), 201, "OK"))
	if apple.Player.ID == first.Player.ID || apple.Player.Email != "" {
		t.Fatalf("apple = %+v", apple)
	}
	unverified := decode[socialResult](t, expect(t, social("google",
		google(m{"sub": "g-2", "email": "new@example.com", "email_verified": false})), 201, "OK"))
	if unverified.Player.Email != "" {
		t.Fatalf("unverified = %+v", unverified)
	}

	// Facebook: access token và token Limited Login.
	expect(t, social("facebook", "bad"), 401, "SOCIAL_TOKEN_INVALID")
	expect(t, social("facebook", "other-app"), 401, "SOCIAL_TOKEN_INVALID")
	fb := decode[socialResult](t, expect(t, social("facebook", "access-token"), 201, "OK"))
	limited := decode[socialResult](t, expect(t, social("facebook",
		google(m{"iss": "https://www.facebook.com", "aud": fbAppID, "sub": "fb-1"})), 200, "OK"))
	if limited.Player.ID != fb.Player.ID {
		t.Fatalf("limited = %+v", limited)
	}

	// Liên kết: tài khoản có mật khẩu phải nhập đúng.
	owner := decode[tokens](t, expect(t, call(t, c, "POST", api+"/auth/register", "",
		m{"username": "owner", "password": "password-1"}), 201, "OK"))
	links := api + "/auth/identities"
	link := func(access, provider, token, password string) response {
		return call(t, c, "PUT", links, access, m{"provider": provider, "token": token, "current_password": password})
	}
	mine := google(m{"sub": "g-owner"})
	expect(t, link(owner.AccessToken, "google", mine, "wrong-password"), 400, "VALIDATION_ERROR")
	expect(t, link(owner.AccessToken, "google", google(nil), "password-1"), 409, "IDENTITY_IN_USE")
	expect(t, link(owner.AccessToken, "google", mine, "password-1"), 200, "OK")
	expect(t, link(owner.AccessToken, "google", mine, "password-1"), 200, "OK")
	expect(t, link(owner.AccessToken, "google", google(m{"sub": "g-third"}), "password-1"), 409, "PROVIDER_ALREADY_LINKED")
	linked := decode[socialResult](t, expect(t, social("google", mine), 200, "OK"))
	if linked.Player.ID != owner.Player.ID {
		t.Fatalf("linked = %+v", linked)
	}
	got := decode[identities](t, expect(t, call(t, c, "GET", links, owner.AccessToken, nil), 200, "OK"))
	if !got.HasPassword || !slices.Equal(got.Providers, []string{"google"}) {
		t.Fatalf("identities = %+v", got)
	}
	expect(t, call(t, root, "GET", adm+"/players/"+owner.Player.ID+"/identities", "", nil), 200, "OK")
	expect(t, call(t, c, "DELETE", links, owner.AccessToken, m{"provider": "google"}), 400, "VALIDATION_ERROR")
	expect(t, call(t, c, "DELETE", links, owner.AccessToken, m{"provider": "google", "current_password": "password-1"}), 200, "OK")
	expect(t, call(t, c, "DELETE", links, owner.AccessToken, m{"provider": "google", "current_password": "password-1"}), 404, "NOT_FOUND")

	// Tài khoản chỉ có social: không gỡ được cách cuối cùng, đặt mật khẩu rồi mới gỡ được.
	expect(t, call(t, c, "DELETE", links, first.AccessToken, m{"provider": "google"}), 409, "LAST_LOGIN_METHOD")
	expect(t, call(t, c, "POST", api+"/auth/password", first.AccessToken, m{"new_password": "password-new"}), 200, "OK")
	expect(t, call(t, c, "POST", api+"/auth/password", first.AccessToken, m{"new_password": "password-other"}), 400, "VALIDATION_ERROR")
	expect(t, call(t, c, "POST", api+"/auth/login", "", m{"username": first.Player.Username, "password": "password-new"}), 200, "OK")
	expect(t, call(t, c, "DELETE", links, first.AccessToken, m{"provider": "google", "current_password": "password-new"}), 200, "OK")

	// Người bị ban không đăng nhập được.
	expect(t, call(t, root, "POST", adm+"/players/"+apple.Player.ID+"/bans", "", m{"reason": "fraud"}), 201, "OK")
	expect(t, social("apple", google(m{"iss": "https://appleid.apple.com", "aud": "com.example.game", "sub": "a-1"})), 403, "USER_BANNED")

	// Tắt provider có hiệu lực ngay.
	expect(t, save("google", m{"enabled": false, "client_ids": []string{"google-web"}}), 200, "OK")
	expect(t, social("google", google(nil)), 403, "PROVIDER_DISABLED")
}
