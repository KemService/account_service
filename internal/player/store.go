package player

import (
	"context"
	"encoding/json"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
	"github.com/KemService/account_service/internal/platform/postgres"
)

const columns = `id, username, display_name, email, created_at, archived_at, is_guest, email_verified_at IS NOT NULL`

type store struct{ db *postgres.DB }

func scan(row pgx.Row) (Player, error) {
	var p Player
	err := row.Scan(&p.ID, &p.Username, &p.DisplayName, &p.Email, &p.CreatedAt, &p.ArchivedAt, &p.IsGuest, &p.EmailVerified)
	if postgres.NoRows(err) {
		return p, fault.Missing("player")
	}
	return p, conflict(err)
}

func conflict(err error) error {
	switch name, ok := postgres.UniqueViolation(err); {
	case ok && name == "players_email_uq":
		return fault.New(fault.Conflict, fault.CodeEmailTaken, "email is already in use")
	case ok:
		return fault.New(fault.Conflict, fault.CodeUsernameTaken, "username is already taken")
	}
	return err
}

func (s store) create(ctx context.Context, username, displayName, email string) (Player, error) {
	return scan(s.db.Q(ctx).QueryRow(ctx,
		`INSERT INTO players (username, display_name, email) VALUES ($1,$2,$3) RETURNING `+columns,
		username, displayName, email))
}

func (s store) createGuest(ctx context.Context, username, displayName string) (Player, error) {
	return scan(s.db.Q(ctx).QueryRow(ctx,
		`INSERT INTO players (username, display_name, is_guest) VALUES ($1,$2,true) RETURNING `+columns,
		username, displayName))
}

// upgrade bỏ cờ khách; username rỗng giữ nguyên.
func (s store) upgrade(ctx context.Context, id, username string) (Player, error) {
	return scan(s.db.Q(ctx).QueryRow(ctx,
		`UPDATE players SET is_guest=false, username=COALESCE(NULLIF($2,''),username) WHERE id=$1 RETURNING `+columns,
		id, username))
}

func (s store) byID(ctx context.Context, id string) (Player, error) {
	return scan(s.db.Q(ctx).QueryRow(ctx, `SELECT `+columns+` FROM players WHERE id=$1`, id))
}

func (s store) byUsername(ctx context.Context, username string) (Player, error) {
	return scan(s.db.Q(ctx).QueryRow(ctx, `SELECT `+columns+` FROM players WHERE username=$1`, username))
}

func (s store) update(ctx context.Context, id string, p Profile) (Player, error) {
	return scan(s.db.Q(ctx).QueryRow(ctx,
		`UPDATE players SET display_name=COALESCE($2,display_name), email=COALESCE($3,email),
		 email_verified_at=CASE WHEN $3::text IS NULL OR lower($3)=lower(email) THEN email_verified_at END
		 WHERE id=$1 RETURNING `+columns,
		id, p.DisplayName, p.Email))
}

// markEmailVerified cho biết email có còn là email của người chơi không.
func (s store) markEmailVerified(ctx context.Context, id, email string) (bool, error) {
	tag, err := s.db.Q(ctx).Exec(ctx,
		`UPDATE players SET email_verified_at=now() WHERE id=$1 AND email <> '' AND lower(email)=lower($2)`, id, email)
	return tag.RowsAffected() > 0, conflict(err)
}

func (s store) byVerifiedEmail(ctx context.Context, email string) (Player, error) {
	return scan(s.db.Q(ctx).QueryRow(ctx, `SELECT `+columns+` FROM players
		WHERE lower(email)=lower($1) AND email <> '' AND email_verified_at IS NOT NULL`, email))
}

// lockActive trả thời điểm lưu trữ và giữ dòng đến hết transaction để không bị lưu trữ xen giữa.
func (s store) lockActive(ctx context.Context, id string) (*time.Time, error) {
	var at *time.Time
	err := s.db.Q(ctx).QueryRow(ctx, `SELECT archived_at FROM players WHERE id=$1 FOR SHARE`, id).Scan(&at)
	if postgres.NoRows(err) {
		return nil, fault.Missing("player")
	}
	return at, err
}

// lockForUpdate như lockActive nhưng loại trừ mọi transaction khác cũng khóa dòng này.
// NO KEY UPDATE vẫn cho chèn dòng ở bảng tham chiếu tới người chơi.
func (s store) lockForUpdate(ctx context.Context, id string) (*time.Time, error) {
	var at *time.Time
	err := s.db.Q(ctx).QueryRow(ctx, `SELECT archived_at FROM players WHERE id=$1 FOR NO KEY UPDATE`, id).Scan(&at)
	if postgres.NoRows(err) {
		return nil, fault.Missing("player")
	}
	return at, err
}

// archive giữ mốc cũ nếu tài khoản đã được lưu trữ.
func (s store) archive(ctx context.Context, id string) (Player, error) {
	return scan(s.db.Q(ctx).QueryRow(ctx,
		`UPDATE players SET archived_at=COALESCE(archived_at, now()) WHERE id=$1 RETURNING `+columns, id))
}

// restore cho biết có tài khoản lưu trữ nào được khôi phục không.
func (s store) restore(ctx context.Context, id string) (bool, error) {
	tag, err := s.db.Q(ctx).Exec(ctx, `UPDATE players SET archived_at=NULL WHERE id=$1 AND archived_at IS NOT NULL`, id)
	return tag.RowsAffected() > 0, err
}

// purge xóa hẳn tài khoản đã lưu trữ ít nhất retention; bảng liên quan xóa theo khóa ngoại.
func (s store) purge(ctx context.Context, id string, retention time.Duration) (bool, error) {
	tag, err := s.db.Q(ctx).Exec(ctx,
		`DELETE FROM players WHERE id=$1 AND archived_at <= now() - make_interval(secs => $2)`, id, retention.Seconds())
	return tag.RowsAffected() > 0, err
}

func (s store) list(ctx context.Context, f Filter, retention time.Duration, page httpx.Page) ([]Player, int, error) {
	const where = ` FROM players WHERE (username ILIKE $1 OR display_name ILIKE $1 OR email ILIKE $1)
		AND ($2::timestamptz IS NULL OR created_at >= $2) AND ($3::timestamptz IS NULL OR created_at < $3)
		AND ($4::uuid[] IS NULL OR id = ANY($4)) AND ($5::uuid[] IS NULL OR id <> ALL($5))
		AND id::text ILIKE $6 AND (username ILIKE $7 OR display_name ILIKE $7) AND email ILIKE $8
		AND ($9::boolean IS NULL OR (archived_at IS NOT NULL) = $9)
		AND (NOT $10::boolean OR archived_at <= now() - make_interval(secs => $11))
		AND (NOT $12::boolean OR is_guest)`
	args := []any{postgres.Contains(f.Search), f.From, f.To, f.Only, f.Except,
		postgres.Contains(f.ID), postgres.Contains(f.Name), postgres.Contains(f.Email),
		f.Archived, f.Deletable, retention.Seconds(), f.Guest}
	order := `created_at DESC`
	if f.Deletable || (f.Archived != nil && *f.Archived) {
		order = `archived_at` // lưu trữ lâu nhất lên đầu
	}
	var total int
	if err := s.db.Q(ctx).QueryRow(ctx, `SELECT count(*)`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.Q(ctx).Query(ctx, `SELECT `+columns+where+` ORDER BY `+order+`, id LIMIT $13 OFFSET $14`,
		append(args, page.Size, page.Offset())...)
	if err != nil {
		return nil, 0, err
	}
	items, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Player, error) { return scan(r) })
	return items, total, err
}

func (s store) gameData(ctx context.Context, playerID string) ([]GameData, error) {
	rows, err := s.db.Q(ctx).Query(ctx,
		`SELECT game_id, user_data, updated_at FROM player_game_data WHERE player_id=$1 ORDER BY game_id`, playerID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (GameData, error) {
		var d GameData
		err := r.Scan(&d.GameID, &d.UserData, &d.UpdatedAt)
		return d, err
	})
}

// playedGames trả game người chơi đã có user_data, mới lưu trước.
func (s store) playedGames(ctx context.Context, playerID string) ([]GameData, error) {
	rows, err := s.db.Q(ctx).Query(ctx,
		`SELECT game_id, updated_at FROM player_game_data WHERE player_id=$1 ORDER BY updated_at DESC, game_id`, playerID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (GameData, error) {
		var d GameData
		err := r.Scan(&d.GameID, &d.UpdatedAt)
		return d, err
	})
}

func (s store) usernames(ctx context.Context, ids []string) (map[string]string, error) {
	rows, err := s.db.Q(ctx).Query(ctx, `SELECT id::text, username FROM players WHERE id = ANY($1::uuid[])`, ids)
	if err != nil {
		return nil, err
	}
	out := make(map[string]string, len(ids))
	var id, username string
	_, err = pgx.ForEachRow(rows, []any{&id, &username}, func() error {
		out[id] = username
		return nil
	})
	return out, err
}

func (s store) listData(ctx context.Context, f DataFilter, page httpx.Page) ([]DataEntry, int, error) {
	const where = ` FROM player_game_data d JOIN players p ON p.id = d.player_id
		WHERE ($1 = '' OR d.player_id::text = lower($1)) AND ($2 = '' OR d.game_id::text = lower($2))
		AND ($3::timestamptz IS NULL OR d.updated_at >= $3) AND ($4::timestamptz IS NULL OR d.updated_at < $4)`
	args := []any{f.PlayerID, f.GameID, f.From, f.To}
	var total int
	if err := s.db.Q(ctx).QueryRow(ctx, `SELECT count(*)`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.Q(ctx).Query(ctx, `SELECT d.player_id::text || ':' || d.game_id::text, d.player_id, p.username,
		d.game_id, d.user_data, d.updated_at`+where+` ORDER BY d.updated_at DESC, d.player_id, d.game_id LIMIT $5 OFFSET $6`,
		append(args, page.Size, page.Offset())...)
	if err != nil {
		return nil, 0, err
	}
	items, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (DataEntry, error) {
		var d DataEntry
		err := r.Scan(&d.ID, &d.PlayerID, &d.Username, &d.GameID, &d.UserData, &d.UpdatedAt)
		return d, err
	})
	return items, total, err
}

func (s store) userData(ctx context.Context, playerID, gameID string) (Snapshot, error) {
	var d Snapshot
	err := s.db.Q(ctx).QueryRow(ctx,
		`SELECT user_data, version FROM player_game_data WHERE player_id=$1 AND game_id=$2`, playerID, gameID).
		Scan(&d.UserData, &d.Version)
	if postgres.NoRows(err) {
		return Snapshot{UserData: json.RawMessage(`{}`)}, nil
	}
	return d, err
}

// saveUserData chỉ ghi khi version đang lưu đúng bằng version (0 là chưa có dòng) và trả version mới;
// false là version đã cũ.
func (s store) saveUserData(ctx context.Context, playerID, gameID string, data json.RawMessage, version int64) (int64, bool, error) {
	query := `UPDATE player_game_data SET user_data=$3, version=version+1, updated_at=now()
		WHERE player_id=$1 AND game_id=$2 AND version=$4 RETURNING version`
	args := []any{playerID, gameID, data, version}
	if version == 0 {
		query = `INSERT INTO player_game_data (player_id, game_id, user_data) VALUES ($1,$2,$3)
			ON CONFLICT (player_id, game_id) DO NOTHING RETURNING version`
		args = args[:3]
	}
	var saved int64
	err := s.db.Q(ctx).QueryRow(ctx, query, args...).Scan(&saved)
	switch {
	case postgres.NoRows(err):
		return 0, false, nil
	// JSON hợp lệ nhưng jsonb không lưu được, ví dụ chuỗi chứa \u0000.
	case postgres.BadData(err):
		return 0, false, fault.Validation("user_data", "user_data contains a value that cannot be stored")
	}
	return saved, err == nil, err
}
