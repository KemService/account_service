// Package admin quản lý tài khoản quản trị, phiên và quyền.
package admin

import (
	"time"

	"github.com/KemService/account_service/internal/platform/fault"
)

// Trạng thái tài khoản admin. Từ chối đăng ký là xóa tài khoản.
const (
	StatusPending  = "pending"
	StatusActive   = "active"
	StatusDisabled = "disabled"
)

// User là tài khoản admin.
type User struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
	IsRoot      bool   `json:"is_root"`
	Status      string `json:"status"`
	CanRead     bool   `json:"can_read"`
	CanWrite    bool   `json:"can_write"`
	// CanManageKeys là quyền riêng cho SECRET_KEY, không đi kèm quyền ghi.
	CanManageKeys bool       `json:"can_manage_keys"`
	CreatedAt     time.Time  `json:"created_at"`
	LastLoginAt   *time.Time `json:"last_login_at"`
	PasswordHash  string     `json:"-"`
}

// Vai trò dùng để lọc, suy ra từ is_root và can_write.
const (
	RoleRoot     = "root"
	RoleEditor   = "editor"
	RoleReadOnly = "readonly"
)

// Filter lọc danh sách tài khoản admin; trường rỗng là không lọc.
type Filter struct {
	Status string
	User   string // chuỗi con của username hoặc tên
	Email  string // chuỗi con của email
	Role   string // RoleRoot, RoleEditor hoặc RoleReadOnly
}

// Session là một trình duyệt đang đăng nhập.
type Session struct {
	ID         string    `json:"id"`
	IP         string    `json:"ip"`
	UserAgent  string    `json:"user_agent"`
	CreatedAt  time.Time `json:"created_at"`
	LastUsedAt time.Time `json:"last_used_at"`
	ExpiresAt  time.Time `json:"expires_at"`
	Current    bool      `json:"current"`
}

var (
	errCredentials = fault.New(fault.Unauthorized, fault.CodeInvalidCredentials, "invalid username or password")
	errRateLimited = fault.New(fault.TooMany, fault.CodeRateLimited, "too many attempts, try again later")
	errSignIn      = fault.New(fault.Unauthorized, fault.CodeUnauthenticated, "authentication required")
	errTransition  = fault.New(fault.Conflict, fault.CodeInvalidStatusTransition, "operation is not allowed for this account")
)
