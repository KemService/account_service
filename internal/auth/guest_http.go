package auth

import (
	"net/http"

	"github.com/KemService/account_service/internal/platform/httpx"
)

// registerGuest gắn route đăng nhập khách.
func (s *Service) registerGuest(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/auth/guest", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			GuestToken  string `json:"guest_token"`
			DisplayName string `json:"display_name"`
		}
		// Tạo tài khoản mới được gọi không kèm body.
		var err error
		if r.ContentLength != 0 {
			err = httpx.Decode(r, &req)
		}
		var result GuestResult
		if err == nil {
			result, err = s.GuestLogin(r.Context(), req.GuestToken, req.DisplayName)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		if result.Created {
			httpx.Created(w, result)
			return
		}
		httpx.OK(w, result)
	})
}
