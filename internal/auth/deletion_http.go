package auth

import (
	"encoding/json"
	"errors"
	"html/template"
	"log/slog"
	"net/http"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
)

// maxSignedRequest là giới hạn body của yêu cầu từ Facebook.
const maxSignedRequest = 16 << 10

var deletionNotes = map[string]string{
	deletionCompleted: "Your data has been deleted.",
	deletionPending:   "Your account is locked and waiting to be permanently deleted.",
	deletionCancelled: "The account was restored, so its data was not deleted.",
}

var deletionPage = template.Must(template.New("deletion").Parse(`<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>Data deletion request</title></head>
<body><h1>Data deletion request</h1><p><strong>{{.Status}}</strong></p><p>{{.Note}}</p></body>
</html>
`))

// registerDeletion gắn route xóa tài khoản và xóa dữ liệu của Facebook.
func (s *Service) registerDeletion(mux *http.ServeMux) {
	// Dùng session thay vì Guard: người bị ban cũng được yêu cầu xóa dữ liệu.
	mux.HandleFunc("POST /api/v1/me/delete", s.session(func(w http.ResponseWriter, r *http.Request) {
		var req DeletionRequest
		err := httpx.Decode(r, &req)
		var result DeletionResult
		if err == nil {
			result, err = s.RequestDeletion(r.Context(), httpx.ActorFrom(r.Context()).ID, req)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, result)
	}))

	// Facebook quy định dạng phản hồi nên route này không dùng envelope khi thành công.
	mux.HandleFunc("POST /api/v1/auth/facebook/data-deletion", func(w http.ResponseWriter, r *http.Request) {
		r.Body = http.MaxBytesReader(w, r.Body, maxSignedRequest)
		code, err := s.FacebookDeletion(r.Context(), r.PostFormValue("signed_request"))
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		err = json.NewEncoder(w).Encode(map[string]string{
			"url": s.opts.PublicURL + "/data-deletion/" + code, "confirmation_code": code,
		})
		if err != nil {
			slog.Warn("write response failed", "error", err.Error())
		}
	})

	mux.HandleFunc("GET /data-deletion/{code}", func(w http.ResponseWriter, r *http.Request) {
		status, err := s.DeletionStatus(r.Context(), r.PathValue("code"))
		httpStatus, note := http.StatusOK, deletionNotes[status]
		var missing *fault.Error
		if errors.As(err, &missing) {
			httpStatus, status, note = http.StatusNotFound, "Not found", "Check the confirmation code and try again."
		} else if err != nil {
			httpx.Error(w, r, err)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(httpStatus)
		if err := deletionPage.Execute(w, map[string]string{"Status": status, "Note": note}); err != nil {
			slog.Warn("write response failed", "error", err.Error())
		}
	})
}
