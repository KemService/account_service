package test

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"net/http"
	"testing"

	"github.com/KemService/account_service/internal/platform/config"
)

type guest struct {
	Player struct {
		ID       string `json:"id"`
		Username string `json:"username"`
		IsGuest  bool   `json:"is_guest"`
	} `json:"player"`
	AccessToken string `json:"access_token"`
	GuestToken  string `json:"guest_token"`
	Created     bool   `json:"created"`
}

func TestGuestLogin(t *testing.T) {
	rsaKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	fake := fakeProviders{t, rsaKey}
	e := setup(t, func(c *config.Config) { c.OutboundHTTP = &http.Client{Transport: fake} })
	c, root := http.DefaultClient, browser(t)
	api, adm := e.public.URL+"/api/v1", e.admin.URL+"/api/admin"
	expect(t, call(t, root, "POST", adm+"/auth/login", "", m{"username": "root", "password": "root-password"}), 200, "OK")
	expect(t, call(t, root, "POST", adm+"/games", "", m{"code": "chess", "name": "Chess"}), 201, "OK")
	expect(t, call(t, root, "PUT", adm+"/social-providers/google", "", m{"enabled": true, "client_ids": []string{"google-web"}}), 200, "OK")

	login := func(body m) response { return call(t, c, "POST", api+"/auth/guest", "", body) }
	toggle := func(on bool) {
		expect(t, call(t, root, "PUT", adm+"/config", "", m{"guest_login_enabled": on}), 200, "OK")
	}
	create := func() guest { return decode[guest](t, expect(t, login(nil), 201, "OK")) }

	// Mặc định tắt.
	expect(t, login(nil), 403, "PROVIDER_DISABLED")
	toggle(true)
	first := create()
	if !first.Created || !first.Player.IsGuest || first.GuestToken == "" || first.AccessToken == "" {
		t.Fatalf("first = %+v", first)
	}
	again := decode[guest](t, expect(t, login(m{"guest_token": first.GuestToken}), 200, "OK"))
	if again.Created || again.Player.ID != first.Player.ID || again.GuestToken != "" {
		t.Fatalf("again = %+v", again)
	}
	expect(t, login(m{"guest_token": "wrong"}), 401, "INVALID_CREDENTIALS")
	second := create()
	// Tắt chỉ chặn tạo mới.
	toggle(false)
	expect(t, login(nil), 403, "PROVIDER_DISABLED")
	expect(t, login(m{"guest_token": first.GuestToken}), 200, "OK")
	toggle(true)

	identities := func(access string) string {
		return string(expect(t, call(t, c, "GET", api+"/auth/identities", access, nil), 200, "OK").Data)
	}
	if got := identities(first.AccessToken); got != `{"has_password":false,"providers":[],"is_guest":true}` {
		t.Fatalf("identities = %s", got)
	}
	guests := func() int {
		return decode[struct {
			Total int `json:"total"`
		}](t, expect(t, call(t, root, "GET", adm+"/players?guest=true", "", nil), 200, "OK")).Total
	}
	if n := guests(); n != 2 {
		t.Fatalf("guests = %d", n)
	}

	// Đặt mật khẩu: tên trùng thì không đổi gì, thành công thì thành tài khoản thường.
	expect(t, call(t, c, "POST", api+"/auth/register", "", m{"username": "taken", "password": "password-1"}), 201, "OK")
	setPassword := func(body m) response { return call(t, c, "POST", api+"/auth/password", first.AccessToken, body) }
	expect(t, setPassword(m{"new_password": "password-1", "username": "taken"}), 409, "USERNAME_TAKEN")
	expect(t, setPassword(m{"new_password": "password-1", "username": "x"}), 400, "VALIDATION_ERROR")
	expect(t, login(m{"guest_token": first.GuestToken}), 200, "OK")
	expect(t, setPassword(m{"new_password": "password-1", "username": "Chosen.One"}), 200, "OK")
	expect(t, login(m{"guest_token": first.GuestToken}), 401, "INVALID_CREDENTIALS")
	upgraded := decode[guest](t, expect(t, call(t, c, "POST", api+"/auth/login", "", m{"username": "chosen.one", "password": "password-1"}), 200, "OK"))
	if upgraded.Player.ID != first.Player.ID || upgraded.Player.IsGuest {
		t.Fatalf("upgraded = %+v", upgraded)
	}
	expect(t, setPassword(m{"new_password": "password-2"}), 400, "VALIDATION_ERROR")
	expect(t, setPassword(m{"current_password": "password-1", "new_password": "password-2", "username": "other"}), 400, "VALIDATION_ERROR")
	expect(t, setPassword(m{"current_password": "password-1", "new_password": "password-2"}), 200, "OK")

	// Liên kết Google giữ id và user_data, guest token hết hiệu lực.
	expect(t, call(t, c, "PUT", api+"/me/data", second.AccessToken, m{"game_code": "chess", "user_data": m{"lvl": 3}, "version": 0}), 200, "OK")
	token := fake.token(rsaKey, "RS256", m{"sub": "guest-link", "email": ""})
	expect(t, call(t, c, "PUT", api+"/auth/identities", second.AccessToken, m{"provider": "google", "token": token}), 200, "OK")
	expect(t, login(m{"guest_token": second.GuestToken}), 401, "INVALID_CREDENTIALS")
	linked := decode[guest](t, expect(t, call(t, c, "POST", api+"/auth/social", "", m{"provider": "google", "token": token}), 200, "OK"))
	if linked.Player.ID != second.Player.ID || linked.Player.IsGuest {
		t.Fatalf("linked = %+v", linked)
	}
	if got := string(expect(t, call(t, c, "POST", api+"/me/data/read", linked.AccessToken, m{"game_code": "chess"}), 200, "OK").Data); got != `{"user_data":{"lvl":3},"version":1}` {
		t.Fatalf("data = %s", got)
	}
	if n := guests(); n != 0 {
		t.Fatalf("guests = %d", n)
	}

	// Xóa tài khoản khách cần guest token của chính mình.
	third, fourth := create(), create()
	remove := func(body m) response { return call(t, c, "POST", api+"/me/delete", third.AccessToken, body) }
	expect(t, remove(m{}), 400, "VALIDATION_ERROR")
	expect(t, remove(m{"guest_token": fourth.GuestToken}), 400, "VALIDATION_ERROR")
	expect(t, remove(m{"guest_token": third.GuestToken}), 200, "OK")
	expect(t, login(m{"guest_token": third.GuestToken}), 403, "ACCOUNT_ARCHIVED")

	// Đổi số ngày lưu trữ có hiệu lực ngay với tài khoản đã lưu trữ.
	purge := func() response { return call(t, root, "DELETE", adm+"/players/"+third.Player.ID, "", nil) }
	if _, err := e.db.Pool.Exec(context.Background(), `UPDATE players SET archived_at = now() - interval '2 days' WHERE id=$1`, third.Player.ID); err != nil {
		t.Fatal(err)
	}
	expect(t, purge(), 409, "INVALID_STATUS_TRANSITION")
	expect(t, call(t, root, "PUT", adm+"/config", "", m{"account_archive_days": 1}), 200, "OK")
	expect(t, purge(), 200, "OK")

	// Khách bị ban không đăng nhập lại được.
	expect(t, call(t, root, "POST", adm+"/players/"+fourth.Player.ID+"/bans", "", m{"reason": "cheating"}), 201, "OK")
	expect(t, login(m{"guest_token": fourth.GuestToken}), 403, "USER_BANNED")

	// Cấu hình: giá trị sai, quyền, và giữ trường không gửi.
	expect(t, call(t, root, "PUT", adm+"/config", "", m{"account_archive_days": 0}), 400, "VALIDATION_ERROR")
	saved := decode[struct {
		Enabled bool `json:"guest_login_enabled"`
		Days    int  `json:"account_archive_days"`
	}](t, expect(t, call(t, root, "GET", adm+"/config", "", nil), 200, "OK"))
	if !saved.Enabled || saved.Days != 1 {
		t.Fatalf("config = %+v", saved)
	}
	expect(t, call(t, c, "GET", adm+"/config", "", nil), 401, "UNAUTHENTICATED")
	staff := browser(t)
	user := decode[item](t, expect(t, call(t, staff, "POST", adm+"/auth/register", "",
		m{"username": "staff", "password": "staff-password", "display_name": "Staff", "email": "staff@example.com"}), 201, "OK"))
	expect(t, call(t, root, "POST", adm+"/admins/"+user.ID+"/approve", "", nil), 200, "OK")
	expect(t, call(t, staff, "POST", adm+"/auth/login", "", m{"username": "staff", "password": "staff-password"}), 200, "OK")
	expect(t, call(t, staff, "GET", adm+"/config", "", nil), 403, "FORBIDDEN")
	expect(t, call(t, staff, "PUT", adm+"/config", "", m{"guest_login_enabled": false}), 403, "FORBIDDEN")
}
