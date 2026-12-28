package httpx

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/KemService/account_service/internal/platform/fault"
)

// RequestID trả mã request do middleware Base gắn.
func RequestID(ctx context.Context) string {
	id, _ := ctx.Value(requestIDKey).(string)
	return id
}

// Base gắn request id, thông tin thiết bị, bắt panic và đặt header an toàn.
func Base(next http.Handler, trustProxy bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		buf := make([]byte, 16)
		_, _ = rand.Read(buf) // crypto/rand.Read không trả lỗi.
		id := hex.EncodeToString(buf)
		w.Header().Set("X-Request-Id", id)
		w.Header().Set("X-Content-Type-Options", "nosniff")

		agent := strings.ToValidUTF8(r.UserAgent(), "")
		if len(agent) > 256 {
			agent = agent[:256]
			for !utf8.ValidString(agent) {
				agent = agent[:len(agent)-1]
			}
		}
		ctx := context.WithValue(r.Context(), requestIDKey, id)
		ctx = context.WithValue(ctx, clientKey, Client{IP: clientIP(r, trustProxy), UserAgent: agent})

		defer func() {
			if rec := recover(); rec != nil {
				if rec == http.ErrAbortHandler {
					panic(rec)
				}
				slog.Error("panic recovered", "path", r.URL.Path, "request_id", id, "panic", rec)
				write(w, http.StatusInternalServerError, Envelope{ErrorCode: fault.CodeInternal, ErrorMessage: "internal server error"})
			}
		}()
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// CORS cho phép trình duyệt của các origin đã cấu hình; "*" là mọi origin.
// API người chơi dùng Bearer token nên không bật credentials.
func CORS(next http.Handler, origins []string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if origin != "" && (slices.Contains(origins, "*") || slices.Contains(origins, origin)) {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Add("Vary", "Origin")
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type")
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// Health đăng ký /healthz; ping kiểm tra phụ thuộc.
func Health(mux *http.ServeMux, ping func(context.Context) error) {
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := ping(r.Context()); err != nil {
			write(w, http.StatusServiceUnavailable, Envelope{ErrorCode: fault.CodeServiceUnavailable, ErrorMessage: "database is not ready"})
			return
		}
		OK(w, map[string]string{"status": "ok"})
	})
}

// NotFound trả envelope 404 cho đường dẫn không tồn tại.
func NotFound(w http.ResponseWriter, _ *http.Request) {
	write(w, http.StatusNotFound, Envelope{ErrorCode: fault.CodeNotFound, ErrorMessage: "resource not found"})
}
