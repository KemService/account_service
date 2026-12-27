package auth

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/postgres"
)

const (
	providerPassword = "password"
	// providerGuest giữ băm guest token ở cột subject.
	providerGuest = "guest"
)

type store struct{ db *postgres.DB }

func (s store) setPassword(ctx context.Context, playerID, hash string) error {
	_, err := s.db.Q(ctx).Exec(ctx,
		`INSERT INTO player_credentials (player_id, provider, subject, secret_hash) VALUES ($1,$2,$3,$4)
		 ON CONFLICT (player_id, provider) DO UPDATE SET secret_hash=EXCLUDED.secret_hash`,
		playerID, providerPassword, playerID, hash)
	if postgres.MissingReference(err) {
		return fault.Missing("player")
	}
	return err
}

func (s store) passwordHash(ctx context.Context, playerID string) (string, error) {
	var hash string
	err := s.db.Q(ctx).QueryRow(ctx,
		`SELECT secret_hash FROM player_credentials WHERE player_id=$1 AND provider=$2`,
		playerID, providerPassword).Scan(&hash)
	if postgres.NoRows(err) {
		return "", nil
	}
	return hash, err
}

// playerByIdentity trả người chơi đã liên kết danh tính, rỗng nếu chưa có.
func (s store) playerByIdentity(ctx context.Context, provider, subject string) (string, error) {
	var playerID string
	err := s.db.Q(ctx).QueryRow(ctx,
		`SELECT player_id FROM player_credentials WHERE provider=$1 AND subject=$2`, provider, subject).Scan(&playerID)
	if postgres.NoRows(err) {
		return "", nil
	}
	return playerID, err
}

// addIdentity liên kết danh tính; khóa duy nhất quyết định khi có hai request cùng lúc.
func (s store) addIdentity(ctx context.Context, playerID, provider, subject string) error {
	_, err := s.db.Q(ctx).Exec(ctx,
		`INSERT INTO player_credentials (player_id, provider, subject) VALUES ($1,$2,$3)`, playerID, provider, subject)
	switch name, ok := postgres.UniqueViolation(err); {
	case ok && name == "player_credentials_pkey":
		return errAlreadyLinked
	case ok:
		return errIdentityInUse
	}
	return err
}

// methods trả các cách đăng nhập; lock giữ các dòng đến hết transaction.
func (s store) methods(ctx context.Context, playerID string, lock bool) ([]string, error) {
	query := `SELECT provider FROM player_credentials WHERE player_id=$1 ORDER BY provider`
	if lock {
		query += ` FOR UPDATE`
	}
	rows, err := s.db.Q(ctx).Query(ctx, query, playerID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func (s store) deleteIdentity(ctx context.Context, playerID, provider string) error {
	_, err := s.db.Q(ctx).Exec(ctx,
		`DELETE FROM player_credentials WHERE player_id=$1 AND provider=$2`, playerID, provider)
	return err
}

// addDeletion ghi yêu cầu xóa dữ liệu từ Facebook; playerID rỗng là đã xử lý xong.
func (s store) addDeletion(ctx context.Context, code, playerID string) error {
	_, err := s.db.Q(ctx).Exec(ctx,
		`INSERT INTO data_deletions (code, player_id) VALUES ($1, NULLIF($2,'')::uuid)`, code, playerID)
	return err
}

// deletionPlayer trả người chơi còn chờ xóa của yêu cầu, rỗng nếu đã xong.
func (s store) deletionPlayer(ctx context.Context, code string) (string, error) {
	var playerID string
	err := s.db.Q(ctx).QueryRow(ctx,
		`SELECT COALESCE(player_id::text, '') FROM data_deletions WHERE code=$1`, code).Scan(&playerID)
	if postgres.NoRows(err) {
		return "", fault.Missing("deletion request")
	}
	return playerID, err
}

type newSession struct {
	playerID, accessHash, refreshHash string
	accessExpires, refreshExpires     time.Time
	ip, userAgent                     string
}

func (s store) createSession(ctx context.Context, n newSession) error {
	// Dọn phiên hết hạn của chính người này để bảng không phình.
	if _, err := s.db.Q(ctx).Exec(ctx,
		`DELETE FROM player_sessions WHERE player_id=$1 AND refresh_expires_at <= now()`, n.playerID); err != nil {
		return err
	}
	_, err := s.db.Q(ctx).Exec(ctx,
		`INSERT INTO player_sessions (player_id, access_hash, refresh_hash, access_expires_at, refresh_expires_at, ip, user_agent)
		 VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		n.playerID, n.accessHash, n.refreshHash, n.accessExpires, n.refreshExpires, n.ip, n.userAgent)
	return err
}

// byAccess trả (sessionID, playerID) của access token còn hạn.
func (s store) byAccess(ctx context.Context, hash string) (string, string, error) {
	var sessionID, playerID string
	err := s.db.Q(ctx).QueryRow(ctx,
		`SELECT id, player_id FROM player_sessions WHERE access_hash=$1 AND access_expires_at > now()`,
		hash).Scan(&sessionID, &playerID)
	if postgres.NoRows(err) {
		return "", "", ErrInvalidToken
	}
	return sessionID, playerID, err
}

// alive cho biết phiên của người chơi còn đăng nhập: chưa bị xóa và refresh token còn hạn.
func (s store) alive(ctx context.Context, playerID, sessionID string) (bool, error) {
	var ok bool
	err := s.db.Q(ctx).QueryRow(ctx,
		`SELECT EXISTS (SELECT 1 FROM player_sessions WHERE id=$1 AND player_id=$2 AND refresh_expires_at > now())`,
		sessionID, playerID).Scan(&ok)
	return ok, err
}

func (s store) touch(ctx context.Context, sessionID string) error {
	_, err := s.db.Q(ctx).Exec(ctx,
		`UPDATE player_sessions SET last_used_at=now() WHERE id=$1 AND last_used_at < now() - interval '1 minute'`, sessionID)
	return err
}

func (s store) byRefresh(ctx context.Context, hash string) (string, error) {
	var playerID string
	err := s.db.Q(ctx).QueryRow(ctx,
		`SELECT player_id FROM player_sessions WHERE refresh_hash=$1 AND refresh_expires_at > now()`, hash).Scan(&playerID)
	if postgres.NoRows(err) {
		return "", ErrInvalidToken
	}
	return playerID, err
}

// rotate thay cả hai token; điều kiện theo refresh cũ để mỗi refresh chỉ dùng một lần.
func (s store) rotate(ctx context.Context, oldRefresh string, n newSession) error {
	tag, err := s.db.Q(ctx).Exec(ctx,
		`UPDATE player_sessions SET access_hash=$2, refresh_hash=$3, access_expires_at=$4, refresh_expires_at=$5,
		 ip=$6, user_agent=$7, last_used_at=now() WHERE refresh_hash=$1`,
		oldRefresh, n.accessHash, n.refreshHash, n.accessExpires, n.refreshExpires, n.ip, n.userAgent)
	if err == nil && tag.RowsAffected() == 0 {
		return ErrInvalidToken
	}
	return err
}

func (s store) sessions(ctx context.Context, playerID string) ([]Session, error) {
	rows, err := s.db.Q(ctx).Query(ctx,
		`SELECT id, ip, user_agent, created_at, last_used_at, refresh_expires_at FROM player_sessions
		 WHERE player_id=$1 AND refresh_expires_at > now() ORDER BY last_used_at DESC, id`, playerID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Session, error) {
		var v Session
		err := r.Scan(&v.ID, &v.IP, &v.UserAgent, &v.CreatedAt, &v.LastUsedAt, &v.ExpiresAt)
		return v, err
	})
}

func (s store) deleteSession(ctx context.Context, playerID, sessionID string) error {
	tag, err := s.db.Q(ctx).Exec(ctx, `DELETE FROM player_sessions WHERE id=$1 AND player_id=$2`, sessionID, playerID)
	if err == nil && tag.RowsAffected() == 0 {
		return fault.Missing("session")
	}
	return err
}

// deleteExcept xóa mọi phiên trừ keep; keep rỗng là xóa tất cả.
func (s store) deleteExcept(ctx context.Context, playerID, keep string) error {
	_, err := s.db.Q(ctx).Exec(ctx,
		`DELETE FROM player_sessions WHERE player_id=$1 AND id::text <> $2`, playerID, keep)
	return err
}
