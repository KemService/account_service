// Package settings quản lý cấu hình đổi được lúc đang chạy từ trang Admin.
package settings

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
	"github.com/KemService/account_service/internal/platform/postgres"
)

const maxArchiveDays = 3650

const columns = `guest_login_enabled, account_archive_days, updated_at`

// Settings là cấu hình của dịch vụ lưu trong DB.
type Settings struct {
	GuestLoginEnabled bool `json:"guest_login_enabled"`
	// AccountArchiveDays là số ngày tối thiểu giữ tài khoản lưu trữ trước khi được xóa hẳn.
	AccountArchiveDays int       `json:"account_archive_days"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// Change là phần cần đổi; trường nil giữ nguyên.
type Change struct {
	GuestLoginEnabled  *bool `json:"guest_login_enabled"`
	AccountArchiveDays *int  `json:"account_archive_days"`
}

// Service đọc và sửa cấu hình.
type Service struct{ db *postgres.DB }

// NewService tạo Service.
func NewService(db *postgres.DB) *Service { return &Service{db} }

func (s *Service) read(ctx context.Context, query string, args ...any) (Settings, error) {
	var v Settings
	if err := s.db.Q(ctx).QueryRow(ctx, query, args...).Scan(&v.GuestLoginEnabled, &v.AccountArchiveDays, &v.UpdatedAt); err != nil {
		return v, fmt.Errorf("read settings: %w", err)
	}
	return v, nil
}

// Get trả cấu hình hiện tại.
func (s *Service) Get(ctx context.Context) (Settings, error) {
	return s.read(ctx, `SELECT `+columns+` FROM app_settings`)
}

// GuestLoginEnabled cho biết có cho tạo tài khoản khách mới không.
func (s *Service) GuestLoginEnabled(ctx context.Context) (bool, error) {
	v, err := s.Get(ctx)
	return v.GuestLoginEnabled, err
}

// ArchiveRetention là thời gian lưu trữ tối thiểu trước khi admin được xóa hẳn tài khoản.
func (s *Service) ArchiveRetention(ctx context.Context) (time.Duration, error) {
	v, err := s.Get(ctx)
	return time.Duration(v.AccountArchiveDays) * 24 * time.Hour, err
}

// Update đổi cấu hình và trả giá trị trước và sau khi đổi.
func (s *Service) Update(ctx context.Context, c Change) (before, after Settings, err error) {
	if d := c.AccountArchiveDays; d != nil && (*d < 1 || *d > maxArchiveDays) {
		return before, after, fault.Validation("account_archive_days",
			fmt.Sprintf("account_archive_days must be between 1 and %d", maxArchiveDays))
	}
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		// Khóa dòng để giá trị cũ trong nhật ký đúng khi hai người cùng sửa.
		if before, err = s.read(ctx, `SELECT `+columns+` FROM app_settings FOR UPDATE`); err != nil {
			return err
		}
		after, err = s.read(ctx, `UPDATE app_settings SET guest_login_enabled=COALESCE($1,guest_login_enabled),
			account_archive_days=COALESCE($2,account_archive_days), updated_at=now() RETURNING `+columns,
			c.GuestLoginEnabled, c.AccountArchiveDays)
		return err
	})
	return before, after, err
}

// Guard chỉ cho admin có quyền quản lý key đi qua.
type Guard interface {
	ManageKeys(http.HandlerFunc) http.HandlerFunc
}

// RegisterAdmin gắn route xem và sửa cấu hình.
func (s *Service) RegisterAdmin(mux *http.ServeMux, guard Guard, audit httpx.Auditor) {
	mux.HandleFunc("GET /api/admin/config", guard.ManageKeys(func(w http.ResponseWriter, r *http.Request) {
		v, err := s.Get(r.Context())
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, v)
	}))
	mux.HandleFunc("PUT /api/admin/config", guard.ManageKeys(func(w http.ResponseWriter, r *http.Request) {
		var req Change
		err := httpx.Decode(r, &req)
		var before, after Settings
		if err == nil {
			before, after, err = s.Update(r.Context(), req)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		audit.Record(r.Context(), "config.update", "config", "", map[string]any{"before": before, "after": after})
		httpx.OK(w, after)
	}))
}
