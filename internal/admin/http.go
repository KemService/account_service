package admin

import (
	"net/http"
	"strings"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
)

// reply trả data hoặc lỗi.
func reply(w http.ResponseWriter, r *http.Request, data any, err error) {
	if err != nil {
		httpx.Error(w, r, err)
		return
	}
	httpx.OK(w, data)
}

// Register gắn route đăng nhập, tài khoản của tôi và quản lý admin.
func (s *Service) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/admin/auth/register", func(w http.ResponseWriter, r *http.Request) {
		var req Registration
		err := httpx.Decode(r, &req)
		var u User
		var t string
		if err == nil {
			u, t, err = s.SignUp(r.Context(), req)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		s.setCookie(w, t, int(s.opts.SessionTTL.Seconds()))
		httpx.Created(w, u)
	})
	mux.HandleFunc("POST /api/admin/auth/login", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		err := httpx.Decode(r, &req)
		var u User
		var t string
		if err == nil {
			u, t, err = s.Login(r.Context(), req.Username, req.Password)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		s.setCookie(w, t, int(s.opts.SessionTTL.Seconds()))
		httpx.OK(w, u)
	})
	mux.HandleFunc("POST /api/admin/auth/logout", s.signedIn(func(w http.ResponseWriter, r *http.Request) {
		a := httpx.ActorFrom(r.Context())
		if err := s.store.deleteSession(r.Context(), a.ID, a.SessionID); err != nil {
			httpx.Error(w, r, err)
			return
		}
		s.audit.Record(r.Context(), "admin.logout", "admin", a.ID, nil)
		s.setCookie(w, "", -1)
		httpx.OK(w, nil)
	}))
	mux.HandleFunc("GET /api/admin/auth/me", s.signedIn(func(w http.ResponseWriter, r *http.Request) {
		httpx.OK(w, userFrom(r.Context()))
	}))
	mux.HandleFunc("PATCH /api/admin/auth/profile", s.signedIn(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			DisplayName string `json:"display_name"`
			Email       string `json:"email"`
		}
		err := httpx.Decode(r, &req)
		var u User
		if err == nil {
			u, err = s.UpdateProfile(r.Context(), httpx.ActorFrom(r.Context()).ID, req.DisplayName, req.Email)
		}
		reply(w, r, u, err)
	}))
	mux.HandleFunc("POST /api/admin/auth/password", s.signedIn(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			CurrentPassword string `json:"current_password"`
			NewPassword     string `json:"new_password"`
		}
		a := httpx.ActorFrom(r.Context())
		err := httpx.Decode(r, &req)
		if err == nil {
			err = s.ChangePassword(r.Context(), a.ID, a.SessionID, req.CurrentPassword, req.NewPassword)
		}
		reply(w, r, nil, err)
	}))
	mux.HandleFunc("GET /api/admin/auth/sessions", s.signedIn(func(w http.ResponseWriter, r *http.Request) {
		a := httpx.ActorFrom(r.Context())
		list, err := s.Sessions(r.Context(), a.ID, a.SessionID)
		reply(w, r, list, err)
	}))
	mux.HandleFunc("DELETE /api/admin/auth/sessions/{id}", s.signedIn(func(w http.ResponseWriter, r *http.Request) {
		id, err := httpx.ID(r, "id")
		if err == nil {
			err = s.store.deleteSession(r.Context(), httpx.ActorFrom(r.Context()).ID, id)
		}
		reply(w, r, nil, err)
	}))
	mux.HandleFunc("DELETE /api/admin/auth/sessions", s.signedIn(func(w http.ResponseWriter, r *http.Request) {
		a := httpx.ActorFrom(r.Context())
		reply(w, r, nil, s.store.deleteExcept(r.Context(), a.ID, a.SessionID))
	}))

	mux.HandleFunc("GET /api/admin/admins", s.root(func(w http.ResponseWriter, r *http.Request) {
		page := httpx.ParsePage(r)
		q := r.URL.Query()
		filter := Filter{
			Status: q.Get("status"),
			User:   strings.TrimSpace(q.Get("user")),
			Email:  strings.TrimSpace(q.Get("email")),
			Role:   q.Get("role"),
		}
		items, total, err := s.List(r.Context(), filter, page)
		reply(w, r, httpx.List[User]{Items: items, Total: total, Page: page}, err)
	}))
	target := func(pattern string, fn func(*http.Request, string) (any, error)) {
		mux.HandleFunc(pattern, s.root(func(w http.ResponseWriter, r *http.Request) {
			id, err := httpx.ID(r, "id")
			var data any
			if err == nil {
				data, err = fn(r, id)
			}
			reply(w, r, data, err)
		}))
	}
	target("POST /api/admin/admins/{id}/approve", func(r *http.Request, id string) (any, error) {
		return s.Approve(r.Context(), id)
	})
	target("POST /api/admin/admins/{id}/reject", func(r *http.Request, id string) (any, error) {
		return nil, s.Reject(r.Context(), id)
	})
	target("POST /api/admin/admins/{id}/disable", func(r *http.Request, id string) (any, error) {
		return s.SetDisabled(r.Context(), id, true)
	})
	target("POST /api/admin/admins/{id}/enable", func(r *http.Request, id string) (any, error) {
		return s.SetDisabled(r.Context(), id, false)
	})
	target("PATCH /api/admin/admins/{id}/permissions", func(r *http.Request, id string) (any, error) {
		var req struct {
			CanWrite      *bool `json:"can_write"`
			CanManageKeys *bool `json:"can_manage_keys"`
		}
		if err := httpx.Decode(r, &req); err != nil {
			return nil, err
		}
		if req.CanWrite == nil && req.CanManageKeys == nil {
			return nil, fault.Validation("can_write", "can_write or can_manage_keys is required")
		}
		return s.SetPermissions(r.Context(), id, req.CanWrite, req.CanManageKeys)
	})
}
