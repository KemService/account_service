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

// Game là một game dùng dịch vụ tài khoản. Code là game_code mà Matchmaking gửi.
type Game struct {
	ID        string    `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
}

const columns = `id, code, name, active, created_at`

// Service là nghiệp vụ game.
type Service struct{ db *postgres.DB }

// NewService tạo Service.
func NewService(db *postgres.DB) *Service { return &Service{db} }

func scan(row pgx.Row) (Game, error) {
	var g Game
	err := row.Scan(&g.ID, &g.Code, &g.Name, &g.Active, &g.CreatedAt)
	if postgres.NoRows(err) {
		return g, fault.Missing("game")
	}
	if _, dup := postgres.UniqueViolation(err); dup {
		return g, fault.New(fault.Conflict, "GAME_CODE_TAKEN", "game code already exists")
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

// ActiveByCode trả game đang bật theo code.
func (s *Service) ActiveByCode(ctx context.Context, code string) (Game, error) {
	return scan(s.db.Q(ctx).QueryRow(ctx, `SELECT `+columns+` FROM games WHERE code=$1 AND active`, code))
}

// Create thêm game.
func (s *Service) Create(ctx context.Context, code, name string) (Game, error) {
	code = strings.TrimSpace(code)
	if !codePattern.MatchString(code) {
		return Game{}, fault.Validation("code", "code must be 1-64 characters of letters, digits, '.', '_' or '-'")
	}
	name, err := checkName(name)
	if err != nil {
		return Game{}, err
	}
	return scan(s.db.Q(ctx).QueryRow(ctx, `INSERT INTO games (code, name) VALUES ($1,$2) RETURNING `+columns, code, name))
}

// Update đổi tên hoặc bật/tắt; code không đổi được.
func (s *Service) Update(ctx context.Context, id string, name *string, active *bool) (Game, error) {
	if name != nil {
		v, err := checkName(*name)
		if err != nil {
			return Game{}, err
		}
		name = &v
	}
	return scan(s.db.Q(ctx).QueryRow(ctx,
		`UPDATE games SET name=COALESCE($2,name), active=COALESCE($3,active) WHERE id=$1 RETURNING `+columns,
		id, name, active))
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
			Code string `json:"code"`
			Name string `json:"name"`
		}
		err := httpx.Decode(r, &req)
		var g Game
		if err == nil {
			g, err = s.Create(r.Context(), req.Code, req.Name)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		audit.Record(r.Context(), "game.create", "game", g.ID, map[string]any{"code": g.Code})
		httpx.Created(w, g)
	}))
	mux.HandleFunc("PATCH /api/admin/games/{id}", guard.Write(func(w http.ResponseWriter, r *http.Request) {
		id, err := httpx.ID(r, "id")
		var req struct {
			Name   *string `json:"name"`
			Active *bool   `json:"active"`
		}
		if err == nil {
			err = httpx.Decode(r, &req)
		}
		var g Game
		if err == nil {
			g, err = s.Update(r.Context(), id, req.Name, req.Active)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		audit.Record(r.Context(), "game.update", "game", g.ID, map[string]any{"name": g.Name, "active": g.Active})
		httpx.OK(w, g)
	}))
}
