// Package audit ghi và đọc nhật ký thao tác.
package audit

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/KemService/account_service/internal/platform/httpx"
	"github.com/KemService/account_service/internal/platform/postgres"
)

// Entry là một dòng nhật ký.
type Entry struct {
	ID         int64           `json:"id"`
	ActorName  string          `json:"actor_name"`
	Action     string          `json:"action"`
	TargetType string          `json:"target_type"`
	TargetID   string          `json:"target_id"`
	Details    json.RawMessage `json:"details"`
	IP         string          `json:"ip"`
	CreatedAt  time.Time       `json:"created_at"`
}

// Service ghi nhật ký.
type Service struct{ db *postgres.DB }

// NewService tạo Service.
func NewService(db *postgres.DB) *Service { return &Service{db} }

// Record ghi một thao tác; lỗi chỉ được log để không làm hỏng thao tác đã xong.
func (s *Service) Record(ctx context.Context, action, targetType, targetID string, details any) {
	data := json.RawMessage(`{}`)
	if details != nil {
		if b, err := json.Marshal(details); err == nil {
			data = b
		}
	}
	actor := httpx.ActorFrom(ctx)
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 3*time.Second)
	defer cancel()
	_, err := s.db.Q(ctx).Exec(ctx,
		`INSERT INTO audit_logs (actor_id, actor_name, action, target_type, target_id, details, ip) VALUES ($1,$2,$3,$4,$5,$6,$7)`,
		actor.ID, actor.Name, action, targetType, targetID, data, httpx.ClientFrom(ctx).IP)
	if err != nil {
		slog.Error("write audit log failed", "action", action, "error", err.Error())
	}
}

// List trả nhật ký mới nhất trước.
func (s *Service) List(ctx context.Context, page httpx.Page) ([]Entry, int, error) {
	var total int
	if err := s.db.Q(ctx).QueryRow(ctx, `SELECT count(*) FROM audit_logs`).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := s.db.Q(ctx).Query(ctx,
		`SELECT id, actor_name, action, target_type, target_id, details, ip, created_at FROM audit_logs
		 ORDER BY id DESC LIMIT $1 OFFSET $2`, page.Size, page.Offset())
	if err != nil {
		return nil, 0, err
	}
	items, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (Entry, error) {
		var e Entry
		err := r.Scan(&e.ID, &e.ActorName, &e.Action, &e.TargetType, &e.TargetID, &e.Details, &e.IP, &e.CreatedAt)
		return e, err
	})
	return items, total, err
}

// RegisterAdmin gắn route xem nhật ký.
func (s *Service) RegisterAdmin(mux *http.ServeMux, guard httpx.Guard) {
	mux.HandleFunc("GET /api/admin/audit-logs", guard.Read(func(w http.ResponseWriter, r *http.Request) {
		page := httpx.ParsePage(r)
		items, total, err := s.List(r.Context(), page)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, httpx.List[Entry]{Items: items, Total: total, Page: page})
	}))
}
