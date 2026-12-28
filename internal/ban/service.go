package ban

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
	"github.com/KemService/account_service/internal/platform/postgres"
)

const (
	activeCond = `lifted_at IS NULL AND (expires_at IS NULL OR expires_at > now())`
	columns    = `id, player_id, game_id, reason, note, expires_at, created_at, created_by, lifted_at, lifted_by, (` + activeCond + `)`
	maxHours   = 24 * 365 * 100
)

// Service là nghiệp vụ ban.
type Service struct{ db *postgres.DB }

// NewService tạo Service.
func NewService(db *postgres.DB) *Service { return &Service{db} }

func scan(row pgx.Row) (Ban, error) {
	var b Ban
	err := row.Scan(&b.ID, &b.PlayerID, &b.GameID, &b.Reason, &b.Note, &b.ExpiresAt,
		&b.CreatedAt, &b.CreatedBy, &b.LiftedAt, &b.LiftedBy, &b.Active)
	return b, err
}

// current trả lệnh còn hiệu lực đang áp dụng, nil nếu không có; gameID nil chỉ xét toàn cục.
// Ban toàn cục được ưu tiên, rồi đến lệnh kéo dài nhất.
func (s *Service) current(ctx context.Context, playerID string, gameID *string) (*Ban, error) {
	b, err := scan(s.db.Q(ctx).QueryRow(ctx,
		`SELECT `+columns+` FROM bans WHERE player_id=$1 AND (game_id IS NULL OR game_id=$2) AND `+activeCond+`
		 ORDER BY (game_id IS NULL) DESC, expires_at DESC NULLS FIRST LIMIT 1`, playerID, gameID))
	if postgres.NoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &b, nil
}

// currentAll trả lệnh kéo dài nhất còn hiệu lực của mỗi phạm vi: toàn cục và từng game.
func (s *Service) currentAll(ctx context.Context, playerID string) ([]Ban, error) {
	rows, err := s.db.Q(ctx).Query(ctx,
		`SELECT DISTINCT ON (game_id) `+columns+` FROM bans WHERE player_id=$1 AND `+activeCond+`
		 ORDER BY game_id, expires_at DESC NULLS FIRST`, playerID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Ban, error) { return scan(r) })
}

// check trả lỗi USER_BANNED của lệnh đang áp dụng; gameID nil chỉ xét toàn cục.
func (s *Service) check(ctx context.Context, playerID string, gameID *string) error {
	b, err := s.current(ctx, playerID, gameID)
	if err != nil || b == nil {
		return err
	}
	return b.Error()
}

// CheckAccount kiểm tra ban toàn cục.
func (s *Service) CheckAccount(ctx context.Context, playerID string) error {
	return s.check(ctx, playerID, nil)
}

// CheckGame kiểm tra ban toàn cục và ban của game.
func (s *Service) CheckGame(ctx context.Context, playerID, gameID string) error {
	return s.check(ctx, playerID, &gameID)
}

// Banned cho biết người chơi nào đang có lệnh cấm còn hiệu lực.
func (s *Service) Banned(ctx context.Context, playerIDs []string) (map[string]bool, error) {
	rows, err := s.db.Q(ctx).Query(ctx,
		`SELECT DISTINCT player_id::text FROM bans WHERE player_id = ANY($1::uuid[]) AND `+activeCond, playerIDs)
	if err != nil {
		return nil, err
	}
	ids, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

// BannedIDs trả id mọi người chơi đang bị ban, toàn cục hoặc theo game.
func (s *Service) BannedIDs(ctx context.Context) ([]string, error) {
	rows, err := s.db.Q(ctx).Query(ctx, `SELECT DISTINCT player_id::text FROM bans WHERE `+activeCond)
	if err != nil {
		return nil, err
	}
	// CollectRows luôn trả slice khác nil, kể cả khi không có dòng nào.
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

// List trả lịch sử ban của người chơi.
func (s *Service) List(ctx context.Context, playerID string) ([]Ban, error) {
	rows, err := s.db.Q(ctx).Query(ctx, `SELECT `+columns+` FROM bans WHERE player_id=$1 ORDER BY created_at DESC, id`, playerID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(r pgx.CollectableRow) (Ban, error) { return scan(r) })
}

// Players là phần dữ liệu người chơi mà lịch sử ban cần.
type Players interface {
	Usernames(ctx context.Context, ids []string) (map[string]string, error)
}

// Search trả lịch sử ban của mọi người chơi, mới nhất trước.
func (s *Service) Search(ctx context.Context, players Players, f Filter, page httpx.Page) ([]Entry, int, error) {
	if f.PlayerID != "" && !httpx.IsUUID(f.PlayerID) {
		return nil, 0, fault.Validation("player_id", "unknown player")
	}
	if f.GameID != "" && !httpx.IsUUID(f.GameID) {
		return nil, 0, fault.Validation("game_id", "unknown game")
	}
	switch f.Status {
	case "", "active", "lifted", "expired":
	default:
		return nil, 0, fault.Validation("status", "status must be active, lifted or expired")
	}
	const where = ` FROM bans WHERE ($1 = '' OR player_id::text = lower($1))
		AND ($2 = '' OR game_id::text = lower($2))
		AND CASE $3 WHEN 'active' THEN ` + activeCond + `
			WHEN 'lifted' THEN lifted_at IS NOT NULL
			WHEN 'expired' THEN lifted_at IS NULL AND expires_at <= now()
			ELSE true END
		AND ($4::timestamptz IS NULL OR created_at >= $4) AND ($5::timestamptz IS NULL OR created_at < $5)`
	args := []any{f.PlayerID, f.GameID, f.Status, f.From, f.To}
	var total int
	if err := s.db.Q(ctx).QueryRow(ctx, `SELECT count(*)`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.Q(ctx).Query(ctx, `SELECT `+columns+where+` ORDER BY created_at DESC, id LIMIT $6 OFFSET $7`,
		append(args, page.Size, page.Offset())...)
	if err != nil {
		return nil, 0, err
	}
	bans, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Ban, error) { return scan(r) })
	if err != nil {
		return nil, 0, err
	}
	playerIDs := make([]string, len(bans))
	for i, b := range bans {
		playerIDs[i] = b.PlayerID
	}
	names, err := players.Usernames(ctx, playerIDs)
	if err != nil {
		return nil, 0, err
	}
	entries := make([]Entry, len(bans))
	for i, b := range bans {
		entries[i] = Entry{Ban: b, Username: names[b.PlayerID]}
	}
	return entries, total, nil
}

// Request là dữ liệu tạo lệnh ban. DurationHours = 0 là vĩnh viễn.
type Request struct {
	GameID        *string `json:"game_id"`
	Reason        string  `json:"reason"`
	Note          string  `json:"note"`
	DurationHours int     `json:"duration_hours"`
}

// Create cấm người chơi.
func (s *Service) Create(ctx context.Context, playerID, by string, req Request) (Ban, error) {
	req.Reason, req.Note = strings.TrimSpace(req.Reason), strings.TrimSpace(req.Note)
	if n := utf8.RuneCountInString(req.Reason); n < 1 || n > 500 {
		return Ban{}, fault.Validation("reason", "reason must be 1-500 characters")
	}
	if utf8.RuneCountInString(req.Note) > 2000 {
		return Ban{}, fault.Validation("note", "note must be at most 2000 characters")
	}
	if req.DurationHours < 0 || req.DurationHours > maxHours {
		return Ban{}, fault.Validation("duration_hours", "duration_hours must be 0 (permanent) or a positive number of hours")
	}
	if req.GameID != nil && *req.GameID == "" {
		req.GameID = nil
	}
	if req.GameID != nil && !httpx.IsUUID(*req.GameID) {
		return Ban{}, fault.Validation("game_id", "unknown game")
	}
	var expires *time.Time
	if req.DurationHours > 0 {
		t := time.Now().Add(time.Duration(req.DurationHours) * time.Hour)
		expires = &t
	}
	b, err := scan(s.db.Q(ctx).QueryRow(ctx,
		`INSERT INTO bans (player_id, game_id, reason, note, expires_at, created_by) VALUES ($1,$2,$3,$4,$5,$6) RETURNING `+columns,
		playerID, req.GameID, req.Reason, req.Note, expires, by))
	if postgres.MissingReference(err) {
		return Ban{}, fault.Missing("player or game")
	}
	return b, err
}

// Lift gỡ lệnh cấm còn hiệu lực.
func (s *Service) Lift(ctx context.Context, id, by string) (Ban, error) {
	b, err := scan(s.db.Q(ctx).QueryRow(ctx,
		`UPDATE bans SET lifted_at=now(), lifted_by=$2 WHERE id=$1 AND `+activeCond+` RETURNING `+columns, id, by))
	if postgres.NoRows(err) {
		return Ban{}, fault.Missing("active ban")
	}
	return b, err
}
