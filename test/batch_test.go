package test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

type batchResult struct {
	UserID    string          `json:"user_id"`
	ErrorCode string          `json:"error_code"`
	Data      json.RawMessage `json:"data"`
}

// batchItems giải mã kết quả API nhiều và kiểm tra mỗi phần tử theo đúng khung phản hồi.
func batchItems(t *testing.T, r response) []batchResult {
	t.Helper()
	items := decode[[]struct {
		batchResult
		Success      *bool   `json:"success"`
		ErrorMessage *string `json:"error_message"`
	}](t, expect(t, r, 200, "OK"))
	out := make([]batchResult, len(items))
	for i, item := range items {
		ok := item.ErrorCode == ""
		if item.Success == nil || item.ErrorMessage == nil || len(item.Data) == 0 ||
			*item.Success != ok || (*item.ErrorMessage == "") != ok {
			t.Fatalf("item %d has wrong envelope: %s", i, r.Data)
		}
		out[i] = item.batchResult
	}
	return out
}

func TestBatchUserData(t *testing.T) {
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
	one, two, gone := register("player_one"), register("player_two"), register("player_gone")
	expect(t, call(t, c, "POST", api+"/me/delete", gone.AccessToken, m{"current_password": "password-1"}), 200, "OK")
	expect(t, call(t, root, "POST", adm+"/games", "", m{"code": "chess", "name": "Chess", "max_user_data_kb": 1}), 201, "OK")
	secret := createKey(t, root, adm, "matchmaking").SecretKey

	path := "/internal/users/data/batch"
	target := e.internal.URL + path
	const missing = "00000000-0000-0000-0000-000000000000"

	// results kiểm tra từng phần tử theo thứ tự: user_id, error_code và data.
	results := func(r response, want ...batchResult) {
		t.Helper()
		got := batchItems(t, r)
		if len(got) != len(want) {
			t.Fatalf("data = %s", r.Data)
		}
		for i, w := range want {
			g := got[i]
			if g.UserID != w.UserID || g.ErrorCode != w.ErrorCode || (w.Data != nil && string(g.Data) != string(w.Data)) {
				t.Fatalf("item %d = %s %q %s, want %s %q %s", i, g.UserID, g.ErrorCode, g.Data, w.UserID, w.ErrorCode, w.Data)
			}
		}
	}
	ok := func(id, data string, version int) batchResult {
		return batchResult{UserID: id, Data: json.RawMessage(fmt.Sprintf(`{"user_data":%s,"version":%d}`, data, version))}
	}
	fail := func(id, code string) batchResult { return batchResult{UserID: id, ErrorCode: code} }
	entry := func(id string, data any, version int) m {
		return m{"user_id": id, "user_data": data, "version": version}
	}
	put := func(items ...any) response {
		t.Helper()
		return call(t, c, "PUT", target, secret, m{"game_code": "chess", "items": items})
	}
	get := func(ids ...string) response {
		t.Helper()
		return call(t, c, "POST", target+"/read", secret, m{"game_code": "chess", "user_ids": ids})
	}
	a, b := one.Player.ID, two.Player.ID

	results(put(entry(a, m{"mmr": 1}, 0), entry(b, m{"mmr": 2}, 0)), ok(a, `{"mmr":1}`, 1), ok(b, `{"mmr":2}`, 1))
	results(get(b, a), ok(b, `{"mmr":2}`, 1), ok(a, `{"mmr":1}`, 1))

	// Phần tử lỗi không chặn phần tử khác; DATA_CONFLICT kèm bản hiện tại.
	results(put(
		entry(a, m{"mmr": 9}, 0),
		entry(missing, m{}, 0),
		entry("nope", m{}, 0),
		entry(gone.Player.ID, m{}, 0),
		"text",
		entry(b, m{"mmr": 3}, 1),
		entry(strings.ToUpper(b), m{"mmr": 4}, 2),
	),
		batchResult{a, "DATA_CONFLICT", json.RawMessage(`{"user_data":{"mmr":1},"version":1}`)},
		fail(missing, "NOT_FOUND"),
		fail("nope", "NOT_FOUND"),
		fail(gone.Player.ID, "ACCOUNT_ARCHIVED"),
		fail("", "NOT_FOUND"),
		ok(b, `{"mmr":3}`, 2),
		fail(strings.ToUpper(b), "VALIDATION_ERROR"),
	)
	results(put(entry(a, []int{1}, 1), entry(b, m{"a": strings.Repeat("x", 1024)}, 2)),
		fail(a, "VALIDATION_ERROR"), fail(b, "VALIDATION_ERROR"))
	results(get(a, missing, gone.Player.ID, a, b),
		ok(a, `{"mmr":1}`, 1), fail(missing, "NOT_FOUND"), fail(gone.Player.ID, "ACCOUNT_ARCHIVED"),
		fail(a, "VALIDATION_ERROR"), ok(b, `{"mmr":3}`, 2))

	// Quá 20: chỉ phần dư bị từ chối, phần dư không được ghi và gửi lại được.
	ids := make([]string, 0, 22)
	items := make([]any, 0, 22)
	want := make([]batchResult, 0, 22)
	for i := range 20 {
		id := fmt.Sprintf("00000000-0000-0000-0000-%012d", i+1)
		ids, items, want = append(ids, id), append(items, entry(id, m{}, 0)), append(want, fail(id, "NOT_FOUND"))
	}
	for _, id := range []string{a, b} {
		ids, items, want = append(ids, id), append(items, entry(id, m{"mmr": 100}, 1)), append(want, fail(id, "BATCH_LIMIT_EXCEEDED"))
	}
	results(put(items...), want...)
	results(get(ids...), want...)
	results(get(a), ok(a, `{"mmr":1}`, 1))
	results(put(items[20:]...), ok(a, `{"mmr":100}`, 2), fail(b, "DATA_CONFLICT"))

	// Lỗi cả request.
	expect(t, get(), 400, "INVALID_REQUEST")
	expect(t, put(), 400, "INVALID_REQUEST")
	expect(t, call(t, c, "PUT", target, secret, "text"), 400, "INVALID_REQUEST")
	expect(t, call(t, c, "POST", target+"/read", secret, m{"game_code": "unknown", "user_ids": []string{a}}), 404, "NOT_FOUND")
	for method, suffix := range map[string]string{"POST": "/read", "PUT": ""} {
		expect(t, call(t, c, method, target+suffix, one.AccessToken, m{}), 401, "UNAUTHORIZED")
		expect(t, call(t, c, method, e.public.URL+path+suffix, secret, m{}), 404, "NOT_FOUND")
	}
}

func TestBatchAuthenticate(t *testing.T) {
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
	one, two, banned := register("player_one"), register("player_two"), register("player_banned")
	game := decode[item](t, expect(t, call(t, root, "POST", adm+"/games", "", m{"code": "chess", "name": "Chess"}), 201, "OK"))
	expect(t, call(t, root, "POST", adm+"/players/"+banned.Player.ID+"/bans", "",
		m{"game_id": game.ID, "reason": "cheating", "duration_hours": 24}), 201, "OK")
	secret := createKey(t, root, adm, "matchmaking").SecretKey

	path := "/internal/users/authenticate/batch"
	auth := func(code string, tokens ...any) response {
		t.Helper()
		return call(t, c, "POST", e.internal.URL+path, secret, m{"game_code": code, "access_tokens": tokens})
	}
	// results kiểm tra từng phần tử theo thứ tự: user_id khi thành công, error_code khi lỗi.
	results := func(r response, want ...string) {
		t.Helper()
		got := batchItems(t, r)
		if len(got) != len(want) {
			t.Fatalf("data = %s", r.Data)
		}
		for i, w := range want {
			value, data := got[i].ErrorCode, "null"
			switch value {
			case "":
				var v verified
				if err := json.Unmarshal(got[i].Data, &v); err != nil || v.SessionID == "" {
					t.Fatalf("item %d = %s", i, got[i].Data)
				}
				value, data = v.UserID, string(got[i].Data)
			case "VALIDATION_ERROR":
				data = `{"field":"access_token"}`
			}
			if value != w || string(got[i].Data) != data {
				t.Fatalf("item %d = %s %s, want %s", i, got[i].ErrorCode, got[i].Data, w)
			}
		}
	}

	results(auth("chess", two.AccessToken, "nope", banned.AccessToken, 5, nil, "", one.AccessToken, two.AccessToken),
		two.Player.ID, "INVALID_TOKEN", "USER_BANNED", "INVALID_REQUEST", "INVALID_REQUEST", "INVALID_TOKEN",
		one.Player.ID, "VALIDATION_ERROR")

	// read_user_data áp dụng cho mọi token; phần tử lỗi vẫn có data null.
	r := call(t, c, "POST", e.internal.URL+path, secret,
		m{"game_code": "chess", "access_tokens": []any{one.AccessToken, "nope"}, "read_user_data": true})
	got := batchItems(t, r)
	if len(got) != 2 || !strings.Contains(string(got[0].Data), `"user_data":{},"user_data_version":0`) || string(got[1].Data) != "null" {
		t.Fatalf("data = %s", r.Data)
	}
	if plain := auth("chess", one.AccessToken); strings.Contains(string(plain.Data), "user_data") {
		t.Fatalf("data = %s", plain.Data)
	}

	// Không gửi game_code: chỉ xét ban toàn cục; read_user_data thì cần game.
	noGame := func(body m) response {
		t.Helper()
		return call(t, c, "POST", e.internal.URL+path, secret, body)
	}
	results(noGame(m{"access_tokens": []any{banned.AccessToken, "nope"}}), banned.Player.ID, "INVALID_TOKEN")
	expect(t, noGame(m{"access_tokens": []any{one.AccessToken}, "read_user_data": true}), 400, "INVALID_REQUEST")

	// Quá 20: phần dư không được xác thực và gửi lại được.
	list := make([]any, 0, 22)
	want := make([]string, 0, 22)
	for i := range 20 {
		list, want = append(list, fmt.Sprintf("wrong-%d", i)), append(want, "INVALID_TOKEN")
	}
	list = append(list, one.AccessToken, two.AccessToken)
	want = append(want, "BATCH_LIMIT_EXCEEDED", "BATCH_LIMIT_EXCEEDED")
	results(auth("chess", list...), want...)
	results(auth("chess", list[20:]...), one.Player.ID, two.Player.ID)

	// Lỗi cả request.
	expect(t, auth("chess"), 400, "INVALID_REQUEST")
	results(auth("", one.AccessToken), one.Player.ID)
	expect(t, auth("unknown", one.AccessToken), 404, "NOT_FOUND")
	expect(t, call(t, c, "POST", e.internal.URL+path, "wrong", m{}), 401, "UNAUTHORIZED")
	expect(t, call(t, c, "POST", e.public.URL+path, secret, m{}), 404, "NOT_FOUND")
	expect(t, call(t, root, "PATCH", adm+"/games/"+game.ID, "", m{"active": false}), 200, "OK")
	expect(t, auth("chess", one.AccessToken), 403, "GAME_DISABLED")
}
