// Package test chạy toàn bộ API trên PostgreSQL thật (đặt TEST_DATABASE_URL).
package test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/KemService/account_service/internal/app"
	"github.com/KemService/account_service/internal/platform/config"
	"github.com/KemService/account_service/internal/platform/postgres"
	"github.com/KemService/account_service/internal/platform/security"
	"github.com/KemService/account_service/migrations"
)

type response struct {
	Status       int
	Success      bool            `json:"success"`
	ErrorCode    *string         `json:"error_code"`
	ErrorMessage *string         `json:"error_message"`
	Data         json.RawMessage `json:"data"`
}

type env struct {
	public, admin, internal *httptest.Server
	db                      *postgres.DB
}

// setup tạo một schema riêng để test không đụng dữ liệu khác.
func setup(t *testing.T, options ...func(*config.Config)) env {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	base, err := postgres.Open(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("test_%d", time.Now().UnixNano())
	if _, err := base.Pool.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	db, err := postgres.Open(ctx, u.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		db.Close()
		_, _ = base.Pool.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE")
		base.Close()
	})
	// Chạy hai lần: lần sau phải không làm gì.
	for range 2 {
		if err := db.Migrate(ctx, migrations.Files); err != nil {
			t.Fatal(err)
		}
	}
	cfg := &config.Config{
		AccessTTL: time.Hour, RefreshTTL: 24 * time.Hour,
		LoginMaxFailures: 3, LoginWindow: time.Minute, IPPerMinute: 1000,
		AdminInitUser: "root", AdminInitPassword: "root-password", AdminSessionTTL: time.Hour,
		AdminWebDir:  t.TempDir(),
		PublicAPIURL: "https://api.example.com", InternalAPIURL: "http://account:8092",
	}
	for _, option := range options {
		option(cfg)
	}
	h, err := app.Build(ctx, cfg, db)
	if err != nil {
		t.Fatal(err)
	}
	e := env{httptest.NewServer(h.Public), httptest.NewServer(h.Admin), httptest.NewServer(h.Internal), db}
	t.Cleanup(func() { e.public.Close(); e.admin.Close(); e.internal.Close() })
	return e
}

func call(t *testing.T, client *http.Client, method, target, bearer string, body any) response {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req, err := http.NewRequest(method, target, &buf)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	if bearer != "" {
		req.Header.Set("Authorization", "Bearer "+bearer)
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	out := response{Status: res.StatusCode}
	if err := json.NewDecoder(res.Body).Decode(&out); err != nil {
		t.Fatalf("%s %s: status %d: %v", method, target, res.StatusCode, err)
	}
	return out
}

func expect(t *testing.T, r response, status int, code string) response {
	t.Helper()
	// "OK" là phản hồi thành công: error_code và error_message đều rỗng.
	want := code
	if code == "OK" {
		want = ""
	}
	if r.ErrorCode == nil || r.ErrorMessage == nil || len(r.Data) == 0 {
		t.Fatalf("got %d %s: response is missing fields", r.Status, r.Data)
	}
	if r.Status != status || *r.ErrorCode != want || r.Success != (status < 300) || (*r.ErrorMessage == "") != r.Success {
		t.Fatalf("got %d %q %s, want %d %s", r.Status, *r.ErrorCode, r.Data, status, code)
	}
	return r
}

func decode[T any](t *testing.T, r response) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(r.Data, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

type m = map[string]any

type tokens struct {
	Player struct {
		ID string `json:"id"`
	} `json:"player"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

type item struct {
	ID      string `json:"id"`
	Current bool   `json:"current"`
}

func browser(t *testing.T) *http.Client {
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	return &http.Client{Jar: jar}
}

func TestAPIURLs(t *testing.T) {
	e := setup(t)
	root := browser(t)
	adm := e.admin.URL + "/api/admin"
	expect(t, call(t, root, "GET", adm+"/api-urls", "", nil), 401, "UNAUTHENTICATED")
	expect(t, call(t, root, "POST", adm+"/auth/login", "", m{"username": "root", "password": "root-password"}), 200, "OK")
	got := decode[map[string]string](t, expect(t, call(t, root, "GET", adm+"/api-urls", "", nil), 200, "OK"))
	if got["public_url"] != "https://api.example.com" || got["internal_url"] != "http://account:8092" {
		t.Fatalf("api urls = %v", got)
	}
}

func TestPlayerSessionsAndContract(t *testing.T) {
	e := setup(t)
	c := http.DefaultClient
	root := browser(t)
	api := e.public.URL + "/api/v1"
	adm := e.admin.URL + "/api/admin"
	expect(t, call(t, root, "POST", adm+"/auth/login", "", m{"username": "root", "password": "root-password"}), 200, "OK")

	cred := m{"username": "Player.One", "password": "password-1"}
	first := decode[tokens](t, expect(t, call(t, c, "POST", api+"/auth/register", "", cred), 201, "OK"))
	expect(t, call(t, c, "POST", api+"/auth/register", "", cred), 409, "USERNAME_TAKEN")
	second := decode[tokens](t, expect(t, call(t, c, "POST", api+"/auth/login", "", cred), 200, "OK"))

	// Hồ sơ: tên và email để trống lúc đăng ký, sửa sau.
	expect(t, call(t, c, "PATCH", api+"/me", first.AccessToken, m{"display_name": "One", "email": "one@example.com"}), 200, "OK")
	expect(t, call(t, c, "PATCH", api+"/me", first.AccessToken, m{"email": "bad"}), 400, "VALIDATION_ERROR")

	// Phiên: thấy hai thiết bị, đổi mật khẩu đăng xuất thiết bị kia.
	list := decode[[]item](t, expect(t, call(t, c, "GET", api+"/auth/sessions", first.AccessToken, nil), 200, "OK"))
	if len(list) != 2 {
		t.Fatalf("sessions = %d", len(list))
	}
	// Thiếu session_id không được đăng xuất phiên nào.
	expect(t, call(t, c, "POST", api+"/auth/sessions/revoke", first.AccessToken, m{}), 400, "INVALID_REQUEST")
	expect(t, call(t, c, "POST", api+"/auth/sessions/revoke", first.AccessToken, m{"session_id": "nope"}), 404, "NOT_FOUND")
	extra := decode[tokens](t, expect(t, call(t, c, "POST", api+"/auth/login", "", cred), 200, "OK"))
	three := decode[[]item](t, expect(t, call(t, c, "GET", api+"/auth/sessions", extra.AccessToken, nil), 200, "OK"))
	known := map[string]bool{list[0].ID: true, list[1].ID: true}
	for _, session := range three {
		if !known[session.ID] {
			expect(t, call(t, c, "POST", api+"/auth/sessions/revoke", first.AccessToken, m{"session_id": session.ID}), 200, "OK")
		}
	}
	expect(t, call(t, c, "GET", api+"/me", extra.AccessToken, nil), 401, "INVALID_TOKEN")
	expect(t, call(t, c, "POST", api+"/auth/password", first.AccessToken, m{"current_password": "password-1", "new_password": "password-2"}), 200, "OK")
	expect(t, call(t, c, "GET", api+"/me", second.AccessToken, nil), 401, "INVALID_TOKEN")
	expect(t, call(t, c, "GET", api+"/me", first.AccessToken, nil), 200, "OK")

	// Refresh xoay vòng: token cũ không dùng lại được.
	renewed := decode[tokens](t, expect(t, call(t, c, "POST", api+"/auth/refresh", "", m{"refresh_token": first.RefreshToken}), 200, "OK"))
	expect(t, call(t, c, "POST", api+"/auth/refresh", "", m{"refresh_token": first.RefreshToken}), 401, "INVALID_TOKEN")
	access := renewed.AccessToken

	game := decode[item](t, expect(t, call(t, root, "POST", adm+"/games", "", m{"code": "chess", "name": "Chess"}), 201, "OK"))

	secret := createKey(t, root, adm, "matchmaking").SecretKey
	auth := e.internal.URL + "/internal/users/authenticate"
	verify := func(token, code string) response {
		return call(t, c, "POST", auth, secret, m{"access_token": token, "game_code": code})
	}
	expect(t, call(t, c, "POST", auth, "wrong", m{"access_token": access, "game_code": "chess"}), 401, "UNAUTHORIZED")
	expect(t, verify("nope", "chess"), 403, "INVALID_TOKEN")
	if r := expect(t, verify(access, "unknown"), 404, "NOT_FOUND"); string(r.Data) != "null" {
		t.Fatalf("data = %s", r.Data)
	}
	// Không yêu cầu read_user_data thì chỉ trả user_id và session_id.
	var sessionID string
	if err := e.db.Pool.QueryRow(context.Background(),
		`SELECT id FROM player_sessions WHERE access_hash=$1`, security.HashToken(access)).Scan(&sessionID); err != nil {
		t.Fatal(err)
	}
	onlyID := fmt.Sprintf(`{"user_id":"%s","session_id":"%s"}`, first.Player.ID, sessionID)
	old := expect(t, call(t, c, "POST", auth, secret, m{"access_token": access, "game_code": "chess"}), 200, "OK")
	if string(old.Data) != onlyID {
		t.Fatalf("data = %s", old.Data)
	}
	// Yêu cầu read_user_data: chưa có dữ liệu là {} và version 0.
	withData := func(data string, version int) {
		t.Helper()
		want := fmt.Sprintf(`{"user_id":"%s","session_id":"%s","user_data":%s,"user_data_version":%d}`, first.Player.ID, sessionID, data, version)
		r := expect(t, call(t, c, "POST", auth, secret, m{"access_token": access, "game_code": "chess", "read_user_data": true}), 200, "OK")
		if string(r.Data) != want {
			t.Fatalf("data = %s, want %s", r.Data, want)
		}
	}
	withData(`{}`, 0)
	// Chèn thẳng vào DB; API ghi được test ở TestUserData.
	if _, err := e.db.Pool.Exec(context.Background(),
		`INSERT INTO player_game_data (player_id, game_id, user_data) VALUES ($1,$2,'{"mmr":1500}')`,
		first.Player.ID, game.ID); err != nil {
		t.Fatal(err)
	}
	withData(`{"mmr":1500}`, 1)
	// game_code tùy chọn: không gửi, rỗng hoặc khoảng trắng đều được; read_user_data thì cần game.
	noGame := func() response { return call(t, c, "POST", auth, secret, m{"access_token": access}) }
	for _, r := range []response{noGame(), verify(access, ""), verify(access, "  ")} {
		if got := expect(t, r, 200, "OK"); string(got.Data) != onlyID {
			t.Fatalf("data = %s", got.Data)
		}
	}
	expect(t, call(t, c, "POST", auth, secret, m{"access_token": access, "read_user_data": true}), 400, "INVALID_REQUEST")
	// Admin chỉ được xem người chơi: không route nào cho sửa, kể cả root.
	target := adm + "/players/" + first.Player.ID
	for _, c := range []struct{ method, path string }{
		{"PATCH", ""}, {"PUT", "/data/" + game.ID}, {"POST", "/password"},
	} {
		expect(t, call(t, root, c.method, target+c.path, "", m{}), 404, "NOT_FOUND")
	}
	expect(t, call(t, root, "GET", target+"/data", "", nil), 200, "OK")
	expect(t, call(t, root, "GET", target+"/sessions", "", nil), 200, "OK")
	if got := expect(t, verify(access, "chess"), 200, "OK"); string(got.Data) != onlyID {
		t.Fatalf("data = %s", got.Data)
	}
	// /internal không nằm trên cổng public.
	expect(t, call(t, c, "POST", e.public.URL+"/internal/users/authenticate", secret, m{}), 404, "NOT_FOUND")

	// Ban theo game: chỉ game đó bị chặn.
	bans := adm + "/players/" + first.Player.ID + "/bans"
	gameBan := decode[item](t, expect(t, call(t, root, "POST", bans, "", m{"game_id": game.ID, "reason": "cheating", "duration_hours": 24}), 201, "OK"))
	banned := expect(t, verify(access, "chess"), 403, "USER_BANNED")
	if string(banned.Data) != "null" || !bytes.Contains([]byte(*banned.ErrorMessage), []byte("cheating")) {
		t.Fatalf("banned = %s %s", *banned.ErrorMessage, banned.Data)
	}
	expect(t, call(t, c, "GET", api+"/me", access, nil), 200, "OK")
	// Không gửi game_code thì ban theo game không được xét.
	expect(t, noGame(), 200, "OK")
	expect(t, call(t, root, "POST", adm+"/bans/"+gameBan.ID+"/lift", "", nil), 200, "OK")
	expect(t, verify(access, "chess"), 200, "OK")

	// Ban toàn cục vĩnh viễn: đăng nhập đúng mật khẩu nhận lý do; sai mật khẩu thì không.
	expect(t, call(t, root, "POST", bans, "", m{"reason": "fraud"}), 201, "OK")
	login := expect(t, call(t, c, "POST", api+"/auth/login", "", m{"username": "player.one", "password": "password-2"}), 403, "USER_BANNED")
	if !bytes.Contains(login.Data, []byte(`"reason":"fraud"`)) {
		t.Fatalf("data = %s", login.Data)
	}
	expect(t, call(t, c, "GET", api+"/me", access, nil), 403, "USER_BANNED")
	expect(t, verify(access, "chess"), 403, "USER_BANNED")
	expect(t, noGame(), 403, "USER_BANNED")
	expect(t, call(t, c, "POST", api+"/auth/logout", access, nil), 200, "OK")

	// Khóa tạm sau nhiều lần sai.
	wrong := m{"username": "player.one", "password": "wrong-password"}
	for range 3 {
		expect(t, call(t, c, "POST", api+"/auth/login", "", wrong), 401, "INVALID_CREDENTIALS")
	}
	expect(t, call(t, c, "POST", api+"/auth/login", "", wrong), 429, "RATE_LIMITED")

	expect(t, call(t, root, "GET", adm+"/players?q=one", "", nil), 200, "OK")
	expect(t, call(t, root, "GET", adm+"/audit-logs", "", nil), 200, "OK")

	// Bộ lọc: số dòng khớp từng điều kiện.
	total := func(path string) int {
		t.Helper()
		return decode[struct {
			Total int `json:"total"`
		}](t, expect(t, call(t, root, "GET", adm+path, "", nil), 200, "OK")).Total
	}
	all := total("/players")
	past, future := "2000-01-01T00:00:00Z", "2999-01-01T00:00:00Z"
	for path, want := range map[string]int{
		"/players?status=banned":                              1,
		"/players?status=active":                              all - 1,
		"/players?status=banned&q=nobody":                     0,
		"/players?from=" + past:                               all,
		"/players?from=" + future:                             0,
		"/players?to=" + past:                                 0,
		"/players?id=" + first.Player.ID:                      1,
		"/players?id=" + strings.ToUpper(first.Player.ID[:8]): 1,
		"/players?id=zzz":                                     0,
		"/players?name=PLAYER.o":                              1,
		"/players?name=One":                                   1,
		"/players?name=nobody":                                0,
		"/players?email=ONE@example":                          1,
		"/players?email=%25":                                  0,
		"/players?name=one&email=nobody":                      0,
		"/audit-logs?action=player.unban":                     1,
		"/audit-logs?actor=nobody":                            0,
		"/audit-logs?actor=%25":                               0,
		"/audit-logs?action=player.ban&to=" + past:            0,
		"/bans":                                   2,
		"/bans?status=active":                     1,
		"/bans?status=lifted":                     1,
		"/bans?status=expired":                    0,
		"/bans?game_id=" + game.ID:                1,
		"/bans?player_id=" + first.Player.ID:      2,
		"/bans?player_id=" + game.ID:              0,
		"/bans?from=" + past:                      2,
		"/bans?to=" + past:                        0,
		"/game-data":                              1,
		"/game-data?game_id=" + game.ID:           1,
		"/game-data?player_id=" + first.Player.ID: 1,
		"/game-data?player_id=" + game.ID:         0,
		"/game-data?from=" + future:               0,
	} {
		if got := total(path); got != want {
			t.Errorf("%s: total = %d, want %d", path, got, want)
		}
	}
	actions := decode[[]string](t, expect(t, call(t, root, "GET", adm+"/audit-logs/actions", "", nil), 200, "OK"))
	if !slices.Contains(actions, "player.ban") {
		t.Errorf("actions = %v", actions)
	}
	for path, want := range map[string]int{
		"/games":                     1,
		"/games?q=CHE&status=active": 1,
		"/games?q=nothing":           0,
		"/games?status=disabled":     0,
		"/games?page=2":              1,
		"/games?name=hes":            1,
		"/games?name=nothing":        0,
		"/games?code=CHE":            1,
		"/games?code=%25":            0,
		"/games?name=chess&code=x":   0,
	} {
		if got := total(path); got != want {
			t.Errorf("%s: total = %d, want %d", path, got, want)
		}
	}
	type row struct {
		PlayerID string `json:"player_id"`
		Username string `json:"username"`
	}
	for _, path := range []string{"/bans", "/game-data"} {
		rows := decode[struct {
			Items []row `json:"items"`
		}](t, expect(t, call(t, root, "GET", adm+path, "", nil), 200, "OK")).Items
		if len(rows) == 0 || rows[0] != (row{first.Player.ID, "player.one"}) {
			t.Errorf("%s: items = %v", path, rows)
		}
	}
	for _, path := range []string{"/bans?status=x", "/bans?game_id=x", "/bans?from=x", "/bans?player_id=x", "/game-data?player_id=x", "/game-data?game_id=x", "/game-data?to=x"} {
		expect(t, call(t, root, "GET", adm+path, "", nil), 400, "VALIDATION_ERROR")
	}
	expect(t, call(t, root, "GET", adm+"/games?status=x", "", nil), 400, "VALIDATION_ERROR")
	expect(t, call(t, root, "GET", adm+"/players?status=x", "", nil), 400, "VALIDATION_ERROR")
	expect(t, call(t, root, "GET", adm+"/audit-logs?from=yesterday", "", nil), 400, "VALIDATION_ERROR")
}

func TestAdminApproval(t *testing.T) {
	e := setup(t)
	adm := e.admin.URL + "/api/admin"
	root, staff := browser(t), browser(t)
	expect(t, call(t, root, "POST", adm+"/auth/login", "", m{"username": "root", "password": "root-password"}), 200, "OK")

	form := m{"username": "staff", "password": "staff-password"}
	expect(t, call(t, staff, "POST", adm+"/auth/register", "", form), 400, "VALIDATION_ERROR")
	form["display_name"], form["email"] = "Staff", "staff@example.com"
	user := decode[item](t, expect(t, call(t, staff, "POST", adm+"/auth/register", "", form), 201, "OK"))

	expect(t, call(t, staff, "GET", adm+"/auth/me", "", nil), 200, "OK")
	expect(t, call(t, staff, "GET", adm+"/players", "", nil), 403, "PENDING_APPROVAL")
	expect(t, call(t, root, "POST", adm+"/admins/"+user.ID+"/approve", "", nil), 200, "OK")
	expect(t, call(t, staff, "GET", adm+"/players", "", nil), 200, "OK")
	expect(t, call(t, staff, "POST", adm+"/games", "", m{"code": "x", "name": "X"}), 403, "FORBIDDEN")
	expect(t, call(t, staff, "GET", adm+"/admins", "", nil), 403, "FORBIDDEN")
	// Bộ lọc admin: lúc này có root và staff (chưa được ghi).
	count := func(query string) int {
		t.Helper()
		return decode[struct {
			Total int `json:"total"`
		}](t, expect(t, call(t, root, "GET", adm+"/admins?"+query, "", nil), 200, "OK")).Total
	}
	for query, want := range map[string]int{
		"user=STA":                     1,
		"user=Root":                    1,
		"email=staff@":                 1,
		"email=%25":                    0,
		"role=root":                    1,
		"role=readonly":                1,
		"role=editor":                  0,
		"role=readonly&status=active":  1,
		"role=readonly&status=pending": 0,
	} {
		if got := count(query); got != want {
			t.Errorf("admins?%s: total = %d, want %d", query, got, want)
		}
	}
	expect(t, call(t, root, "GET", adm+"/admins?role=x", "", nil), 400, "VALIDATION_ERROR")
	expect(t, call(t, root, "PATCH", adm+"/admins/"+user.ID+"/permissions", "", m{"can_write": true}), 200, "OK")
	expect(t, call(t, staff, "POST", adm+"/games", "", m{"code": "x", "name": "X"}), 201, "OK")

	// Đăng xuất máy khác và đổi mật khẩu.
	other := browser(t)
	cred := m{"username": "staff", "password": "staff-password"}
	expect(t, call(t, other, "POST", adm+"/auth/login", "", cred), 200, "OK")
	expect(t, call(t, staff, "DELETE", adm+"/auth/sessions", "", nil), 200, "OK")
	expect(t, call(t, other, "GET", adm+"/auth/me", "", nil), 401, "UNAUTHENTICATED")
	expect(t, call(t, other, "POST", adm+"/auth/login", "", cred), 200, "OK")
	expect(t, call(t, staff, "POST", adm+"/auth/password", "", m{"current_password": "staff-password", "new_password": "staff-password-2"}), 200, "OK")
	expect(t, call(t, other, "GET", adm+"/auth/me", "", nil), 401, "UNAUTHENTICATED")
	expect(t, call(t, staff, "GET", adm+"/auth/sessions", "", nil), 200, "OK")

	expect(t, call(t, root, "POST", adm+"/admins/"+user.ID+"/disable", "", nil), 200, "OK")
	expect(t, call(t, staff, "GET", adm+"/auth/me", "", nil), 401, "UNAUTHENTICATED")
	expect(t, call(t, root, "POST", adm+"/admins/"+user.ID+"/reject", "", nil), 409, "INVALID_STATUS_TRANSITION")

	// Từ chối đăng ký là xóa tài khoản.
	form["username"], form["email"] = "reject_me", "reject@example.com"
	pending := decode[item](t, expect(t, call(t, browser(t), "POST", adm+"/auth/register", "", form), 201, "OK"))
	expect(t, call(t, root, "POST", adm+"/admins/"+pending.ID+"/reject", "", nil), 200, "OK")
	expect(t, call(t, root, "POST", adm+"/admins/"+pending.ID+"/approve", "", nil), 404, "NOT_FOUND")

	// Thiếu header CSRF bị từ chối.
	req, _ := http.NewRequest("POST", adm+"/auth/logout", nil)
	res, err := root.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	res.Body.Close()
	if res.StatusCode != 403 {
		t.Fatalf("csrf status = %d", res.StatusCode)
	}
}

type serviceKey struct {
	ID        string `json:"id"`
	SecretKey string `json:"secret_key"`
}

func createKey(t *testing.T, client *http.Client, adm, name string) serviceKey {
	t.Helper()
	return decode[serviceKey](t, expect(t, call(t, client, "POST", adm+"/service-keys", "",
		m{"name": name, "description": "for " + name}), 201, "OK"))
}

func TestServiceKeys(t *testing.T) {
	e := setup(t)
	c := http.DefaultClient
	adm := e.admin.URL + "/api/admin"
	root, staff := browser(t), browser(t)
	expect(t, call(t, root, "POST", adm+"/auth/login", "", m{"username": "root", "password": "root-password"}), 200, "OK")
	user := decode[item](t, expect(t, call(t, staff, "POST", adm+"/auth/register", "", m{
		"username": "staff", "password": "staff-password", "display_name": "Staff", "email": "staff@example.com",
	}), 201, "OK"))
	expect(t, call(t, root, "POST", adm+"/admins/"+user.ID+"/approve", "", nil), 200, "OK")
	permissions := adm + "/admins/" + user.ID + "/permissions"
	expect(t, call(t, root, "PATCH", permissions, "", m{"can_write": true}), 200, "OK")

	// Body rỗng nên request tới được guard key sẽ dừng ở xác thực token người chơi.
	authorized := func(secret string, status int, code string) {
		t.Helper()
		expect(t, call(t, c, "POST", e.internal.URL+"/internal/users/authenticate", secret,
			m{"access_token": "nope", "game_code": "chess"}), status, code)
	}
	authorized("anything", 401, "UNAUTHORIZED")

	key := createKey(t, root, adm, "matchmaking")
	one := adm + "/service-keys/" + key.ID
	authorized(key.SecretKey, 403, "INVALID_TOKEN")
	authorized(key.SecretKey+"x", 401, "UNAUTHORIZED")
	authorized("", 401, "UNAUTHORIZED")

	// Quyền ghi không đủ; admin cũng không tự cấp được quyền.
	denied := func() {
		t.Helper()
		expect(t, call(t, staff, "GET", adm+"/service-keys", "", nil), 403, "FORBIDDEN")
		expect(t, call(t, staff, "POST", adm+"/service-keys", "", m{"name": "x"}), 403, "FORBIDDEN")
		expect(t, call(t, staff, "PATCH", one, "", m{"active": false}), 403, "FORBIDDEN")
		expect(t, call(t, staff, "DELETE", one, "", nil), 403, "FORBIDDEN")
	}
	denied()
	expect(t, call(t, staff, "PATCH", permissions, "", m{"can_manage_keys": true}), 403, "FORBIDDEN")
	expect(t, call(t, root, "PATCH", permissions, "", m{}), 400, "VALIDATION_ERROR")

	// Cấp quyền quản lý key không đổi quyền ghi.
	granted := decode[struct {
		CanWrite      bool `json:"can_write"`
		CanManageKeys bool `json:"can_manage_keys"`
	}](t, expect(t, call(t, root, "PATCH", permissions, "", m{"can_manage_keys": true}), 200, "OK"))
	if !granted.CanWrite || !granted.CanManageKeys {
		t.Fatalf("permissions = %+v", granted)
	}
	expect(t, call(t, staff, "PATCH", one, "", m{"active": false}), 200, "OK")
	authorized(key.SecretKey, 401, "UNAUTHORIZED")
	expect(t, call(t, staff, "PATCH", one, "", m{"active": true, "name": "renamed"}), 200, "OK")
	authorized(key.SecretKey, 403, "INVALID_TOKEN")
	expect(t, call(t, staff, "PATCH", one, "", m{"name": " "}), 400, "VALIDATION_ERROR")
	expect(t, call(t, staff, "POST", adm+"/service-keys", "", m{"name": ""}), 400, "VALIDATION_ERROR")

	// Lọc và phân trang.
	createKey(t, staff, adm, "relay")
	createKey(t, staff, adm, "lobby")
	type page struct {
		Items []serviceKey `json:"items"`
		Total int          `json:"total"`
	}
	list := func(query string) page {
		t.Helper()
		r := expect(t, call(t, staff, "GET", adm+"/service-keys?"+query, "", nil), 200, "OK")
		if body := string(r.Data); strings.Contains(body, "secret") || strings.Contains(body, "hash") {
			t.Fatalf("list leaks key material: %s", body)
		}
		return decode[page](t, r)
	}
	expect(t, call(t, staff, "PATCH", one, "", m{"active": false}), 200, "OK")
	yesterday := time.Now().Add(-24 * time.Hour).UTC().Format(time.RFC3339)
	tomorrow := time.Now().Add(24 * time.Hour).UTC().Format(time.RFC3339)
	for query, want := range map[string]int{
		"":                           3,
		"name=REL":                   1,
		"name=%25":                   0,
		"description=for+lobby":      1,
		"status=active":              2,
		"status=disabled":            1,
		"from=" + yesterday:          3,
		"from=" + tomorrow:           0,
		"to=" + yesterday:            0,
		"name=relay&status=disabled": 0,
	} {
		if got := list(query).Total; got != want {
			t.Errorf("service-keys?%s: total = %d, want %d", query, got, want)
		}
	}
	first, second := list("page_size=2&page=1"), list("page_size=2&page=2")
	ids := []string{}
	for _, k := range append(first.Items, second.Items...) {
		ids = append(ids, k.ID)
	}
	slices.Sort(ids)
	if len(ids) != 3 || len(slices.Compact(ids)) != 3 {
		t.Fatalf("pages = %v", ids)
	}
	expect(t, call(t, staff, "GET", adm+"/service-keys?status=x", "", nil), 400, "VALIDATION_ERROR")
	expect(t, call(t, staff, "GET", adm+"/service-keys?from=x", "", nil), 400, "VALIDATION_ERROR")

	expect(t, call(t, staff, "PATCH", one, "", m{"active": true}), 200, "OK")
	expect(t, call(t, staff, "DELETE", one, "", nil), 200, "OK")
	authorized(key.SecretKey, 401, "UNAUTHORIZED")
	expect(t, call(t, staff, "DELETE", one, "", nil), 404, "NOT_FOUND")

	// Thu quyền có hiệu lực ngay.
	expect(t, call(t, root, "PATCH", permissions, "", m{"can_manage_keys": false}), 200, "OK")
	denied()
}

func TestUserData(t *testing.T) {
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

	type gameRow struct {
		ID    string `json:"id"`
		Limit int    `json:"max_user_data_kb"`
	}
	chess := decode[gameRow](t, expect(t, call(t, root, "POST", adm+"/games", "", m{"code": "chess", "name": "Chess"}), 201, "OK"))
	if chess.Limit != 512 {
		t.Fatalf("default limit = %d", chess.Limit)
	}
	for _, kb := range []int{0, 1025} {
		expect(t, call(t, root, "POST", adm+"/games", "", m{"code": "bad", "name": "Bad", "max_user_data_kb": kb}), 400, "VALIDATION_ERROR")
		expect(t, call(t, root, "PATCH", adm+"/games/"+chess.ID, "", m{"max_user_data_kb": kb}), 400, "VALIDATION_ERROR")
	}
	expect(t, call(t, root, "PATCH", adm+"/games/"+chess.ID, "", m{"max_user_data_kb": 1}), 200, "OK")
	// Code lưu bằng chữ thường và tra cứu không phân biệt hoa thường.
	upper := decode[struct {
		Code string `json:"code"`
	}](t, expect(t, call(t, root, "POST", adm+"/games", "", m{"code": "  GoMoku ", "name": "Gomoku"}), 201, "OK"))
	if upper.Code != "gomoku" {
		t.Fatalf("code = %q", upper.Code)
	}
	expect(t, call(t, root, "POST", adm+"/games", "", m{"code": "CHESS", "name": "Chess 2"}), 409, "GAME_CODE_TAKEN")
	expect(t, call(t, c, "POST", api+"/me/data/read", one.AccessToken, m{"game_code": "ChEsS"}), 200, "OK")

	save := api + "/me/data"
	target := save + "/read"
	chessData := m{"game_code": "chess"}
	snapshot := func(data string, version int) string {
		return fmt.Sprintf(`{"user_data":%s,"version":%d}`, data, version)
	}
	read := func(token, want string) {
		t.Helper()
		r := expect(t, call(t, c, "POST", target, token, chessData), 200, "OK")
		if got := decode[struct {
			UserData json.RawMessage `json:"user_data"`
		}](t, r); string(got.UserData) != want {
			t.Fatalf("data = %s", r.Data)
		}
	}
	// put ghi với version đang lưu.
	put := func(token string, data any) response {
		t.Helper()
		current := decode[struct {
			Version int `json:"version"`
		}](t, expect(t, call(t, c, "POST", target, token, chessData), 200, "OK"))
		return call(t, c, "PUT", save, token, m{"game_code": "chess", "user_data": data, "version": current.Version})
	}
	read(one.AccessToken, `{}`)
	expect(t, put(one.AccessToken, m{"level": 1}), 200, "OK")
	expect(t, put(one.AccessToken, m{"mmr": 1500}), 200, "OK")
	read(one.AccessToken, `{"mmr":1500}`)
	read(two.AccessToken, `{}`)

	for _, bad := range []any{nil, 1, "text", []int{1}, m{"a": "\x00"}} {
		expect(t, put(one.AccessToken, bad), 400, "VALIDATION_ERROR")
	}
	expect(t, call(t, c, "PUT", save, one.AccessToken, m{"game_code": "chess"}), 400, "VALIDATION_ERROR")
	expect(t, call(t, c, "PUT", save, one.AccessToken, m{}), 400, "INVALID_REQUEST")
	expect(t, call(t, c, "PUT", save, one.AccessToken, "text"), 400, "INVALID_REQUEST")

	// {"a":"..."} dài đúng n byte.
	sized := func(n int) m { return m{"a": strings.Repeat("x", n-len(`{"a":""}`))} }
	expect(t, put(one.AccessToken, sized(1025)), 400, "VALIDATION_ERROR")
	read(one.AccessToken, `{"mmr":1500}`)
	expect(t, put(one.AccessToken, sized(1024)), 200, "OK")
	// Game cho phép lớn hơn thì body cũng được vượt 64 KB.
	expect(t, call(t, root, "PATCH", adm+"/games/"+chess.ID, "", m{"max_user_data_kb": 1024}), 200, "OK")
	expect(t, put(one.AccessToken, sized(1024*1024)), 200, "OK")
	expect(t, put(one.AccessToken, m{"mmr": 1500}), 200, "OK")

	expect(t, call(t, c, "POST", target, "", chessData), 401, "INVALID_TOKEN")
	expect(t, call(t, c, "POST", target, one.AccessToken, m{"game_code": "unknown"}), 404, "NOT_FOUND")

	secret := createKey(t, root, adm, "matchmaking").SecretKey
	verify := func() response {
		return call(t, c, "POST", e.internal.URL+"/internal/users/authenticate", secret,
			m{"access_token": one.AccessToken, "game_code": "chess"})
	}
	expect(t, verify(), 200, "OK")
	expect(t, call(t, c, "POST", e.internal.URL+"/internal/users/authenticate", secret,
		m{"access_token": one.AccessToken, "game_code": "ChEsS"}), 200, "OK")

	expect(t, call(t, root, "PATCH", adm+"/games/"+chess.ID, "", m{"active": false}), 200, "OK")
	expect(t, call(t, c, "POST", target, one.AccessToken, chessData), 403, "GAME_DISABLED")
	expect(t, call(t, c, "PUT", save, one.AccessToken, m{"game_code": "chess", "user_data": m{"mmr": 9999}, "version": 0}), 403, "GAME_DISABLED")
	if r := expect(t, verify(), 403, "GAME_DISABLED"); string(r.Data) != "null" {
		t.Fatalf("data = %s", r.Data)
	}
	expect(t, call(t, root, "PATCH", adm+"/games/"+chess.ID, "", m{"active": true}), 200, "OK")
	read(one.AccessToken, `{"mmr":1500}`)

	// Thiếu version hoặc version âm.
	for _, body := range []any{m{"user_data": m{}}, m{"user_data": m{}, "version": -1}} {
		body.(m)["game_code"] = "chess"
		expect(t, call(t, c, "PUT", save, one.AccessToken, body), 400, "VALIDATION_ERROR")
	}

	// Dịch vụ đọc và ghi; client và dịch vụ không đè được nhau bằng version cũ.
	internal := e.internal.URL + "/internal/users/data"
	lookup := internal + "/read"
	of := func(user string) m { return m{"user_id": user, "game_code": "chess"} }
	// write ghi user_data của user; user rỗng là người chơi tự ghi.
	write := func(client *http.Client, user, bearer, data string, version int) response {
		t.Helper()
		target, body := save, m{"game_code": "chess", "user_data": json.RawMessage(data), "version": version}
		if user != "" {
			target, body["user_id"] = internal, user
		}
		return call(t, client, "PUT", target, bearer, body)
	}
	same := func(r response, status int, code, want string) {
		t.Helper()
		if got := string(expect(t, r, status, code).Data); got != want {
			t.Fatalf("data = %s, want %s", got, want)
		}
	}
	same(call(t, c, "POST", lookup, secret, of(two.Player.ID)), 200, "OK", snapshot(`{}`, 0))
	// Chưa có dữ liệu mà gửi version khác 0.
	same(write(c, two.Player.ID, secret, `{"mmr":1}`, 1), 409, "DATA_CONFLICT", snapshot(`{}`, 0))
	same(write(c, two.Player.ID, secret, `{"mmr":1}`, 0), 200, "OK", snapshot(`{"mmr":1}`, 1))
	same(write(c, "", two.AccessToken, `{"mmr":2}`, 1), 200, "OK", snapshot(`{"mmr":2}`, 2))
	for _, stale := range []int{0, 1, 3} {
		same(write(c, two.Player.ID, secret, `{"mmr":9}`, stale), 409, "DATA_CONFLICT", snapshot(`{"mmr":2}`, 2))
	}
	same(write(c, two.Player.ID, secret, `{"mmr":3}`, 2), 200, "OK", snapshot(`{"mmr":3}`, 3))
	same(write(c, "", two.AccessToken, `{"mmr":9}`, 2), 409, "DATA_CONFLICT", snapshot(`{"mmr":3}`, 3))

	// Ghi đồng thời cùng version chỉ một lần thành công.
	statuses := make(chan int, 8)
	for range cap(statuses) {
		go func() {
			req, _ := http.NewRequest("PUT", internal, strings.NewReader(`{"user_id":"`+two.Player.ID+`","game_code":"chess","user_data":{},"version":3}`))
			req.Header.Set("Authorization", "Bearer "+secret)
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
	if counts[200] != 1 || counts[409] != cap(statuses)-1 {
		t.Fatalf("statuses = %v", counts)
	}

	for _, method := range []string{"POST", "PUT"} {
		request := func(bearer, user, code string) response {
			t.Helper()
			if method == "POST" {
				return call(t, c, method, lookup, bearer, m{"user_id": user, "game_code": code})
			}
			return call(t, c, method, internal, bearer, m{"user_id": user, "game_code": code, "user_data": m{}, "version": 0})
		}
		expect(t, request("wrong", two.Player.ID, "chess"), 401, "UNAUTHORIZED")
		expect(t, request(two.AccessToken, two.Player.ID, "chess"), 401, "UNAUTHORIZED")
		expect(t, request(secret, "nobody", "chess"), 404, "NOT_FOUND")
		expect(t, request(secret, chess.ID, "chess"), 404, "NOT_FOUND")
		expect(t, request(secret, two.Player.ID, "unknown"), 404, "NOT_FOUND")
		expect(t, request(secret, "", "chess"), 400, "INVALID_REQUEST")
		expect(t, request(secret, two.Player.ID, ""), 400, "INVALID_REQUEST")
	}
	// /internal không nằm trên cổng public.
	expect(t, call(t, c, "POST", e.public.URL+"/internal/users/data/read", secret, of(two.Player.ID)), 404, "NOT_FOUND")
	expect(t, call(t, c, "PUT", internal, secret, "text"), 400, "INVALID_REQUEST")
	expect(t, write(c, two.Player.ID, secret, `[1]`, 4), 400, "VALIDATION_ERROR")
	expect(t, write(c, two.Player.ID, secret, `{"a":"\u0000"}`, 4), 400, "VALIDATION_ERROR")
	expect(t, call(t, root, "PATCH", adm+"/games/"+chess.ID, "", m{"active": false}), 200, "OK")
	expect(t, call(t, c, "POST", lookup, secret, of(two.Player.ID)), 403, "GAME_DISABLED")
	expect(t, call(t, root, "PATCH", adm+"/games/"+chess.ID, "", m{"active": true}), 200, "OK")

	expect(t, call(t, root, "POST", adm+"/players/"+one.Player.ID+"/bans", "", m{"game_id": chess.ID, "reason": "cheating"}), 201, "OK")
	expect(t, call(t, c, "POST", target, one.AccessToken, chessData), 403, "USER_BANNED")
	expect(t, call(t, c, "PUT", save, one.AccessToken, m{"game_code": "chess", "user_data": m{"mmr": 9999}, "version": 0}), 403, "USER_BANNED")

	// Bị ban thì dịch vụ vẫn ghi được; tài khoản lưu trữ thì không.
	current := decode[struct {
		Version int `json:"version"`
	}](t, expect(t, call(t, c, "POST", lookup, secret, of(one.Player.ID)), 200, "OK"))
	expect(t, write(c, one.Player.ID, secret, `{"mmr":1400}`, current.Version), 200, "OK")
	expect(t, call(t, c, "POST", api+"/me/delete", two.AccessToken, m{"current_password": "password-1"}), 200, "OK")
	expect(t, call(t, c, "POST", lookup, secret, of(two.Player.ID)), 403, "ACCOUNT_ARCHIVED")
	expect(t, write(c, two.Player.ID, secret, `{}`, 4), 403, "ACCOUNT_ARCHIVED")
}

func TestAdminRevokesPlayerSessions(t *testing.T) {
	e := setup(t)
	c := http.DefaultClient
	root, staff := browser(t), browser(t)
	api := e.public.URL + "/api/v1"
	adm := e.admin.URL + "/api/admin"
	expect(t, call(t, root, "POST", adm+"/auth/login", "", m{"username": "root", "password": "root-password"}), 200, "OK")
	user := decode[item](t, expect(t, call(t, staff, "POST", adm+"/auth/register", "", m{
		"username": "staff", "password": "staff-password", "display_name": "Staff", "email": "staff@example.com",
	}), 201, "OK"))
	expect(t, call(t, root, "POST", adm+"/admins/"+user.ID+"/approve", "", nil), 200, "OK")

	cred := m{"username": "player_one", "password": "password-1"}
	first := decode[tokens](t, expect(t, call(t, c, "POST", api+"/auth/register", "", cred), 201, "OK"))
	second := decode[tokens](t, expect(t, call(t, c, "POST", api+"/auth/login", "", cred), 200, "OK"))
	other := decode[tokens](t, expect(t, call(t, c, "POST", api+"/auth/register", "",
		m{"username": "player_two", "password": "password-1"}), 201, "OK"))

	sessions := adm + "/players/" + first.Player.ID + "/sessions"
	current := decode[[]item](t, expect(t, call(t, c, "GET", api+"/auth/sessions", second.AccessToken, nil), 200, "OK"))
	var secondID string
	for _, s := range current {
		if s.Current {
			secondID = s.ID
		}
	}
	// Chỉ quyền đọc thì không đăng xuất được.
	expect(t, call(t, staff, "DELETE", sessions+"/"+secondID, "", nil), 403, "FORBIDDEN")
	expect(t, call(t, staff, "DELETE", sessions, "", nil), 403, "FORBIDDEN")
	// Phiên không thuộc người chơi này.
	expect(t, call(t, root, "DELETE", adm+"/players/"+other.Player.ID+"/sessions/"+secondID, "", nil), 404, "NOT_FOUND")

	expect(t, call(t, root, "DELETE", sessions+"/"+secondID, "", nil), 200, "OK")
	expect(t, call(t, c, "GET", api+"/me", second.AccessToken, nil), 401, "INVALID_TOKEN")
	expect(t, call(t, c, "GET", api+"/me", first.AccessToken, nil), 200, "OK")
	expect(t, call(t, root, "DELETE", sessions, "", nil), 200, "OK")
	expect(t, call(t, c, "GET", api+"/me", first.AccessToken, nil), 401, "INVALID_TOKEN")
	expect(t, call(t, c, "POST", api+"/auth/refresh", "", m{"refresh_token": first.RefreshToken}), 401, "INVALID_TOKEN")
	expect(t, call(t, c, "GET", api+"/me", other.AccessToken, nil), 200, "OK")

	actions := decode[[]string](t, expect(t, call(t, root, "GET", adm+"/audit-logs/actions", "", nil), 200, "OK"))
	for _, want := range []string{"player.session.revoke", "player.session.revoke_all"} {
		if !slices.Contains(actions, want) {
			t.Errorf("actions = %v, missing %s", actions, want)
		}
	}
}
