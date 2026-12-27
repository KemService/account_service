package test

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/KemService/account_service/internal/platform/config"
)

const (
	appleTeam = "TEAM123456"
	appleKID  = "KEY1234567"
	appleApp  = "com.example.game"
)

// fakeApple trả lời token và revoke của Apple, phần còn lại do fakeProviders lo.
type fakeApple struct {
	fakeProviders
	key     *ecdsa.PublicKey
	down    bool
	revoked []string
}

func (f *fakeApple) RoundTrip(r *http.Request) (*http.Response, error) {
	if r.URL.Host != "appleid.apple.com" || r.Method != http.MethodPost {
		return f.fakeProviders.RoundTrip(r)
	}
	respond := func(status int, body any) (*http.Response, error) {
		data, err := json.Marshal(body)
		return &http.Response{StatusCode: status, Body: io.NopCloser(bytes.NewReader(data)), Request: r}, err
	}
	if err := r.ParseForm(); err != nil {
		return nil, err
	}
	if f.down {
		return respond(500, m{})
	}
	if r.PostForm.Get("client_id") != appleApp || !f.validSecret(r.PostForm.Get("client_secret")) {
		return respond(400, m{"error": "invalid_client"})
	}
	if r.URL.Path == "/auth/revoke" {
		f.revoked = append(f.revoked, r.PostForm.Get("token"))
		return &http.Response{StatusCode: 200, Body: http.NoBody, Request: r}, nil
	}
	// Mã có dạng "code-<sub>".
	sub, ok := strings.CutPrefix(r.PostForm.Get("code"), "code-")
	if !ok || r.PostForm.Get("grant_type") != "authorization_code" {
		return respond(400, m{"error": "invalid_grant"})
	}
	return respond(200, m{"refresh_token": "refresh-" + sub, "id_token": "x." + b64([]byte(`{"sub":"`+sub+`"}`)) + ".x"})
}

func (f *fakeApple) validSecret(token string) bool {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return false
	}
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(sig) != 64 {
		return false
	}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if !ecdsa.Verify(f.key, digest[:], new(big.Int).SetBytes(sig[:32]), new(big.Int).SetBytes(sig[32:])) {
		return false
	}
	var header, claims m
	for i, dst := range []*m{&header, &claims} {
		data, err := base64.RawURLEncoding.DecodeString(parts[i])
		if err != nil || json.Unmarshal(data, dst) != nil {
			return false
		}
	}
	return header["alg"] == "ES256" && header["kid"] == appleKID && claims["iss"] == appleTeam &&
		claims["sub"] == appleApp && claims["aud"] == "https://appleid.apple.com"
}

type archived struct {
	ArchivedAt   time.Time `json:"archived_at"`
	DeletableAt  time.Time `json:"deletable_at"`
	AppleRevoked bool      `json:"apple_revoked"`
}

func page(t *testing.T, target string, status int, text string) {
	t.Helper()
	res, err := http.Get(target)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if res.StatusCode != status || !strings.Contains(string(body), "<strong>"+text+"</strong>") {
		t.Fatalf("%s: %d %s, want %d %s", target, res.StatusCode, body, status, text)
	}
}

func TestAccountDeletion(t *testing.T) {
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	ecKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(ecKey)
	if err != nil {
		t.Fatal(err)
	}
	p8 := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
	fake := &fakeApple{fakeProviders: fakeProviders{t, rsaKey}, key: &ecKey.PublicKey}
	e := setup(t, func(c *config.Config) {
		c.SecretsKey = bytes.Repeat([]byte{7}, 32)
		c.OutboundHTTP = &http.Client{Transport: fake}
	})
	c, ctx := http.DefaultClient, context.Background()
	root, staff := browser(t), browser(t)
	api, adm := e.public.URL+"/api/v1", e.admin.URL+"/api/admin"
	expect(t, call(t, root, "POST", adm+"/auth/login", "", m{"username": "root", "password": "root-password"}), 200, "OK")
	user := decode[item](t, expect(t, call(t, staff, "POST", adm+"/auth/register", "",
		m{"username": "staff", "password": "staff-password", "display_name": "Staff", "email": "staff@example.com"}), 201, "OK"))
	expect(t, call(t, root, "POST", adm+"/admins/"+user.ID+"/approve", "", nil), 200, "OK")
	expect(t, call(t, staff, "POST", adm+"/auth/login", "", m{"username": "staff", "password": "staff-password"}), 200, "OK")
	expect(t, call(t, root, "POST", adm+"/games", "", m{"code": "chess", "name": "Chess"}), 201, "OK")
	key := decode[struct {
		Secret string `json:"secret_key"`
	}](t, expect(t, call(t, root, "POST", adm+"/service-keys", "", m{"name": "mm"}), 201, "OK")).Secret

	save := func(provider string, body m) response {
		return call(t, root, "PUT", adm+"/social-providers/"+provider, "", body)
	}
	apple := m{"enabled": true, "client_ids": []string{appleApp}}
	expect(t, save("google", m{"enabled": true, "client_ids": []string{"google-web"}}), 200, "OK")
	expect(t, save("apple", apple), 200, "OK")
	expect(t, save("facebook", m{"enabled": true, "client_ids": []string{fbAppID}, "secret": fbSecret}), 200, "OK")

	register := func(name string) tokens {
		return decode[tokens](t, expect(t, call(t, c, "POST", api+"/auth/register", "",
			m{"username": name, "password": "password-1"}), 201, "OK"))
	}
	login := func(name string) response {
		return call(t, c, "POST", api+"/auth/login", "", m{"username": name, "password": "password-1"})
	}
	remove := func(access string, body m) response { return call(t, c, "POST", api+"/me/delete", access, body) }
	google := func(sub string) string { return fake.token(rsaKey, "RS256", m{"sub": sub, "email": ""}) }
	appleToken := func(sub string) string {
		return fake.token(rsaKey, "RS256", m{"sub": sub, "iss": "https://appleid.apple.com", "aud": appleApp, "email": ""})
	}
	social := func(provider, token string) response {
		return call(t, c, "POST", api+"/auth/social", "", m{"provider": provider, "token": token})
	}
	password := m{"current_password": "password-1"}

	// Mật khẩu: sai thì không đổi gì, đúng thì mọi phiên hết hiệu lực.
	alice := register("alice")
	expect(t, call(t, c, "PUT", api+"/me/data", alice.AccessToken, m{"game_code": "chess", "user_data": m{"lvl": 7}, "version": 0}), 200, "OK")
	expect(t, remove("", password), 401, "INVALID_TOKEN")
	expect(t, remove(alice.AccessToken, m{"current_password": "wrong"}), 400, "VALIDATION_ERROR")
	expect(t, call(t, c, "GET", api+"/me", alice.AccessToken, nil), 200, "OK")
	done := decode[archived](t, expect(t, remove(alice.AccessToken, password), 200, "OK"))
	if time.Since(done.ArchivedAt).Abs() > time.Minute || done.DeletableAt.Sub(done.ArchivedAt) != 30*24*time.Hour || done.AppleRevoked {
		t.Fatalf("done = %+v", done)
	}
	expect(t, call(t, c, "GET", api+"/me", alice.AccessToken, nil), 401, "INVALID_TOKEN")
	expect(t, call(t, c, "POST", api+"/auth/refresh", "", m{"refresh_token": alice.RefreshToken}), 401, "INVALID_TOKEN")
	expect(t, call(t, c, "POST", e.internal.URL+"/internal/users/authenticate", key,
		m{"access_token": alice.AccessToken, "game_code": "chess"}), 403, "INVALID_TOKEN")
	locked := decode[archived](t, expect(t, login("alice"), 403, "ACCOUNT_ARCHIVED"))
	if !locked.ArchivedAt.Equal(done.ArchivedAt) {
		t.Fatalf("locked = %+v", locked)
	}
	expect(t, call(t, c, "POST", api+"/auth/login", "", m{"username": "alice", "password": "wrong"}), 401, "INVALID_CREDENTIALS")
	expect(t, call(t, c, "POST", api+"/auth/register", "", m{"username": "alice", "password": "password-1"}), 409, "USERNAME_TAKEN")

	// Danh sách admin.
	bob := register("bob")
	listed := func(status string) string {
		var names []string
		list := decode[struct {
			Items []struct {
				Username   string     `json:"username"`
				ArchivedAt *time.Time `json:"archived_at"`
				Deletable  bool       `json:"deletable"`
			} `json:"items"`
		}](t, expect(t, call(t, root, "GET", adm+"/players?status="+status, "", nil), 200, "OK"))
		for _, p := range list.Items {
			if (status == "archived") && p.ArchivedAt == nil || status == "deletable" && !p.Deletable {
				t.Fatalf("%s: %+v", status, p)
			}
			names = append(names, p.Username)
		}
		return strings.Join(names, ",")
	}
	for status, want := range map[string]string{"archived": "alice", "active": "bob", "deletable": "", "": "bob,alice"} {
		if got := listed(status); got != want {
			t.Fatalf("status %q = %q, want %q", status, got, want)
		}
	}

	// Khôi phục và xóa hẳn cần quyền ghi, đúng trạng thái và đủ hạn.
	player := func(id string) string { return adm + "/players/" + id }
	expect(t, call(t, staff, "POST", player(alice.Player.ID)+"/restore", "", nil), 403, "FORBIDDEN")
	expect(t, call(t, staff, "DELETE", player(alice.Player.ID), "", nil), 403, "FORBIDDEN")
	expect(t, call(t, root, "DELETE", player(alice.Player.ID), "", nil), 409, "INVALID_STATUS_TRANSITION")
	expect(t, call(t, root, "DELETE", player(bob.Player.ID), "", nil), 409, "INVALID_STATUS_TRANSITION")
	expect(t, call(t, root, "POST", player(bob.Player.ID)+"/restore", "", nil), 409, "INVALID_STATUS_TRANSITION")
	expect(t, call(t, root, "DELETE", player("00000000-0000-0000-0000-000000000000"), "", nil), 404, "NOT_FOUND")
	expect(t, call(t, root, "POST", player(alice.Player.ID)+"/restore", "", nil), 200, "OK")
	alice = decode[tokens](t, expect(t, login("alice"), 200, "OK"))
	if r := expect(t, call(t, c, "POST", api+"/me/data/read", alice.AccessToken, m{"game_code": "chess"}), 200, "OK"); !strings.Contains(string(r.Data), `7`) {
		t.Fatalf("data = %s", r.Data)
	}
	expect(t, remove(alice.AccessToken, password), 200, "OK")
	age := func(id string, days int) {
		if _, err := e.db.Pool.Exec(ctx, `UPDATE players SET archived_at = now() - make_interval(days => $2) WHERE id=$1`, id, days); err != nil {
			t.Fatal(err)
		}
	}
	age(alice.Player.ID, 29)
	expect(t, call(t, root, "DELETE", player(alice.Player.ID), "", nil), 409, "INVALID_STATUS_TRANSITION")
	age(alice.Player.ID, 31)
	if got := listed("deletable"); got != "alice" {
		t.Fatalf("deletable = %q", got)
	}
	expect(t, call(t, root, "DELETE", player(alice.Player.ID), "", nil), 200, "OK")
	for _, table := range []string{"player_credentials", "player_sessions", "player_game_data", "bans"} {
		var n int
		if err := e.db.Pool.QueryRow(ctx, `SELECT count(*) FROM `+table+` WHERE player_id=$1`, alice.Player.ID).Scan(&n); err != nil || n != 0 {
			t.Fatalf("%s: %d rows, %v", table, n, err)
		}
	}
	register("alice")

	// Chỉ có mạng xã hội: phải đăng nhập lại đúng tài khoản. Người bị ban vẫn xóa được nhưng không thoát ban.
	first := decode[socialResult](t, expect(t, social("google", google("g-1")), 201, "OK"))
	expect(t, social("google", google("g-2")), 201, "OK")
	expect(t, call(t, root, "POST", player(first.Player.ID)+"/bans", "", m{"reason": "fraud"}), 201, "OK")
	expect(t, remove(first.AccessToken, m{}), 400, "VALIDATION_ERROR")
	expect(t, remove(first.AccessToken, m{"provider": "google", "token": "bad"}), 401, "SOCIAL_TOKEN_INVALID")
	expect(t, remove(first.AccessToken, m{"provider": "google", "token": google("g-2")}), 401, "SOCIAL_TOKEN_INVALID")
	expect(t, remove(first.AccessToken, m{"provider": "google", "token": google("g-1"), "authorization_code": "x"}), 400, "VALIDATION_ERROR")
	expect(t, remove(first.AccessToken, m{"provider": "google", "token": google("g-1")}), 200, "OK")
	expect(t, social("google", google("g-1")), 403, "USER_BANNED")

	// Apple chưa có private key: vẫn lưu trữ, báo chưa thu hồi.
	appleLogin := func(sub string) string {
		return decode[socialResult](t, expect(t, social("apple", appleToken(sub)), 201, "OK")).AccessToken
	}
	appleRemove := func(access, sub, code string) response {
		return remove(access, m{"provider": "apple", "token": appleToken(sub), "authorization_code": code})
	}
	if r := decode[archived](t, expect(t, appleRemove(appleLogin("a-1"), "a-1", "code-a-1"), 200, "OK")); r.AppleRevoked {
		t.Fatal("revoked without a key")
	}
	expect(t, social("apple", appleToken("a-1")), 403, "ACCOUNT_ARCHIVED")

	// Cấu hình private key.
	with := func(extra m) m {
		out := m{}
		for _, part := range []m{apple, extra} {
			for k, v := range part {
				out[k] = v
			}
		}
		return out
	}
	expect(t, save("apple", with(m{"secret": p8})), 400, "VALIDATION_ERROR")
	expect(t, save("apple", with(m{"team_id": appleTeam})), 400, "VALIDATION_ERROR")
	expect(t, save("apple", with(m{"team_id": appleTeam, "key_id": appleKID, "secret": "not a key"})), 400, "VALIDATION_ERROR")
	saved := expect(t, save("apple", with(m{"team_id": appleTeam, "key_id": appleKID, "secret": p8})), 200, "OK")
	logs := expect(t, call(t, root, "GET", adm+"/audit-logs", "", nil), 200, "OK")
	var stored string
	if err := e.db.Pool.QueryRow(ctx, `SELECT secret_enc FROM social_providers WHERE provider='apple'`).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	secretPart := strings.Split(p8, "\n")[1]
	for _, text := range []string{string(saved.Data), string(logs.Data), stored} {
		if strings.Contains(text, secretPart) {
			t.Fatalf("private key leaked: %s", text)
		}
	}
	for _, action := range []string{"player.restore", "player.purge"} {
		if !strings.Contains(string(logs.Data), action) {
			t.Fatalf("audit log misses %s", action)
		}
	}

	// Thu hồi: mã sai hoặc Apple lỗi thì tài khoản còn nguyên.
	second := appleLogin("a-2")
	expect(t, appleRemove(second, "a-2", "used"), 401, "SOCIAL_TOKEN_INVALID")
	expect(t, appleRemove(second, "a-2", "code-other"), 401, "SOCIAL_TOKEN_INVALID")
	fake.down = true
	expect(t, appleRemove(second, "a-2", "code-a-2"), 503, "SERVICE_UNAVAILABLE")
	fake.down = false
	expect(t, call(t, c, "GET", api+"/me", second, nil), 200, "OK")
	if r := decode[archived](t, expect(t, appleRemove(second, "a-2", "code-a-2"), 200, "OK")); !r.AppleRevoked {
		t.Fatal("not revoked")
	}
	if len(fake.revoked) != 1 || fake.revoked[0] != "refresh-a-2" {
		t.Fatalf("revoked = %v", fake.revoked)
	}

	// Facebook.
	signed := func(secret, userID string) string {
		payload := b64([]byte(`{"algorithm":"HMAC-SHA256","issued_at":1291836800,"user_id":"` + userID + `"}`))
		mac := hmac.New(sha256.New, []byte(secret))
		mac.Write([]byte(payload))
		return b64(mac.Sum(nil)) + "." + payload
	}
	callback := func(request string, status int) string {
		t.Helper()
		res, err := http.PostForm(api+"/auth/facebook/data-deletion", url.Values{"signed_request": {request}})
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		var body struct {
			URL  string `json:"url"`
			Code string `json:"confirmation_code"`
		}
		if err := json.NewDecoder(res.Body).Decode(&body); err != nil || res.StatusCode != status {
			t.Fatalf("callback: %d %v", res.StatusCode, err)
		}
		if status == 200 && (body.Code == "" || body.URL != "https://api.example.com/data-deletion/"+body.Code) {
			t.Fatalf("callback = %+v", body)
		}
		return e.public.URL + "/data-deletion/" + body.Code
	}
	callback("", 400)
	callback("a.b", 400)
	callback(signed("wrong", "fb-1"), 400)
	page(t, callback(signed(fbSecret, "nobody"), 200), 200, "Completed")
	page(t, e.public.URL+"/data-deletion/unknown", 404, "Not found")

	// Còn mật khẩu: chỉ gỡ Facebook, kể cả khi provider đang tắt.
	link := func(access string) {
		t.Helper()
		expect(t, call(t, c, "PUT", api+"/auth/identities", access,
			m{"provider": "facebook", "token": "access-token", "current_password": "password-1"}), 200, "OK")
	}
	link(bob.AccessToken)
	expect(t, save("facebook", m{"enabled": false, "client_ids": []string{fbAppID}}), 200, "OK")
	page(t, callback(signed(fbSecret, "fb-1"), 200), 200, "Completed")
	expect(t, save("facebook", m{"enabled": true, "client_ids": []string{fbAppID}}), 200, "OK")
	got := decode[identities](t, expect(t, call(t, c, "GET", api+"/auth/identities", bob.AccessToken, nil), 200, "OK"))
	if !got.HasPassword || len(got.Providers) != 0 {
		t.Fatalf("identities = %+v", got)
	}

	// Chỉ có Facebook: lưu trữ, khôi phục, rồi xóa hẳn.
	fb := decode[socialResult](t, expect(t, social("facebook", "access-token"), 201, "OK"))
	status := callback(signed(fbSecret, "fb-1"), 200)
	page(t, status, 200, "Pending")
	expect(t, social("facebook", "access-token"), 403, "ACCOUNT_ARCHIVED")
	expect(t, call(t, root, "POST", player(fb.Player.ID)+"/restore", "", nil), 200, "OK")
	page(t, status, 200, "Cancelled")
	again := callback(signed(fbSecret, "fb-1"), 200)
	age(fb.Player.ID, 31)
	expect(t, call(t, root, "DELETE", player(fb.Player.ID), "", nil), 200, "OK")
	page(t, again, 200, "Completed")

	// Bị ban toàn cục: lưu trữ dù còn mật khẩu.
	link(bob.AccessToken)
	expect(t, call(t, root, "POST", player(bob.Player.ID)+"/bans", "", m{"reason": "fraud"}), 201, "OK")
	page(t, callback(signed(fbSecret, "fb-1"), 200), 200, "Pending")
	expect(t, social("facebook", "access-token"), 403, "USER_BANNED")
}
