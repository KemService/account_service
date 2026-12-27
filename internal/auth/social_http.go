package auth

import (
	"net/http"

	"github.com/KemService/account_service/internal/platform/httpx"
)

// registerSocial gắn route đăng nhập và liên kết mạng xã hội.
func (s *Service) registerSocial(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/auth/social", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Provider    string `json:"provider"`
			Token       string `json:"token"`
			DisplayName string `json:"display_name"`
		}
		err := httpx.Decode(r, &req)
		if err == nil {
			err = httpx.Required("provider", req.Provider)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		p, tokens, created, err := s.SocialLogin(r.Context(), req.Provider, req.Token, req.DisplayName)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		result := struct {
			loginResult
			Created bool `json:"created"`
		}{loginResult{p, tokens}, created}
		if created {
			httpx.Created(w, result)
			return
		}
		httpx.OK(w, result)
	})

	mux.HandleFunc("GET /api/v1/auth/identities", s.Guard(func(w http.ResponseWriter, r *http.Request) {
		identities, err := s.Identities(r.Context(), httpx.ActorFrom(r.Context()).ID)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, identities)
	}))

	mux.HandleFunc("PUT /api/v1/auth/identities", s.Guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Provider        string `json:"provider"`
			Token           string `json:"token"`
			CurrentPassword string `json:"current_password"`
		}
		err := httpx.Decode(r, &req)
		if err == nil {
			err = httpx.Required("provider", req.Provider)
		}
		if err == nil {
			err = s.Link(r.Context(), httpx.ActorFrom(r.Context()).ID, req.Provider, req.Token, req.CurrentPassword)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, nil)
	}))

	mux.HandleFunc("DELETE /api/v1/auth/identities", s.Guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Provider string `json:"provider"`
			// Tài khoản không có mật khẩu thì bỏ trống.
			CurrentPassword string `json:"current_password"`
		}
		err := httpx.Decode(r, &req)
		if err == nil {
			err = httpx.Required("provider", req.Provider)
		}
		if err == nil {
			err = s.Unlink(r.Context(), httpx.ActorFrom(r.Context()).ID, req.Provider, req.CurrentPassword)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, nil)
	}))
}
