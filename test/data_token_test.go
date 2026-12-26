package test

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"
)

type dataToken struct {
	Token     string    `json:"data_token"`
	ExpiresAt time.Time `json:"data_token_expires_at"`
}

func TestDataTokens(t *testing.T) {
	e := setup(t)
	c := http.DefaultClient
	root := browser(t)
	api := e.public.URL + "/api/v1"
	adm := e.admin.URL + "/api/admin"
	expect(t, call(t, root, "POST", adm+"/auth/login", "", m{"username": "root", "password": "root-password"}), 200, "OK")
	register := func(name string) tokens {
		t.Helper()
		return decode[tokens](t, expect(t, call(t, c, "POST", api+"/auth/register", "", m{"username": name, "password": "password-1"}), 201, "OK"))
	}
	one, two := register("player_one"), register("player_two")
	chess := decode[item](t, expect(t, call(t, root, "POST", adm+"/games", "", m{"code": "chess", "name": "Chess"}), 201, "OK"))
	secret := createKey(t, root, adm, "matchmaking").SecretKey

	const ask = "?create_data_token=true"
	mine := api + "/me/data/chess"
	internal := func(id string) string { return e.internal.URL + "/internal/users/" + id + "/data/chess" }
	theirs := internal(one.Player.ID)
	target := api + "/data"

	// create đọc user_data kèm xin token và kiểm tra thời hạn; seconds 0 là không gửi thời hạn.
	create := func(url, bearer string, seconds int) string {
		t.Helper()
		query, want := ask, 300*time.Second
		if seconds != 0 {
			query, want = fmt.Sprintf("%s&data_token_expires_in=%d", ask, seconds), time.Duration(seconds)*time.Second
		}
		r := expect(t, call(t, c, "GET", url+query, bearer, nil), 200, "OK")
		got := decode[dataToken](t, r)
		if left := time.Until(got.ExpiresAt); left > want+time.Minute || left < want-time.Minute {
			t.Fatalf("expires in %v, want %v", left, want)
		}
		if !strings.Contains(string(r.Data), `"user_data":`) {
			t.Fatalf("data = %s", r.Data)
		}
		return got.Token
	}
	read := func(token, want string) {
		t.Helper()
		if got := string(expect(t, call(t, c, "GET", target, token, nil), 200, "OK").Data); got != want {
			t.Fatalf("data = %s, want %s", got, want)
		}
	}
	write := func(token, data string, version int) response {
		t.Helper()
		return call(t, c, "PUT", target, token, m{"user_data": m{"v": data}, "version": version})
	}
	rejected := func(token string) {
		t.Helper()
		expect(t, call(t, c, "GET", target, token, nil), 401, "INVALID_TOKEN")
		expect(t, write(token, "x", 0), 401, "INVALID_TOKEN")
	}
	count := func() (n int) {
		t.Helper()
		if err := e.db.Pool.QueryRow(context.Background(), `SELECT count(*) FROM data_tokens`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}

	// Chỉ tạo token khi được yêu cầu.
	for _, query := range []string{"", "?create_data_token=false&data_token_expires_in=abc", "?data_token_expires_in=60"} {
		for url, bearer := range map[string]string{mine: one.AccessToken, theirs: secret} {
			if got := string(expect(t, call(t, c, "GET", url+query, bearer, nil), 200, "OK").Data); got != `{"user_data":{},"version":0}` {
				t.Fatalf("data = %s", got)
			}
		}
	}
	if n := count(); n != 0 {
		t.Fatalf("tokens = %d", n)
	}
	expect(t, call(t, c, "GET", theirs+ask, one.AccessToken, nil), 401, "UNAUTHORIZED")
	for _, query := range []string{"?create_data_token=yes", ask + "&data_token_expires_in=-1", ask + "&data_token_expires_in=0",
		ask + "&data_token_expires_in=86401", ask + "&data_token_expires_in=abc"} {
		expect(t, call(t, c, "GET", mine+query, one.AccessToken, nil), 400, "VALIDATION_ERROR")
		expect(t, call(t, c, "GET", theirs+query, secret, nil), 400, "VALIDATION_ERROR")
	}
	expect(t, call(t, c, "GET", internal(chess.ID)+ask, secret, nil), 404, "NOT_FOUND")
	// API tạo token riêng đã bỏ.
	expect(t, call(t, c, "POST", mine+"/tokens", one.AccessToken, nil), 404, "NOT_FOUND")
	expect(t, call(t, c, "POST", theirs+"/tokens", secret, nil), 404, "NOT_FOUND")

	player := create(mine, one.AccessToken, 0)
	service := create(theirs, secret, 86400)
	rejected("")
	rejected("wrong")
	rejected(one.AccessToken)
	// Data token không tự xin thêm token được.
	read(player, `{"user_data":{},"version":0}`)
	if r := expect(t, call(t, c, "GET", target+ask, player, nil), 200, "OK"); strings.Contains(string(r.Data), "data_token") {
		t.Fatalf("data = %s", r.Data)
	}

	// Đọc nhiều lần; ghi lỗi không mất token; ghi thành công đúng một lần.
	read(player, `{"user_data":{},"version":0}`)
	read(player, `{"user_data":{},"version":0}`)
	expect(t, write(player, "a", 5), 409, "DATA_CONFLICT")
	expect(t, call(t, c, "PUT", target, player, m{"user_data": 1, "version": 0}), 400, "VALIDATION_ERROR")
	expect(t, call(t, c, "PUT", target, player, "text"), 400, "INVALID_REQUEST")
	expect(t, write(player, "a", 0), 200, "OK")
	rejected(player)
	// Token còn lại không bị ảnh hưởng.
	read(service, `{"user_data":{"v":"a"},"version":1}`)
	expect(t, write(service, "b", 1), 200, "OK")
	rejected(service)

	// Ghi đồng thời bằng một token chỉ một lần thành công.
	shared := create(theirs, secret, 0)
	statuses := make(chan int, 8)
	for range cap(statuses) {
		go func() {
			req, _ := http.NewRequest("PUT", target, strings.NewReader(`{"user_data":{"v":"c"},"version":2}`))
			req.Header.Set("Authorization", "Bearer "+shared)
			res, err := c.Do(req)
			if err != nil {
				statuses <- 0
				return
			}
			res.Body.Close()
			statuses <- res.StatusCode
		}()
	}
	counts := map[int]int{}
	for range cap(statuses) {
		counts[<-statuses]++
	}
	if counts[200] != 1 || counts[401] != cap(statuses)-1 {
		t.Fatalf("statuses = %v", counts)
	}

	// Hết hạn bị từ chối ngay, Cleanup xóa dòng và giữ token còn hạn.
	old, fresh := create(theirs, secret, 0), create(theirs, secret, 0)
	if _, err := e.db.Pool.Exec(context.Background(), `UPDATE data_tokens SET expires_at=now() WHERE token_hash=
		(SELECT token_hash FROM data_tokens ORDER BY created_at LIMIT 1)`); err != nil {
		t.Fatal(err)
	}
	rejected(old)
	if err := e.cleanup(context.Background()); err != nil {
		t.Fatal(err)
	}
	if n := count(); n != 1 {
		t.Fatalf("tokens left = %d", n)
	}
	read(fresh, `{"user_data":{"v":"c"},"version":3}`)

	// Đăng xuất hủy token người chơi tạo, không hủy token dịch vụ tạo.
	player = create(mine, one.AccessToken, 0)
	expect(t, call(t, c, "POST", api+"/auth/logout", one.AccessToken, nil), 200, "OK")
	rejected(player)
	read(fresh, `{"user_data":{"v":"c"},"version":3}`)

	// Authenticate: chỉ tạo token khi được yêu cầu.
	authenticate := func(extra m) response {
		t.Helper()
		body := m{"access_token": two.AccessToken, "game_code": "chess", "read_user_data": true}
		for k, v := range extra {
			body[k] = v
		}
		return call(t, c, "POST", e.internal.URL+"/internal/users/authenticate", secret, body)
	}
	for _, extra := range []m{nil, {"create_data_token": false, "data_token_expires_in": -5}} {
		if r := expect(t, authenticate(extra), 200, "OK"); strings.Contains(string(r.Data), "data_token") {
			t.Fatalf("data = %s", r.Data)
		}
	}
	for _, bad := range []int{0, 86401} {
		r := expect(t, authenticate(m{"create_data_token": true, "data_token_expires_in": bad}), 400, "INVALID_REQUEST")
		if string(r.Data) != "null" {
			t.Fatalf("data = %s", r.Data)
		}
	}
	got := decode[struct {
		Token     string    `json:"data_token"`
		ExpiresAt time.Time `json:"data_token_expires_at"`
	}](t, expect(t, authenticate(m{"create_data_token": true, "data_token_expires_in": 7200}), 200, "OK"))
	if left := time.Until(got.ExpiresAt); left < 119*time.Minute || left > 121*time.Minute {
		t.Fatalf("expires in %v", left)
	}
	read(got.Token, `{"user_data":{},"version":0}`)

	// Game tắt.
	expect(t, call(t, root, "PATCH", adm+"/games/"+chess.ID, "", m{"active": false}), 200, "OK")
	expect(t, call(t, c, "GET", target, got.Token, nil), 403, "GAME_DISABLED")
	expect(t, write(got.Token, "x", 0), 403, "GAME_DISABLED")
	expect(t, call(t, c, "GET", theirs+ask, secret, nil), 403, "GAME_DISABLED")
	expect(t, call(t, root, "PATCH", adm+"/games/"+chess.ID, "", m{"active": true}), 200, "OK")

	// Bị ban thì không tạo, đọc hay ghi được, kể cả token dịch vụ tạo.
	for i, ban := range []m{{"game_id": chess.ID, "reason": "cheating"}, {"reason": "cheating"}} {
		id := []string{two.Player.ID, one.Player.ID}[i]
		token := []string{got.Token, fresh}[i]
		expect(t, call(t, root, "POST", adm+"/players/"+id+"/bans", "", ban), 201, "OK")
		expect(t, call(t, c, "GET", target, token, nil), 403, "USER_BANNED")
		expect(t, write(token, "x", 0), 403, "USER_BANNED")
		// Dịch vụ vẫn đọc được người bị ban nhưng không xin được token.
		expect(t, call(t, c, "GET", internal(id), secret, nil), 200, "OK")
		expect(t, call(t, c, "GET", internal(id)+ask, secret, nil), 403, "USER_BANNED")
	}
	expect(t, call(t, c, "GET", mine+ask, two.AccessToken, nil), 403, "USER_BANNED")

	// Tài khoản đã yêu cầu xóa.
	three := register("player_three")
	url := internal(three.Player.ID)
	archived := create(url, secret, 0)
	expect(t, call(t, c, "POST", api+"/me/delete", three.AccessToken, m{"current_password": "password-1"}), 200, "OK")
	expect(t, call(t, c, "GET", target, archived, nil), 403, "ACCOUNT_ARCHIVED")
	expect(t, write(archived, "x", 0), 403, "ACCOUNT_ARCHIVED")
	expect(t, call(t, c, "GET", url+ask, secret, nil), 403, "ACCOUNT_ARCHIVED")
}
