package auth

import (
	"net/http"

	"github.com/KemService/account_service/internal/platform/httpx"
)

// registerEmail gắn route xác minh email và quên mật khẩu.
func (s *Service) registerEmail(mux *http.ServeMux) {
	reply := func(w http.ResponseWriter, r *http.Request, err error) {
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, nil)
	}
	mux.HandleFunc("POST /api/v1/me/email/verification", s.Guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			CurrentPassword string `json:"current_password"`
		}
		err := httpx.Decode(r, &req)
		if err == nil {
			err = s.RequestVerification(r.Context(), httpx.ActorFrom(r.Context()).ID, req.CurrentPassword)
		}
		reply(w, r, err)
	}))
	mux.HandleFunc("POST /api/v1/me/email/verify", s.Guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Code string `json:"code"`
		}
		err := httpx.Decode(r, &req)
		if err == nil {
			err = s.VerifyEmail(r.Context(), httpx.ActorFrom(r.Context()).ID, req.Code)
		}
		reply(w, r, err)
	}))
	mux.HandleFunc("POST /api/v1/auth/password/forgot", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Email string `json:"email"`
		}
		err := httpx.Decode(r, &req)
		if err == nil {
			err = s.ForgotPassword(r.Context(), req.Email)
		}
		reply(w, r, err)
	})
	mux.HandleFunc("POST /api/v1/auth/password/reset", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Email       string `json:"email"`
			Code        string `json:"code"`
			NewPassword string `json:"new_password"`
		}
		err := httpx.Decode(r, &req)
		if err == nil {
			err = s.ResetPassword(r.Context(), req.Email, req.Code, req.NewPassword)
		}
		reply(w, r, err)
	})
}
