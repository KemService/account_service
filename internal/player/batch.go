package player

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
)

const (
	// maxBatchUsers là số người chơi được xử lý trong một lần đọc hay ghi nhiều; phần dư bị từ chối từng cái.
	maxBatchUsers = 20
	maxBatchBody  = maxBatchUsers * maxDataBody
)

// batchResult là kết quả của một người chơi; error_code rỗng là thành công.
type batchResult struct {
	UserID       string `json:"user_id"`
	ErrorCode    string `json:"error_code"`
	ErrorMessage string `json:"error_message"`
	Data         any    `json:"data"`
}

type batchSaveItem struct {
	UserID string `json:"user_id"`
	saveDataBody
}

// runBatch chạy run cho từng người chơi theo thứ tự; lỗi của một người không dừng những người khác.
func runBatch(r *http.Request, userIDs []string, run func(i int, id string) (Snapshot, error)) []batchResult {
	results := make([]batchResult, len(userIDs))
	seen := make(map[string]bool, len(userIDs))
	for i, raw := range userIDs {
		id := strings.ToLower(raw)
		var data Snapshot
		var err error
		switch {
		case i >= maxBatchUsers:
			err = fault.Validation("user_id", fmt.Sprintf("at most %d users per request", maxBatchUsers))
		case !httpx.IsUUID(id):
			err = fault.Missing("player")
		case seen[id]:
			err = fault.Validation("user_id", "user_id is repeated in this request")
		default:
			seen[id] = true
			data, err = run(i, id)
		}
		results[i] = batchResult{UserID: raw, Data: data}
		if err == nil {
			continue
		}
		var f *fault.Error
		if !errors.As(err, &f) {
			slog.Error("batch item failed", "method", r.Method, "path", r.URL.Path,
				"request_id", httpx.RequestID(r.Context()), "user_id", id, "error", err.Error())
			f = &fault.Error{Code: fault.CodeInternal, Message: "internal server error"}
		}
		results[i].ErrorCode, results[i].ErrorMessage, results[i].Data = f.Code, f.Message, f.Data
	}
	return results
}

var errNoUsers = fault.New(fault.Invalid, fault.CodeInvalidRequest, "at least one user is required")

// registerBatch gắn route đọc và ghi user_data của nhiều người chơi trong một game.
func (s *Service) registerBatch(mux *http.ServeMux, guard func(http.HandlerFunc) http.HandlerFunc, games Games) {
	const path = "/internal/data/{game_code}"
	mux.HandleFunc("GET "+path, guard(func(w http.ResponseWriter, r *http.Request) {
		g, err := games.ActiveByCode(r.Context(), r.PathValue("game_code"))
		query := r.URL.Query().Get("user_ids")
		if err == nil && query == "" {
			err = errNoUsers
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		ids := strings.Split(query, ",")
		httpx.OK(w, runBatch(r, ids, func(_ int, id string) (Snapshot, error) {
			return s.withActive(r.Context(), id, func(ctx context.Context) (Snapshot, error) {
				return s.UserData(ctx, id, g.ID)
			})
		}))
	}))
	mux.HandleFunc("PUT "+path, guard(func(w http.ResponseWriter, r *http.Request) {
		g, err := games.ActiveByCode(r.Context(), r.PathValue("game_code"))
		var req struct {
			// Từng phần tử giải mã riêng để một phần tử sai kiểu không làm hỏng cả request.
			Items []json.RawMessage `json:"items"`
		}
		if err == nil {
			err = httpx.DecodeLimit(r, &req, maxBatchBody)
		}
		if err == nil && len(req.Items) == 0 {
			err = errNoUsers
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		items := make([]batchSaveItem, len(req.Items))
		invalid := make([]bool, len(req.Items))
		ids := make([]string, len(req.Items))
		for i, raw := range req.Items {
			invalid[i] = json.Unmarshal(raw, &items[i]) != nil
			ids[i] = items[i].UserID
		}
		httpx.OK(w, runBatch(r, ids, func(i int, id string) (Snapshot, error) {
			if invalid[i] {
				return Snapshot{}, fault.New(fault.Invalid, fault.CodeInvalidRequest, "item must be an object with user_id, user_data and version")
			}
			return s.withActive(r.Context(), id, func(ctx context.Context) (Snapshot, error) {
				return s.SaveUserData(ctx, id, g.ID, items[i].UserData, items[i].Version, g.MaxUserDataKB)
			})
		}))
	}))
}
