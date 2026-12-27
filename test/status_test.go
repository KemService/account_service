package test

import (
	"context"
	"net/http"
	"testing"
)

type verified struct {
	UserID    string `json:"user_id"`
	SessionID string `json:"session_id"`
}

func TestPlayerStatus(t *testing.T) {
	e := setup(t)
	c := http.DefaultClient
	root := browser(t)
	api := e.public.URL + "/api/v1"
	adm := e.admin.URL + "/api/admin"
	expect(t, call(t, root, "POST", adm+"/auth/login", "", m{"username": "root", "password": "root-password"}), 200, "OK")
	chess := decode[item](t, expect(t, call(t, root, "POST", adm+"/games", "", m{"code": "chess", "name": "Chess"}), 201, "OK"))
	secret := createKey(t, root, adm, "matchmaking").SecretKey

	cred := m{"username": "player.one", "password": "password-1"}
	first := decode[tokens](t, expect(t, call(t, c, "POST", api+"/auth/register", "", cred), 201, "OK"))
	second := decode[tokens](t, expect(t, call(t, c, "POST", api+"/auth/login", "", cred), 200, "OK"))
	verify := func(token string) verified {
		return decode[verified](t, expect(t, call(t, c, "POST", e.internal.URL+"/internal/users/authenticate", secret,
			m{"access_token": token, "game_code": "chess"}), 200, "OK"))
	}
	a, b := verify(first.AccessToken), verify(second.AccessToken)
	if a.UserID != first.Player.ID || a.SessionID == "" || a.SessionID == b.SessionID {
		t.Fatalf("verified = %+v %+v", a, b)
	}

	status := func(user, session, game string) response {
		return call(t, c, "GET", e.internal.URL+"/internal/users/"+user+"/status/"+game+"?session_id="+session, secret, nil)
	}
	if got := decode[verified](t, expect(t, status(a.UserID, a.SessionID, "chess"), 200, "OK")); got != a {
		t.Fatalf("status = %+v", got)
	}
	expect(t, status(a.UserID, "", "chess"), 400, "INVALID_REQUEST")
	expect(t, status(a.UserID, "nope", "chess"), 403, "INVALID_TOKEN")
	expect(t, status(chess.ID, a.SessionID, "chess"), 404, "NOT_FOUND")
	expect(t, status("nobody", a.SessionID, "chess"), 404, "NOT_FOUND")
	expect(t, status(a.UserID, a.SessionID, "unknown"), 404, "NOT_FOUND")
	other := decode[tokens](t, expect(t, call(t, c, "POST", api+"/auth/register", "",
		m{"username": "player.two", "password": "password-1"}), 201, "OK"))
	expect(t, status(other.Player.ID, a.SessionID, "chess"), 403, "INVALID_TOKEN")
	expect(t, call(t, c, "GET", e.internal.URL+"/internal/users/"+a.UserID+"/status/chess?session_id="+a.SessionID, "wrong", nil), 401, "UNAUTHORIZED")

	// Refresh giữ nguyên phiên; access token hết hạn không làm mất phiên.
	renewed := decode[tokens](t, expect(t, call(t, c, "POST", api+"/auth/refresh", "", m{"refresh_token": first.RefreshToken}), 200, "OK"))
	if got := verify(renewed.AccessToken); got != a {
		t.Fatalf("after refresh = %+v", got)
	}
	if _, err := e.db.Pool.Exec(context.Background(),
		`UPDATE player_sessions SET access_expires_at = now() - interval '1 second'`); err != nil {
		t.Fatal(err)
	}
	expect(t, status(a.UserID, a.SessionID, "chess"), 200, "OK")

	// Đăng xuất chỉ làm mất phiên đó; batch trả mỗi phần tử một kết quả.
	batch := e.internal.URL + "/internal/status/chess"
	fresh := decode[tokens](t, expect(t, call(t, c, "POST", api+"/auth/login", "", cred), 200, "OK"))
	d := verify(fresh.AccessToken)
	expect(t, call(t, c, "POST", api+"/auth/logout", fresh.AccessToken, nil), 200, "OK")
	expect(t, status(d.UserID, d.SessionID, "chess"), 403, "INVALID_TOKEN")
	got := decode[[]struct {
		verified
		Success   bool   `json:"success"`
		ErrorCode string `json:"error_code"`
	}](t, expect(t, call(t, c, "POST", batch, secret, m{"items": []any{a, d, a, "x", m{"user_id": a.UserID}}}), 200, "OK"))
	want := []string{"", "INVALID_TOKEN", "VALIDATION_ERROR", "INVALID_REQUEST", "INVALID_REQUEST"}
	if len(got) != len(want) {
		t.Fatalf("batch = %+v", got)
	}
	for i, code := range want {
		if got[i].ErrorCode != code || got[i].Success != (code == "") {
			t.Fatalf("batch[%d] = %+v, want %q", i, got[i], code)
		}
	}
	expect(t, call(t, c, "POST", batch, secret, m{"items": []any{}}), 400, "INVALID_REQUEST")

	// Ban, hết hạn phiên và chờ xóa tài khoản.
	expect(t, call(t, root, "POST", adm+"/players/"+a.UserID+"/bans", "", m{"game_id": chess.ID, "reason": "cheating"}), 201, "OK")
	expect(t, status(a.UserID, a.SessionID, "chess"), 403, "USER_BANNED")
	if _, err := e.db.Pool.Exec(context.Background(),
		`UPDATE player_sessions SET refresh_expires_at = now() - interval '1 second' WHERE id=$1`, b.SessionID); err != nil {
		t.Fatal(err)
	}
	expect(t, status(b.UserID, b.SessionID, "chess"), 403, "INVALID_TOKEN")
	other = decode[tokens](t, expect(t, call(t, c, "POST", api+"/auth/login", "",
		m{"username": "player.two", "password": "password-1"}), 200, "OK"))
	expect(t, call(t, c, "POST", api+"/me/delete", other.AccessToken, m{"current_password": "password-1"}), 200, "OK")
	if r := expect(t, status(other.Player.ID, a.SessionID, "chess"), 403, "ACCOUNT_ARCHIVED"); string(r.Data) != "null" {
		t.Fatalf("data = %s", r.Data)
	}
}
