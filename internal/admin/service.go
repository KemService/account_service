package admin

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
	"github.com/KemService/account_service/internal/platform/postgres"
	"github.com/KemService/account_service/internal/platform/ratelimit"
	"github.com/KemService/account_service/internal/platform/security"
	"github.com/KemService/account_service/internal/platform/validate"
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9._-]{3,64}$`)

// Options là cấu hình phiên admin.
type Options struct {
	SessionTTL   time.Duration
	CookieSecure bool
	MaxFailures  int
	Window       time.Duration
	IPPerMinute  int
}

// Service là nghiệp vụ tài khoản admin.
type Service struct {
	db        *postgres.DB
	store     store
	limiter   *ratelimit.Limiter
	audit     httpx.Auditor
	opts      Options
	dummyHash string
}

// NewService tạo Service.
func NewService(db *postgres.DB, limiter *ratelimit.Limiter, audit httpx.Auditor, opts Options) (*Service, error) {
	dummy, err := security.HashPassword("dummy-password-for-timing")
	if err != nil {
		return nil, err
	}
	return &Service{db: db, store: store{db}, limiter: limiter, audit: audit, opts: opts, dummyHash: dummy}, nil
}

// SeedRoot tạo tài khoản root khi chưa có admin nào; không ghi đè tài khoản đã có.
func (s *Service) SeedRoot(ctx context.Context, username, password string) error {
	n, err := s.store.count(ctx)
	if err != nil || n > 0 {
		return err
	}
	if !usernamePattern.MatchString(username) {
		return errors.New("ADMIN_INIT_USER is not a valid username")
	}
	if security.CheckNewPassword("password", password) != nil {
		return errors.New("ADMIN_INIT_PASSWORD must be 8-128 characters to create the root account")
	}
	hash, err := security.HashPassword(password)
	if err != nil {
		return err
	}
	if err := s.store.createRoot(ctx, username, hash); err != nil {
		return fmt.Errorf("create root account: %w", err)
	}
	return nil
}

func (s *Service) limitIP(ctx context.Context) error {
	if s.limiter.Hit("admin_ip:"+httpx.ClientFrom(ctx).IP, time.Minute) > s.opts.IPPerMinute {
		return errRateLimited
	}
	return nil
}

// open tạo phiên mới và trả token đặt vào cookie.
func (s *Service) open(ctx context.Context, adminID string) (string, error) {
	token, err := security.NewToken()
	if err != nil {
		return "", err
	}
	err = s.store.createSession(ctx, adminID, security.HashToken(token), time.Now().Add(s.opts.SessionTTL), httpx.ClientFrom(ctx))
	if err != nil {
		return "", err
	}
	return token, s.store.exec(ctx, `UPDATE admin_users SET last_login_at=now() WHERE id=$1`, adminID)
}

// Registration là dữ liệu đăng ký admin; mọi trường bắt buộc.
type Registration struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	DisplayName string `json:"display_name"`
	Email       string `json:"email"`
}

// SignUp tạo tài khoản chờ duyệt và đăng nhập.
func (s *Service) SignUp(ctx context.Context, r Registration) (User, string, error) {
	if err := s.limitIP(ctx); err != nil {
		return User{}, "", err
	}
	r.Username = strings.TrimSpace(r.Username)
	if !usernamePattern.MatchString(r.Username) {
		return User{}, "", fault.Validation("username", "username must be 3-64 characters of letters, digits, '.', '_' or '-'")
	}
	if err := security.CheckNewPassword("password", r.Password); err != nil {
		return User{}, "", err
	}
	name, err := validate.DisplayName(r.DisplayName, true)
	if err != nil {
		return User{}, "", err
	}
	email, err := validate.Email(r.Email, true)
	if err != nil {
		return User{}, "", err
	}
	hash, err := security.HashPassword(r.Password)
	if err != nil {
		return User{}, "", err
	}
	u, err := s.store.createPending(ctx, r.Username, hash, name, email)
	if err != nil {
		return User{}, "", err
	}
	token, err := s.open(ctx, u.ID)
	if err != nil {
		return User{}, "", err
	}
	s.audit.Record(httpx.WithActor(ctx, httpx.Actor{ID: u.ID, Name: u.Username}), "admin.register", "admin", u.ID, nil)
	return u, token, nil
}

// Login kiểm tra mật khẩu. Tài khoản pending đăng nhập được để xem trạng thái.
func (s *Service) Login(ctx context.Context, username, password string) (User, string, error) {
	if err := s.limitIP(ctx); err != nil {
		return User{}, "", err
	}
	username = strings.TrimSpace(username)
	key := "admin_login:" + strings.ToLower(username) + ":" + httpx.ClientFrom(ctx).IP
	// Tính lần thử trước khi kiểm tra để các request song song không cùng lọt qua ngưỡng.
	if s.limiter.Hit(key, s.opts.Window) > s.opts.MaxFailures {
		return User{}, "", errRateLimited
	}
	u, err := s.store.byUsername(ctx, username)
	var f *fault.Error
	if err != nil && !(errors.As(err, &f) && f.Kind == fault.NotFound) {
		return User{}, "", err
	}
	found, hash := err == nil, u.PasswordHash
	if !found {
		hash = s.dummyHash
	}
	match, err := security.VerifyPassword(password, hash)
	if err != nil {
		return User{}, "", err
	}
	if !found || !match {
		s.audit.Record(ctx, "admin.login_failed", "admin", u.ID, map[string]any{"username": username})
		return User{}, "", errCredentials
	}
	s.limiter.Reset(key)
	if u.Status == StatusDisabled {
		return User{}, "", fault.New(fault.Forbidden, fault.CodeAccountDisabled, "this account has been disabled")
	}
	token, err := s.open(ctx, u.ID)
	if err != nil {
		return User{}, "", err
	}
	s.audit.Record(httpx.WithActor(ctx, httpx.Actor{ID: u.ID, Name: u.Username}), "admin.login", "admin", u.ID, nil)
	return u, token, nil
}

// Authenticate trả tài khoản và id phiên của cookie; gia hạn phiên.
func (s *Service) Authenticate(ctx context.Context, token string) (User, string, error) {
	if token == "" {
		return User{}, "", errSignIn
	}
	sessionID, adminID, err := s.store.useSession(ctx, security.HashToken(token), time.Now().Add(s.opts.SessionTTL))
	if err != nil {
		return User{}, "", err
	}
	u, err := s.store.byID(ctx, adminID)
	if err != nil {
		return User{}, "", err
	}
	if u.Status == StatusDisabled {
		return User{}, "", errSignIn
	}
	return u, sessionID, nil
}

// UpdateProfile đổi tên và email của chính mình.
func (s *Service) UpdateProfile(ctx context.Context, id, displayName, email string) (User, error) {
	name, err := validate.DisplayName(displayName, true)
	if err != nil {
		return User{}, err
	}
	// Root được tạo không có email nên cho phép để trống.
	current, err := s.store.byID(ctx, id)
	if err != nil {
		return User{}, err
	}
	if email, err = validate.Email(email, !current.IsRoot); err != nil {
		return User{}, err
	}
	u, err := s.store.one(ctx, `UPDATE admin_users SET display_name=$2, email=$3 WHERE id=$1 RETURNING `+columns, id, name, email)
	if err != nil {
		return User{}, err
	}
	s.audit.Record(ctx, "admin.update_profile", "admin", id, nil)
	return u, nil
}

// ChangePassword đổi mật khẩu và đăng xuất mọi trình duyệt khác.
func (s *Service) ChangePassword(ctx context.Context, id, keepSession, current, next string) error {
	if err := security.CheckNewPassword("new_password", next); err != nil {
		return err
	}
	key := "admin_password:" + id
	if s.limiter.Hit(key, s.opts.Window) > s.opts.MaxFailures {
		return errRateLimited
	}
	u, err := s.store.byID(ctx, id)
	if err != nil {
		return err
	}
	if ok, err := security.VerifyPassword(current, u.PasswordHash); err != nil || !ok {
		return fault.Validation("current_password", "current password is incorrect")
	}
	s.limiter.Reset(key)
	hash, err := security.HashPassword(next)
	if err != nil {
		return err
	}
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.store.exec(ctx, `UPDATE admin_users SET password_hash=$2 WHERE id=$1`, id, hash); err != nil {
			return err
		}
		return s.store.deleteExcept(ctx, id, keepSession)
	})
	if err == nil {
		s.audit.Record(ctx, "admin.change_password", "admin", id, nil)
	}
	return err
}

// Sessions liệt kê trình duyệt đang đăng nhập.
func (s *Service) Sessions(ctx context.Context, adminID, current string) ([]Session, error) {
	list, err := s.store.sessions(ctx, adminID)
	for i := range list {
		list[i].Current = list[i].ID == current
	}
	return list, err
}

// List trả tài khoản khớp bộ lọc.
func (s *Service) List(ctx context.Context, f Filter, page httpx.Page) ([]User, int, error) {
	switch f.Status {
	case "", StatusPending, StatusActive, StatusDisabled:
	default:
		return nil, 0, fault.Validation("status", "status must be pending, active or disabled")
	}
	switch f.Role {
	case "", RoleRoot, RoleEditor, RoleReadOnly:
	default:
		return nil, 0, fault.Validation("role", "role must be root, editor or readonly")
	}
	return s.store.list(ctx, f, page)
}

// change gọi apply rồi ghi nhật ký.
func (s *Service) change(ctx context.Context, id, action, sql string, args ...any) (User, error) {
	u, err := s.apply(ctx, id, sql, args...)
	if err != nil {
		return User{}, err
	}
	s.record(ctx, action, u)
	return u, nil
}

// apply chạy một câu UPDATE lên tài khoản không phải root, chỉ khi đúng trạng thái.
func (s *Service) apply(ctx context.Context, id, sql string, args ...any) (User, error) {
	if _, err := s.store.byID(ctx, id); err != nil {
		return User{}, err
	}
	u, err := s.store.one(ctx, sql+` AND id=$1 AND NOT is_root RETURNING `+columns, append([]any{id}, args...)...)
	var f *fault.Error
	if errors.As(err, &f) && f.Kind == fault.NotFound {
		return User{}, errTransition
	}
	if err != nil {
		return User{}, err
	}
	return u, nil
}

func (s *Service) record(ctx context.Context, action string, u User) {
	s.audit.Record(ctx, action, "admin", u.ID,
		map[string]any{"username": u.Username, "status": u.Status, "can_read": u.CanRead, "can_write": u.CanWrite,
			"can_manage_keys": u.CanManageKeys})
}

// Approve duyệt tài khoản chờ, cấp quyền đọc.
func (s *Service) Approve(ctx context.Context, id string) (User, error) {
	return s.change(ctx, id, "admin.approve", `UPDATE admin_users SET status='active', can_read=true WHERE status='pending'`)
}

// Reject xóa tài khoản chờ duyệt.
func (s *Service) Reject(ctx context.Context, id string) error {
	_, err := s.change(ctx, id, "admin.reject", `DELETE FROM admin_users WHERE status='pending'`)
	return err
}

// SetDisabled khóa hoặc mở tài khoản; khóa sẽ đăng xuất mọi phiên.
func (s *Service) SetDisabled(ctx context.Context, id string, disabled bool) (User, error) {
	if !disabled {
		return s.change(ctx, id, "admin.enable", `UPDATE admin_users SET status='active' WHERE status='disabled'`)
	}
	var u User
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		var err error
		if u, err = s.apply(ctx, id, `UPDATE admin_users SET status='disabled' WHERE status='active'`); err != nil {
			return err
		}
		return s.store.deleteExcept(ctx, id, "")
	})
	if err != nil {
		return User{}, err
	}
	// Ghi sau khi commit để nhật ký không nói tới thay đổi đã rollback.
	s.record(ctx, "admin.disable", u)
	return u, nil
}

// SetPermissions cấp hoặc thu quyền ghi và quyền quản lý key; nil là giữ nguyên.
// Quyền đọc luôn có với tài khoản đã duyệt.
func (s *Service) SetPermissions(ctx context.Context, id string, canWrite, canManageKeys *bool) (User, error) {
	return s.change(ctx, id, "admin.permissions",
		`UPDATE admin_users SET can_read=true, can_write=COALESCE($2,can_write),
		 can_manage_keys=COALESCE($3,can_manage_keys) WHERE status<>'pending'`, canWrite, canManageKeys)
}
