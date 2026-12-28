package admin

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
	"github.com/KemService/account_service/internal/platform/postgres"
)

const columns = `id, username, display_name, email, is_root, status, can_read, can_write, can_manage_keys, created_at, last_login_at, password_hash`

type store struct{ db *postgres.DB }

func scan(row pgx.Row) (User, error) {
	var u User
	err := row.Scan(&u.ID, &u.Username, &u.DisplayName, &u.Email, &u.IsRoot, &u.Status, &u.CanRead, &u.CanWrite, &u.CanManageKeys,
		&u.CreatedAt, &u.LastLoginAt, &u.PasswordHash)
	if postgres.NoRows(err) {
		return u, fault.Missing("admin account")
	}
	if name, dup := postgres.UniqueViolation(err); dup {
		if name == "admin_users_email_uq" {
			return u, fault.New(fault.Conflict, fault.CodeEmailTaken, "email is already in use")
		}
		return u, fault.New(fault.Conflict, fault.CodeUsernameTaken, "username is already taken")
	}
	return u, err
}

func (s store) one(ctx context.Context, sql string, args ...any) (User, error) {
	return scan(s.db.Q(ctx).QueryRow(ctx, sql, args...))
}

func (s store) count(ctx context.Context) (int, error) {
	var n int
	err := s.db.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM admin_users`).Scan(&n)
	return n, err
}

func (s store) createRoot(ctx context.Context, username, hash string) error {
	_, err := s.db.Q(ctx).Exec(ctx,
		`INSERT INTO admin_users (username, password_hash, display_name, is_root, status, can_read, can_write, can_manage_keys)
		 VALUES ($1,$2,'Root',true,'active',true,true,true) ON CONFLICT DO NOTHING`, username, hash)
	return err
}

func (s store) createPending(ctx context.Context, username, hash, displayName, email string) (User, error) {
	return s.one(ctx, `INSERT INTO admin_users (username, password_hash, display_name, email) VALUES ($1,$2,$3,$4) RETURNING `+columns,
		username, hash, displayName, email)
}

func (s store) byID(ctx context.Context, id string) (User, error) {
	return s.one(ctx, `SELECT `+columns+` FROM admin_users WHERE id=$1`, id)
}

func (s store) byUsername(ctx context.Context, username string) (User, error) {
	return s.one(ctx, `SELECT `+columns+` FROM admin_users WHERE lower(username)=lower($1)`, username)
}

// list trả tài khoản khớp bộ lọc, pending xếp trước.
func (s store) list(ctx context.Context, f Filter, page httpx.Page) ([]User, int, error) {
	const where = ` FROM admin_users WHERE ($1='' OR status=$1)
		AND (username ILIKE $2 OR display_name ILIKE $2) AND email ILIKE $3
		AND ($4='' OR $4 = CASE WHEN is_root THEN 'root' WHEN can_write THEN 'editor' ELSE 'readonly' END)`
	args := []any{f.Status, postgres.Contains(f.User), postgres.Contains(f.Email), f.Role}
	var total int
	if err := s.db.Q(ctx).QueryRow(ctx, `SELECT count(*)`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.Q(ctx).Query(ctx,
		`SELECT `+columns+where+` ORDER BY (status='pending') DESC, created_at, id LIMIT $5 OFFSET $6`,
		append(args, page.Size, page.Offset())...)
	if err != nil {
		return nil, 0, err
	}
	items, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (User, error) { return scan(r) })
	return items, total, err
}

func (s store) exec(ctx context.Context, sql string, args ...any) error {
	_, err := s.db.Q(ctx).Exec(ctx, sql, args...)
	return err
}

func (s store) createSession(ctx context.Context, adminID, hash string, expires time.Time, c httpx.Client) error {
	if err := s.exec(ctx, `DELETE FROM admin_sessions WHERE admin_id=$1 AND expires_at <= now()`, adminID); err != nil {
		return err
	}
	return s.exec(ctx, `INSERT INTO admin_sessions (admin_id, token_hash, expires_at, ip, user_agent) VALUES ($1,$2,$3,$4,$5)`,
		adminID, hash, expires, c.IP, c.UserAgent)
}

// useSession gia hạn phiên còn hạn và trả (sessionID, adminID).
func (s store) useSession(ctx context.Context, hash string, expires time.Time) (string, string, error) {
	var sessionID, adminID string
	err := s.db.Q(ctx).QueryRow(ctx,
		`UPDATE admin_sessions SET expires_at=$2, last_used_at=now() WHERE token_hash=$1 AND expires_at > now()
		 RETURNING id, admin_id`, hash, expires).Scan(&sessionID, &adminID)
	if postgres.NoRows(err) {
		return "", "", errSignIn
	}
	return sessionID, adminID, err
}

func (s store) sessions(ctx context.Context, adminID string) ([]Session, error) {
	rows, err := s.db.Q(ctx).Query(ctx,
		`SELECT id, ip, user_agent, created_at, last_used_at, expires_at FROM admin_sessions
		 WHERE admin_id=$1 AND expires_at > now() ORDER BY last_used_at DESC, id`, adminID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Session, error) {
		var v Session
		err := r.Scan(&v.ID, &v.IP, &v.UserAgent, &v.CreatedAt, &v.LastUsedAt, &v.ExpiresAt)
		return v, err
	})
}

func (s store) deleteSession(ctx context.Context, adminID, sessionID string) error {
	tag, err := s.db.Q(ctx).Exec(ctx, `DELETE FROM admin_sessions WHERE id=$1 AND admin_id=$2`, sessionID, adminID)
	if err == nil && tag.RowsAffected() == 0 {
		return fault.Missing("session")
	}
	return err
}

func (s store) deleteExcept(ctx context.Context, adminID, keep string) error {
	return s.exec(ctx, `DELETE FROM admin_sessions WHERE admin_id=$1 AND id::text <> $2`, adminID, keep)
}
