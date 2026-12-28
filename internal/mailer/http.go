package mailer

import (
	"net/http"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
	"github.com/KemService/account_service/internal/platform/validate"
)

// Guard chỉ cho admin có quyền quản lý key đi qua.
type Guard interface {
	ManageKeys(http.HandlerFunc) http.HandlerFunc
}

// RegisterAdmin gắn route xem, sửa và gửi thử cấu hình SMTP.
func (s *Service) RegisterAdmin(mux *http.ServeMux, guard Guard, audit httpx.Auditor) {
	mux.HandleFunc("GET /api/admin/smtp", guard.ManageKeys(func(w http.ResponseWriter, r *http.Request) {
		v, err := s.Get(r.Context())
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, v)
	}))
	mux.HandleFunc("PUT /api/admin/smtp", guard.ManageKeys(func(w http.ResponseWriter, r *http.Request) {
		var req Change
		err := httpx.Decode(r, &req)
		var v Settings
		if err == nil {
			v, err = s.Save(r.Context(), req)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		audit.Record(r.Context(), "smtp.update", "smtp", "", map[string]any{
			"enabled": v.Enabled, "host": v.Host, "port": v.Port, "security": v.Security,
			"username": v.Username, "from_address": v.FromAddress, "password_changed": req.Password != nil})
		httpx.OK(w, v)
	}))
	// Gửi thử bằng cấu hình đã lưu, kể cả khi đang tắt, và cho admin biết lỗi cụ thể.
	mux.HandleFunc("POST /api/admin/smtp/test", guard.ManageKeys(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			To string `json:"to"`
		}
		err := httpx.Decode(r, &req)
		var to string
		if err == nil {
			to, err = validate.Email(req.To, true)
		}
		var v Settings
		if err == nil {
			v, err = s.Get(r.Context())
		}
		if err == nil && (v.Host == "" || v.FromAddress == "") {
			err = fault.Validation("to", "save a host and a sender address first")
		}
		if err == nil {
			if sendErr := s.deliver(r.Context(), v, to, "Test email", "Your email settings work."); sendErr != nil {
				err = fault.New(fault.Unavailable, fault.CodeServiceUnavailable, "could not send: "+sendErr.Error())
			}
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		audit.Record(r.Context(), "smtp.test", "smtp", "", nil)
		httpx.OK(w, nil)
	}))
}
