package test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/KemService/account_service/internal/platform/security"
)

// waitBlocked chờ đến khi có một câu lệnh chứa fragment đang đợi khóa.
func waitBlocked(t *testing.T, e env, fragment string) {
	t.Helper()
	for range 500 {
		var blocked bool
		err := e.db.Pool.QueryRow(context.Background(),
			`SELECT EXISTS(SELECT 1 FROM pg_stat_activity
			 WHERE wait_event_type='Lock' AND query LIKE '%FROM players%' || $1)`, fragment).Scan(&blocked)
		if err != nil {
			t.Fatal(err)
		}
		if blocked {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("no query is waiting for a lock: %s", fragment)
}

// Mật khẩu đổi sau khi request đã kiểm mật khẩu cũ nhưng trước khi nó ghi.
func TestPasswordChangedWhileInFlight(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	auth := e.public.URL + "/api/v1/auth"
	cred := m{"password": "old-password-1"}

	for _, tc := range []struct {
		name, username, lock string
		status               int
		code                 string
		send                 func(access string) response
	}{
		{"login", "racer_login", "FOR SHARE", 401, "INVALID_CREDENTIALS", func(string) response {
			return call(t, http.DefaultClient, "POST", auth+"/login", "", cred)
		}},
		{"change password", "racer_change", "FOR NO KEY UPDATE", 400, "VALIDATION_ERROR", func(access string) response {
			return call(t, http.DefaultClient, "POST", auth+"/password", access,
				m{"current_password": "old-password-1", "new_password": "attacker-password"})
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cred["username"] = tc.username
			player := decode[tokens](t, expect(t, call(t, http.DefaultClient, "POST", auth+"/register", "", cred), 201, "OK"))
			hash, err := security.HashPassword("new-password-1")
			if err != nil {
				t.Fatal(err)
			}

			// Đóng vai một lần đặt lại mật khẩu chưa commit.
			tx, err := e.db.Pool.Begin(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer tx.Rollback(ctx)
			for _, step := range []struct {
				sql  string
				args []any
			}{
				{`SELECT 1 FROM players WHERE id=$1 FOR NO KEY UPDATE`, []any{player.Player.ID}},
				{`UPDATE player_credentials SET secret_hash=$2 WHERE player_id=$1 AND provider='password'`, []any{player.Player.ID, hash}},
				{`DELETE FROM player_sessions WHERE player_id=$1 AND access_hash<>$2`,
					[]any{player.Player.ID, security.HashToken(player.AccessToken)}},
			} {
				if _, err := tx.Exec(ctx, step.sql, step.args...); err != nil {
					t.Fatal(err)
				}
			}

			done := make(chan response, 1)
			go func() { done <- tc.send(player.AccessToken) }()
			waitBlocked(t, e, tc.lock)
			if err := tx.Commit(ctx); err != nil {
				t.Fatal(err)
			}
			expect(t, <-done, tc.status, tc.code)

			var sessions int
			var stored string
			if err := e.db.Pool.QueryRow(ctx, `SELECT
				(SELECT count(*) FROM player_sessions WHERE player_id=$1),
				(SELECT secret_hash FROM player_credentials WHERE player_id=$1 AND provider='password')`,
				player.Player.ID).Scan(&sessions, &stored); err != nil {
				t.Fatal(err)
			}
			if sessions != 1 || stored != hash {
				t.Fatalf("sessions = %d, password replaced = %v", sessions, stored != hash)
			}
		})
	}
}

func TestParallelWrongPasswordsAreLimited(t *testing.T) {
	e := setup(t) // LoginMaxFailures = 3
	for name, target := range map[string]string{
		"player": e.public.URL + "/api/v1/auth/login",
		"admin":  e.admin.URL + "/api/admin/auth/login",
	} {
		const requests = 20
		start, done := make(chan struct{}), make(chan int, requests)
		for range requests {
			go func() {
				<-start
				done <- call(t, http.DefaultClient, "POST", target, "",
					m{"username": "nobody", "password": "wrong-password"}).Status
			}()
		}
		close(start)
		counts := map[int]int{}
		for range requests {
			counts[<-done]++
		}
		if counts[401] != 3 || counts[429] != requests-3 {
			t.Errorf("%s: statuses = %v, want 3 x 401 and %d x 429", name, counts, requests-3)
		}
	}
}

// Xóa phiên lỗi thì trạng thái khóa cũng phải rollback.
func TestAdminDisableIsAtomic(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	adm := e.admin.URL + "/api/admin"
	root, staff := browser(t), browser(t)
	expect(t, call(t, root, "POST", adm+"/auth/login", "", m{"username": "root", "password": "root-password"}), 200, "OK")
	user := decode[item](t, expect(t, call(t, staff, "POST", adm+"/auth/register", "",
		m{"username": "staff", "password": "staff-password", "display_name": "Staff", "email": "staff@example.com"}), 201, "OK"))
	expect(t, call(t, root, "POST", adm+"/admins/"+user.ID+"/approve", "", nil), 200, "OK")

	if _, err := e.db.Pool.Exec(ctx, `
		CREATE FUNCTION refuse_delete() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'refused'; END $$;
		CREATE TRIGGER refuse_delete BEFORE DELETE ON admin_sessions FOR EACH ROW EXECUTE FUNCTION refuse_delete()`); err != nil {
		t.Fatal(err)
	}
	expect(t, call(t, root, "POST", adm+"/admins/"+user.ID+"/disable", "", nil), 500, "INTERNAL_ERROR")

	var status string
	if err := e.db.Pool.QueryRow(ctx, `SELECT status FROM admin_users WHERE id=$1`, user.ID).Scan(&status); err != nil {
		t.Fatal(err)
	}
	if status != "active" {
		t.Fatalf("status = %s, want active", status)
	}
}
