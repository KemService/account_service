package test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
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

	statusURL := e.internal.URL + "/internal/users/status"
	status := func(user, session, game string) response {
		return call(t, c, "POST", statusURL, secret, m{"user_id": user, "session_id": session, "game_code": game})
	}
	if got := decode[verified](t, expect(t, status(a.UserID, a.SessionID, "chess"), 200, "OK")); got != a {
		t.Fatalf("status = %+v", got)
	}
	// read_user_data là tùy chọn; không gửi thì không có user_data.
	read := func(value any) response {
		return call(t, c, "POST", statusURL, secret,
			m{"user_id": a.UserID, "session_id": a.SessionID, "game_code": "chess", "read_user_data": value})
	}
	withData := fmt.Sprintf(`{"user_id":"%s","session_id":"%s","user_data":{},"user_data_version":0}`, a.UserID, a.SessionID)
	if r := expect(t, read(true), 200, "OK"); string(r.Data) != withData {
		t.Fatalf("data = %s", r.Data)
	}
	for _, r := range []response{status(a.UserID, a.SessionID, "chess"), read(false)} {
		if expect(t, r, 200, "OK"); strings.Contains(string(r.Data), "user_data") {
			t.Fatalf("data = %s", r.Data)
		}
	}
	expect(t, read("yes"), 400, "INVALID_REQUEST")
	expect(t, status(a.UserID, "", "chess"), 400, "INVALID_REQUEST")
	expect(t, status("", a.SessionID, "chess"), 400, "INVALID_REQUEST")
	expect(t, status(a.UserID, a.SessionID, ""), 400, "INVALID_REQUEST")
	expect(t, status(a.UserID, "nope", "chess"), 403, "INVALID_TOKEN")
	expect(t, status(chess.ID, a.SessionID, "chess"), 404, "NOT_FOUND")
	expect(t, status("nobody", a.SessionID, "chess"), 404, "NOT_FOUND")
	expect(t, status(a.UserID, a.SessionID, "unknown"), 404, "NOT_FOUND")
	other := decode[tokens](t, expect(t, call(t, c, "POST", api+"/auth/register", "",
		m{"username": "player.two", "password": "password-1"}), 201, "OK"))
	expect(t, status(other.Player.ID, a.SessionID, "chess"), 403, "INVALID_TOKEN")
	expect(t, call(t, c, "POST", statusURL, "wrong", m{}), 401, "UNAUTHORIZED")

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
	batch := e.internal.URL + "/internal/users/status/batch"
	fresh := decode[tokens](t, expect(t, call(t, c, "POST", api+"/auth/login", "", cred), 200, "OK"))
	d := verify(fresh.AccessToken)
	expect(t, call(t, c, "POST", api+"/auth/logout", fresh.AccessToken, nil), 200, "OK")
	expect(t, status(d.UserID, d.SessionID, "chess"), 403, "INVALID_TOKEN")
	got := decode[[]struct {
		verified
		Success   bool   `json:"success"`
		ErrorCode string `json:"error_code"`
	}](t, expect(t, call(t, c, "POST", batch, secret, m{"game_code": "chess", "items": []any{a, d, a, "x", m{"user_id": a.UserID}}}), 200, "OK"))
	want := []string{"", "INVALID_TOKEN", "VALIDATION_ERROR", "INVALID_REQUEST", "INVALID_REQUEST"}
	if len(got) != len(want) {
		t.Fatalf("batch = %+v", got)
	}
	for i, code := range want {
		if got[i].ErrorCode != code || got[i].Success != (code == "") {
			t.Fatalf("batch[%d] = %+v, want %q", i, got[i], code)
		}
	}
	items := batchItems(t, call(t, c, "POST", batch, secret, m{"game_code": "chess", "items": []any{a, d}, "read_user_data": true}))
	if len(items) != 2 || string(items[0].Data) != withData || string(items[1].Data) != "null" {
		t.Fatalf("batch = %+v", items)
	}
	expect(t, call(t, c, "POST", batch, secret, m{"game_code": "chess", "items": []any{}}), 400, "INVALID_REQUEST")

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
