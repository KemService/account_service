// Package game quản lý danh mục game.
package game

import (
	"context"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
	"github.com/KemService/account_service/internal/platform/postgres"
)

var codePattern = regexp.MustCompile(`^[a-zA-Z0-9._-]{1,64}$`)

// Giới hạn kích thước user_data của một người chơi, tính bằng KB.
const (
	defaultUserDataKB = 512
	maxUserDataKB     = 1024
)

// Game là một game dùng dịch vụ tài khoản. Code là game_code mà client và dịch vụ gửi,
// luôn lưu bằng chữ thường.
type Game struct {
	ID            string    `json:"id"`
	Code          string    `json:"code"`
	Name          string    `json:"name"`
	Active        bool      `json:"active"`
	MaxUserDataKB int       `json:"max_user_data_kb"`
	CreatedAt     time.Time `json:"created_at"`
}

const columns = `id, code, name, active, max_user_data_kb, created_at`

// Service là nghiệp vụ game.
type Service struct{ db *postgres.DB }

// NewService tạo Service.
func NewService(db *postgres.DB) *Service { return &Service{db} }

func scan(row pgx.Row) (Game, error) {
	var g Game
	err := row.Scan(&g.ID, &g.Code, &g.Name, &g.Active, &g.MaxUserDataKB, &g.CreatedAt)
	if postgres.NoRows(err) {
		return g, fault.Missing("game")
	}
	if _, dup := postgres.UniqueViolation(err); dup {
		return g, fault.New(fault.Conflict, fault.CodeGameCodeTaken, "game code already exists")
	}
	return g, err
}

func checkName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if n := utf8.RuneCountInString(name); n < 1 || n > 128 {
		return "", fault.Validation("name", "name must be 1-128 characters")
	}
	return name, nil
}

func checkLimit(kb int) error {
	if kb < 1 || kb > maxUserDataKB {
		return fault.Validation("max_user_data_kb", "max user data must be 1-1024 KB")
	}
	return nil
}

// Filter lọc danh sách game; trường rỗng hoặc nil là không lọc.
type Filter struct {
	Search string // chuỗi con của tên hoặc code
	Name   string // chuỗi con của tên
	Code   string // chuỗi con của code
	Active *bool
}

// List trả game khớp bộ lọc, theo tên.
func (s *Service) List(ctx context.Context, f Filter, page httpx.Page) ([]Game, int, error) {
	const where = ` FROM games WHERE (name ILIKE $1 OR code ILIKE $1) AND ($2::boolean IS NULL OR active = $2)
		AND name ILIKE $3 AND code ILIKE $4`
	args := []any{postgres.Contains(strings.TrimSpace(f.Search)), f.Active,
		postgres.Contains(strings.TrimSpace(f.Name)), postgres.Contains(strings.TrimSpace(f.Code))}
	var total int
	if err := s.db.Q(ctx).QueryRow(ctx, `SELECT count(*)`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.Q(ctx).Query(ctx, `SELECT `+columns+where+` ORDER BY name, code LIMIT $5 OFFSET $6`,
		append(args, page.Size, page.Offset())...)
	if err != nil {
		return nil, 0, err
	}
	items, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Game, error) { return scan(r) })
	return items, total, err
}

// PublicGame là phần của một game mà người chơi được biết.
type PublicGame struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// ListActive trả mọi game đang bật, theo tên.
func (s *Service) ListActive(ctx context.Context) ([]PublicGame, error) {
	rows, err := s.db.Q(ctx).Query(ctx, `SELECT code, name FROM games WHERE active ORDER BY name, code`)
	if err != nil {
		return nil, err
	}
	// CollectRows luôn trả slice khác nil, kể cả khi không có dòng nào.
	return pgx.CollectRows(rows, pgx.RowToStructByPos[PublicGame])
}

// ByIDs trả game theo id, kể cả game đã tắt.
func (s *Service) ByIDs(ctx context.Context, ids []string) (map[string]Game, error) {
	rows, err := s.db.Q(ctx).Query(ctx, `SELECT `+columns+` FROM games WHERE id = ANY($1::uuid[])`, ids)
	if err != nil {
		return nil, err
	}
	games, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Game, error) { return scan(r) })
	if err != nil {
		return nil, err
	}
	out := make(map[string]Game, len(games))
	for _, g := range games {
		out[g.ID] = g
	}
	return out, nil
}

// activeParam đọc status: rỗng, active hoặc disabled.
func activeParam(r *http.Request) (*bool, error) {
	switch status := r.URL.Query().Get("status"); status {
	case "":
		return nil, nil
	case "active", "disabled":
		active := status == "active"
		return &active, nil
	default:
		return nil, fault.Validation("status", "status must be active or disabled")
	}
}

// ActiveByCode trả game đang bật theo code, không phân biệt hoa thường; game đang tắt trả GAME_DISABLED.
func (s *Service) ActiveByCode(ctx context.Context, code string) (Game, error) {
	return active(s.db.Q(ctx).QueryRow(ctx, `SELECT `+columns+` FROM games WHERE code=$1`, strings.ToLower(code)))
}

func active(row pgx.Row) (Game, error) {
	g, err := scan(row)
	if err != nil {
		return Game{}, err
	}
	if !g.Active {
		return Game{}, fault.New(fault.Forbidden, fault.CodeGameDisabled, "this game is currently disabled")
	}
	return g, nil
}

// Create thêm game; maxKB nil dùng mặc định.
func (s *Service) Create(ctx context.Context, code, name string, maxKB *int) (Game, error) {
	code = strings.TrimSpace(code)
	if !codePattern.MatchString(code) {
		return Game{}, fault.Validation("code", "code must be 1-64 characters of letters, digits, '.', '_' or '-'")
	}
	name, err := checkName(name)
	if err != nil {
		return Game{}, err
	}
	limit := defaultUserDataKB
	if maxKB != nil {
		limit = *maxKB
	}
	if err := checkLimit(limit); err != nil {
		return Game{}, err
	}
	return scan(s.db.Q(ctx).QueryRow(ctx,
		`INSERT INTO games (code, name, max_user_data_kb) VALUES ($1,$2,$3) RETURNING `+columns,
		strings.ToLower(code), name, limit))
}

// Update đổi tên, bật/tắt hoặc giới hạn user_data; code không đổi được.
func (s *Service) Update(ctx context.Context, id string, name *string, active *bool, maxKB *int) (Game, error) {
	if name != nil {
		v, err := checkName(*name)
		if err != nil {
			return Game{}, err
		}
		name = &v
	}
	if maxKB != nil {
		if err := checkLimit(*maxKB); err != nil {
			return Game{}, err
		}
	}
	return scan(s.db.Q(ctx).QueryRow(ctx,
		`UPDATE games SET name=COALESCE($2,name), active=COALESCE($3,active),
		 max_user_data_kb=COALESCE($4,max_user_data_kb) WHERE id=$1 RETURNING `+columns,
		id, name, active, maxKB))
}

// RegisterPublic gắn route người chơi xem danh sách game; guard yêu cầu access token hợp lệ.
func (s *Service) RegisterPublic(mux *http.ServeMux, guard func(http.HandlerFunc) http.HandlerFunc) {
	mux.HandleFunc("GET /api/v1/games", guard(func(w http.ResponseWriter, r *http.Request) {
		items, err := s.ListActive(r.Context())
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, map[string]any{"items": items})
	}))
}

// RegisterAdmin gắn route quản lý game.
func (s *Service) RegisterAdmin(mux *http.ServeMux, guard httpx.Guard, audit httpx.Auditor) {
	mux.HandleFunc("GET /api/admin/games", guard.Read(func(w http.ResponseWriter, r *http.Request) {
		page := httpx.ParsePage(r)
		active, err := activeParam(r)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		q := r.URL.Query()
		filter := Filter{Search: q.Get("q"), Name: q.Get("name"), Code: q.Get("code"), Active: active}
		items, total, err := s.List(r.Context(), filter, page)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, httpx.List[Game]{Items: items, Total: total, Page: page})
	}))
	mux.HandleFunc("POST /api/admin/games", guard.Write(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Code          string `json:"code"`
			Name          string `json:"name"`
			MaxUserDataKB *int   `json:"max_user_data_kb"`
		}
		err := httpx.Decode(r, &req)
		var g Game
		if err == nil {
			g, err = s.Create(r.Context(), req.Code, req.Name, req.MaxUserDataKB)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		audit.Record(r.Context(), "game.create", "game", g.ID, map[string]any{"code": g.Code, "max_user_data_kb": g.MaxUserDataKB})
		httpx.Created(w, g)
	}))
	mux.HandleFunc("PATCH /api/admin/games/{id}", guard.Write(func(w http.ResponseWriter, r *http.Request) {
		id, err := httpx.ID(r, "id")
		var req struct {
			Name          *string `json:"name"`
			Active        *bool   `json:"active"`
			MaxUserDataKB *int    `json:"max_user_data_kb"`
		}
		if err == nil {
			err = httpx.Decode(r, &req)
		}
		var g Game
		if err == nil {
			g, err = s.Update(r.Context(), id, req.Name, req.Active, req.MaxUserDataKB)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		audit.Record(r.Context(), "game.update", "game", g.ID, map[string]any{"name": g.Name, "active": g.Active, "max_user_data_kb": g.MaxUserDataKB})
		httpx.OK(w, g)
	}))
}
