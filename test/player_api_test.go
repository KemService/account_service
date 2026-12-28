package test

import (
	"context"
	"net/http"
	"strings"
	"testing"
)

func TestPlayerGamesAndBans(t *testing.T) {
	e := setup(t)
	c := http.DefaultClient
	root := browser(t)
	api := e.public.URL + "/api/v1"
	adm := e.admin.URL + "/api/admin"
	expect(t, call(t, root, "POST", adm+"/auth/login", "", m{"username": "root", "password": "root-password"}), 200, "OK")

	register := func(name string) tokens {
		return decode[tokens](t, expect(t, call(t, c, "POST", api+"/auth/register", "", m{"username": name, "password": "password-1"}), 201, "OK"))
	}
	me, other := register("player.one"), register("player.two")
	get := func(path string) response { return call(t, c, "GET", api+path, me.AccessToken, nil) }
	post := func(path string, body m) response { return call(t, c, "POST", api+path, me.AccessToken, body) }
	// data so sánh nguyên văn JSON trả về.
	data := func(r response, want string) {
		t.Helper()
		if got := string(expect(t, r, 200, "OK").Data); got != want {
			t.Fatalf("data = %s, want %s", got, want)
		}
	}

	for _, route := range []struct{ method, path string }{
		{"GET", "/games"}, {"GET", "/me/games"}, {"POST", "/me/games/read"}, {"GET", "/me/bans"}, {"POST", "/me/ban/read"},
	} {
		expect(t, call(t, c, route.method, api+route.path, "", m{}), 401, "INVALID_TOKEN")
	}

	data(get("/games"), `{"items":[]}`)
	data(get("/me/games"), `{"items":[]}`)
	data(get("/me/bans"), `{"account":null,"games":[]}`)

	newGame := func(code, name string) string {
		return decode[item](t, expect(t, call(t, root, "POST", adm+"/games", "", m{"code": code, "name": name}), 201, "OK")).ID
	}
	chess, poker, old := newGame("chess", "Chess"), newGame("poker", "Aces Poker"), newGame("old", "Old Game")
	disable := func(id string) {
		expect(t, call(t, root, "PATCH", adm+"/games/"+id, "", m{"active": false}), 200, "OK")
	}

	// Đã chơi: chỉ sau khi lưu user_data.
	data(post("/me/games/read", m{"game_code": "CHESS"}), `{"game_code":"chess","played":false}`)
	expect(t, post("/me/data/read", m{"game_code": "chess"}), 200, "OK")
	data(post("/me/games/read", m{"game_code": "chess"}), `{"game_code":"chess","played":false}`)
	save := func(token, code string) {
		expect(t, call(t, c, "PUT", api+"/me/data", token, m{"game_code": code, "user_data": m{}, "version": 0}), 200, "OK")
	}
	save(me.AccessToken, "old")
	save(me.AccessToken, "chess")
	save(other.AccessToken, "poker")
	data(post("/me/games/read", m{"game_code": "chess"}), `{"game_code":"chess","played":true}`)
	data(post("/me/games/read", m{"game_code": "poker"}), `{"game_code":"poker","played":false}`)
	expect(t, post("/me/games/read", m{}), 400, "INVALID_REQUEST")
	expect(t, post("/me/games/read", m{"game_code": "nope"}), 404, "NOT_FOUND")

	disable(old)
	data(get("/games"), `{"items":[{"code":"poker","name":"Aces Poker"},{"code":"chess","name":"Chess"}]}`)
	expect(t, post("/me/games/read", m{"game_code": "old"}), 403, "GAME_DISABLED")
	// Game đã tắt vẫn nằm trong lịch sử chơi, mới lưu trước.
	played := decode[struct {
		Items []struct {
			Code   string `json:"code"`
			Name   string `json:"name"`
			Active bool   `json:"active"`
		} `json:"items"`
	}](t, expect(t, get("/me/games"), 200, "OK")).Items
	if len(played) != 2 || played[0].Code != "chess" || !played[0].Active || played[1].Code != "old" || played[1].Active {
		t.Fatalf("played = %+v", played)
	}

	// Ban theo game.
	bans := adm + "/players/" + me.Player.ID + "/bans"
	ban := func(body m) string {
		return decode[item](t, expect(t, call(t, root, "POST", bans, "", body), 201, "OK")).ID
	}
	const clean = `{"banned":false,"ban":null}`
	data(post("/me/ban/read", m{}), clean)
	// Lệnh đã gỡ và đã hết hạn không tính.
	lifted := ban(m{"reason": "lifted"})
	expect(t, call(t, root, "POST", adm+"/bans/"+lifted+"/lift", "", nil), 200, "OK")
	if _, err := e.db.Pool.Exec(context.Background(),
		`INSERT INTO bans (player_id, reason, expires_at, created_by) VALUES ($1,'expired',now()-interval '1 hour','root')`,
		me.Player.ID); err != nil {
		t.Fatal(err)
	}
	data(post("/me/ban/read", m{}), clean)
	data(get("/me/bans"), `{"account":null,"games":[]}`)

	// Cùng một game: chỉ lệnh kéo dài nhất.
	ban(m{"game_id": chess, "reason": "short", "duration_hours": 1})
	ban(m{"game_id": chess, "reason": "cheating"})
	ban(m{"game_id": poker, "reason": "abuse"})
	data(post("/me/ban/read", m{}), clean)
	data(post("/me/ban/read", m{"game_code": "chess"}), `{"banned":true,"ban":{"scope":"game","reason":"cheating","expires_at":null}}`)
	data(get("/me/bans"), `{"account":null,"games":[`+
		`{"game_code":"poker","name":"Aces Poker","reason":"abuse","expires_at":null},`+
		`{"game_code":"chess","name":"Chess","reason":"cheating","expires_at":null}]}`)
	// Bị ban ở game vẫn xem được là đã chơi.
	data(post("/me/games/read", m{"game_code": "chess"}), `{"game_code":"chess","played":true}`)
	expect(t, post("/me/ban/read", m{"game_code": "nope"}), 404, "NOT_FOUND")
	expect(t, post("/me/ban/read", m{"game_code": "old"}), 403, "GAME_DISABLED")
	disable(poker)
	if got := string(expect(t, get("/me/bans"), 200, "OK").Data); !strings.Contains(got, `"game_code":"poker"`) {
		t.Fatalf("bans = %s", got)
	}

	// Ban toàn tài khoản: hai API ban vẫn trả lời, các API khác bị chặn.
	ban(m{"reason": "fraud"})
	const account = `{"banned":true,"ban":{"scope":"account","reason":"fraud","expires_at":null}}`
	data(post("/me/ban/read", m{}), account)
	data(post("/me/ban/read", m{"game_code": "chess"}), account)
	if got := string(expect(t, get("/me/bans"), 200, "OK").Data); !strings.HasPrefix(got, `{"account":{"reason":"fraud","expires_at":null}`) {
		t.Fatalf("bans = %s", got)
	}
	for _, r := range []response{get("/games"), get("/me/games"), post("/me/games/read", m{"game_code": "chess"})} {
		expect(t, r, 403, "USER_BANNED")
	}
	// Người chơi khác không thấy gì của người này.
	data(call(t, c, "GET", api+"/me/bans", other.AccessToken, nil), `{"account":null,"games":[]}`)
}
