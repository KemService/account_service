// Package servicekey quản lý SECRET_KEY của các dịch vụ gọi API nội bộ.
package servicekey

import (
	"context"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
	"github.com/KemService/account_service/internal/platform/postgres"
	"github.com/KemService/account_service/internal/platform/security"
)

// Key là một SECRET_KEY. Giá trị key không lưu, chỉ trả một lần lúc tạo.
type Key struct {
	ID          string    `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Active      bool      `json:"active"`
	CreatedAt   time.Time `json:"created_at"`
}

const columns = `id, name, description, active, created_at`

// Filter lọc danh sách key; trường rỗng hoặc nil là không lọc.
type Filter struct {
	Name        string // chuỗi con của tên
	Description string // chuỗi con của mô tả
	Active      *bool
	From, To    *time.Time // khoảng ngày tạo [From, To)
}

// Guard chỉ cho admin có quyền quản lý key đi qua.
type Guard interface {
	ManageKeys(http.HandlerFunc) http.HandlerFunc
}

// Service là nghiệp vụ SECRET_KEY.
type Service struct{ db *postgres.DB }

// NewService tạo Service.
func NewService(db *postgres.DB) *Service { return &Service{db} }

func scan(row pgx.Row) (Key, error) {
	var k Key
	err := row.Scan(&k.ID, &k.Name, &k.Description, &k.Active, &k.CreatedAt)
	if postgres.NoRows(err) {
		return k, fault.Missing("service key")
	}
	return k, err
}

func checkName(name string) (string, error) {
	name = strings.TrimSpace(name)
	if n := utf8.RuneCountInString(name); n < 1 || n > 128 {
		return "", fault.Validation("name", "name must be 1-128 characters")
	}
	return name, nil
}

func checkDescription(description string) (string, error) {
	description = strings.TrimSpace(description)
	if utf8.RuneCountInString(description) > 512 {
		return "", fault.Validation("description", "description must be at most 512 characters")
	}
	return description, nil
}

// List trả key khớp bộ lọc, mới nhất trước.
func (s *Service) List(ctx context.Context, f Filter, page httpx.Page) ([]Key, int, error) {
	const where = ` FROM service_keys WHERE name ILIKE $1 AND description ILIKE $2
		AND ($3::boolean IS NULL OR active = $3)
		AND ($4::timestamptz IS NULL OR created_at >= $4)
		AND ($5::timestamptz IS NULL OR created_at < $5)`
	args := []any{postgres.Contains(strings.TrimSpace(f.Name)), postgres.Contains(strings.TrimSpace(f.Description)),
		f.Active, f.From, f.To}
	var total int
	if err := s.db.Q(ctx).QueryRow(ctx, `SELECT count(*)`+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.Q(ctx).Query(ctx, `SELECT `+columns+where+` ORDER BY created_at DESC, id LIMIT $6 OFFSET $7`,
		append(args, page.Size, page.Offset())...)
	if err != nil {
		return nil, 0, err
	}
	items, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Key, error) { return scan(r) })
	return items, total, err
}

// Create sinh key mới; secret chỉ có ở kết quả này.
func (s *Service) Create(ctx context.Context, name, description string) (Key, string, error) {
	name, err := checkName(name)
	if err != nil {
		return Key{}, "", err
	}
	description, err = checkDescription(description)
	if err != nil {
		return Key{}, "", err
	}
	secret, err := security.NewToken()
	if err != nil {
		return Key{}, "", err
	}
	k, err := scan(s.db.Q(ctx).QueryRow(ctx,
		`INSERT INTO service_keys (name, description, key_hash) VALUES ($1,$2,$3) RETURNING `+columns,
		name, description, security.HashToken(secret)))
	return k, secret, err
}

// Update đổi tên, mô tả hoặc bật/tắt; nil là giữ nguyên.
func (s *Service) Update(ctx context.Context, id string, name, description *string, active *bool) (Key, error) {
	if name != nil {
		v, err := checkName(*name)
		if err != nil {
			return Key{}, err
		}
		name = &v
	}
	if description != nil {
		v, err := checkDescription(*description)
		if err != nil {
			return Key{}, err
		}
		description = &v
	}
	return scan(s.db.Q(ctx).QueryRow(ctx,
		`UPDATE service_keys SET name=COALESCE($2,name), description=COALESCE($3,description),
		 active=COALESCE($4,active) WHERE id=$1 RETURNING `+columns, id, name, description, active))
}

// Delete xóa key và trả bản đã xóa.
func (s *Service) Delete(ctx context.Context, id string) (Key, error) {
	return scan(s.db.Q(ctx).QueryRow(ctx, `DELETE FROM service_keys WHERE id=$1 RETURNING `+columns, id))
}

// Check cho biết secret có phải của một key đang bật.
func (s *Service) Check(ctx context.Context, secret string) (bool, error) {
	if secret == "" {
		return false, nil
	}
	var ok bool
	err := s.db.Q(ctx).QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM service_keys WHERE key_hash=$1 AND active)`,
		security.HashToken(secret)).Scan(&ok)
	return ok, err
}

// Guard chỉ cho request mang SECRET_KEY đang bật đi qua.
func (s *Service) Guard(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		valid, err := s.Check(r.Context(), httpx.Bearer(r))
		if err == nil && !valid {
			err = fault.New(fault.Unauthorized, fault.CodeUnauthorized, "invalid service token")
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		next(w, r)
	}
}

func filterFrom(r *http.Request) (Filter, error) {
	q := r.URL.Query()
	f := Filter{Name: q.Get("name"), Description: q.Get("description")}
	switch status := q.Get("status"); status {
	case "":
	case "active", "disabled":
		active := status == "active"
		f.Active = &active
	default:
		return f, fault.Validation("status", "status must be active or disabled")
	}
	var err error
	if f.From, err = httpx.QueryTime(r, "from"); err != nil {
		return f, err
	}
	f.To, err = httpx.QueryTime(r, "to")
	return f, err
}

// RegisterAdmin gắn route quản lý key.
func (s *Service) RegisterAdmin(mux *http.ServeMux, guard Guard, audit httpx.Auditor) {
	record := func(ctx context.Context, action string, k Key) {
		audit.Record(ctx, action, "service_key", k.ID, map[string]any{"name": k.Name, "active": k.Active})
	}
	mux.HandleFunc("GET /api/admin/service-keys", guard.ManageKeys(func(w http.ResponseWriter, r *http.Request) {
		page := httpx.ParsePage(r)
		filter, err := filterFrom(r)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		items, total, err := s.List(r.Context(), filter, page)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, httpx.List[Key]{Items: items, Total: total, Page: page})
	}))
	mux.HandleFunc("POST /api/admin/service-keys", guard.ManageKeys(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Name        string `json:"name"`
			Description string `json:"description"`
		}
		err := httpx.Decode(r, &req)
		var k Key
		var secret string
		if err == nil {
			k, secret, err = s.Create(r.Context(), req.Name, req.Description)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		record(r.Context(), "service_key.create", k)
		w.Header().Set("Cache-Control", "no-store")
		httpx.Created(w, struct {
			Key
			SecretKey string `json:"secret_key"`
		}{k, secret})
	}))
	mux.HandleFunc("PATCH /api/admin/service-keys/{id}", guard.ManageKeys(func(w http.ResponseWriter, r *http.Request) {
		id, err := httpx.ID(r, "id")
		var req struct {
			Name        *string `json:"name"`
			Description *string `json:"description"`
			Active      *bool   `json:"active"`
		}
		if err == nil {
			err = httpx.Decode(r, &req)
		}
		var k Key
		if err == nil {
			k, err = s.Update(r.Context(), id, req.Name, req.Description, req.Active)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		record(r.Context(), "service_key.update", k)
		httpx.OK(w, k)
	}))
	mux.HandleFunc("DELETE /api/admin/service-keys/{id}", guard.ManageKeys(func(w http.ResponseWriter, r *http.Request) {
		id, err := httpx.ID(r, "id")
		var k Key
		if err == nil {
			k, err = s.Delete(r.Context(), id)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		record(r.Context(), "service_key.delete", k)
		httpx.OK(w, nil)
	}))
}
