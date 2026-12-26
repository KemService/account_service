// Package httpx chứa phần HTTP dùng chung: envelope, middleware, đọc request.
package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/KemService/account_service/internal/platform/fault"
)

// Envelope là khung phản hồi của mọi API.
type Envelope struct {
	Success bool   `json:"success"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

var statuses = map[fault.Kind]int{
	fault.Invalid:      http.StatusBadRequest,
	fault.Unauthorized: http.StatusUnauthorized,
	fault.Forbidden:    http.StatusForbidden,
	fault.NotFound:     http.StatusNotFound,
	fault.Conflict:     http.StatusConflict,
	fault.TooMany:      http.StatusTooManyRequests,
}

func write(w http.ResponseWriter, status int, body Envelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Warn("write response failed", "error", err.Error())
	}
}

// OK trả 200 kèm data.
func OK(w http.ResponseWriter, data any) {
	write(w, http.StatusOK, Envelope{Success: true, Code: "OK", Message: "OK", Data: data})
}

// Created trả 201 kèm data.
func Created(w http.ResponseWriter, data any) {
	write(w, http.StatusCreated, Envelope{Success: true, Code: "OK", Message: "Created", Data: data})
}

// Error trả lỗi nghiệp vụ; lỗi khác được ghi log và trả INTERNAL_ERROR.
func Error(w http.ResponseWriter, r *http.Request, err error) {
	var f *fault.Error
	if errors.As(err, &f) {
		write(w, statuses[f.Kind], Envelope{Code: f.Code, Message: f.Message, Data: f.Data})
		return
	}
	slog.Error("request failed", "method", r.Method, "path", r.URL.Path,
		"request_id", RequestID(r.Context()), "error", err.Error())
	write(w, http.StatusInternalServerError, Envelope{Code: "INTERNAL_ERROR", Message: "internal server error"})
}
