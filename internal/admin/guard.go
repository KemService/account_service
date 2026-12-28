package admin

import (
	"context"
	"net/http"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
)

const (
	cookieName = "account_admin_session"
	cookiePath = "/api/admin"
)

type userKey struct{}

func userFrom(ctx context.Context) User {
	u, _ := ctx.Value(userKey{}).(User)
	return u
}

func (s *Service) setCookie(w http.ResponseWriter, token string, maxAge int) {
	http.SetCookie(w, &http.Cookie{
		Name: cookieName, Value: token, Path: cookiePath, MaxAge: maxAge,
		HttpOnly: true, Secure: s.opts.CookieSecure, SameSite: http.SameSiteStrictMode,
	})
}

func token(r *http.Request) string {
	c, err := r.Cookie(cookieName)
	if err != nil {
		return ""
	}
	return c.Value
}

// signedIn yêu cầu phiên hợp lệ, kể cả tài khoản pending.
func (s *Service) signedIn(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		t := token(r)
		u, sessionID, err := s.Authenticate(r.Context(), t)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		s.setCookie(w, t, int(s.opts.SessionTTL.Seconds()))
		ctx := context.WithValue(r.Context(), userKey{}, u)
		ctx = httpx.WithActor(ctx, httpx.Actor{ID: u.ID, Name: u.Username, SessionID: sessionID})
		next(w, r.WithContext(ctx))
	}
}

func (s *Service) require(allowed func(User) bool, message string, next http.HandlerFunc) http.HandlerFunc {
	return s.signedIn(func(w http.ResponseWriter, r *http.Request) {
		u := userFrom(r.Context())
		if u.Status != StatusActive {
			httpx.Error(w, r, fault.New(fault.Forbidden, fault.CodePendingApproval, "your account is waiting for approval"))
			return
		}
		if !allowed(u) {
			httpx.Error(w, r, fault.New(fault.Forbidden, fault.CodeForbidden, message))
			return
		}
		next(w, r)
	})
}

// Read yêu cầu quyền đọc.
func (s *Service) Read(next http.HandlerFunc) http.HandlerFunc {
	return s.require(func(u User) bool { return u.CanRead }, "read permission required", next)
}

// Write yêu cầu quyền ghi.
func (s *Service) Write(next http.HandlerFunc) http.HandlerFunc {
	return s.require(func(u User) bool { return u.CanWrite }, "write permission required", next)
}

// ManageKeys yêu cầu quyền quản lý SECRET_KEY.
func (s *Service) ManageKeys(next http.HandlerFunc) http.HandlerFunc {
	return s.require(func(u User) bool { return u.CanManageKeys }, "service key permission required", next)
}

func (s *Service) root(next http.HandlerFunc) http.HandlerFunc {
	return s.require(func(u User) bool { return u.IsRoot }, "root permission required", next)
}

// CSRF từ chối request thay đổi dữ liệu thiếu header mà form chéo trang không đặt được.
func CSRF(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		safe := r.Method == http.MethodGet || r.Method == http.MethodHead || r.Method == http.MethodOptions
		if !safe && r.Header.Get("X-Requested-With") != "XMLHttpRequest" {
			httpx.Error(w, r, fault.New(fault.Forbidden, fault.CodeCSRFHeaderMissing, "missing X-Requested-With header"))
			return
		}
		next.ServeHTTP(w, r)
	})
}
