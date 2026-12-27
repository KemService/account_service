package player

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
)

const maxBatchBody = httpx.MaxBatch * maxDataBody

// batchResult là kết quả của một người chơi.
type batchResult struct {
	UserID string `json:"user_id"`
	httpx.Envelope
}

type batchSaveItem struct {
	UserID string `json:"user_id"`
	saveDataBody
}

// runBatch chạy run cho từng người chơi, bỏ user_id sai hoặc lặp.
func runBatch(r *http.Request, userIDs []string, run func(i int, id string) (Snapshot, error)) []batchResult {
	seen := make(map[string]bool, len(userIDs))
	items := httpx.Batch(r, len(userIDs), func(i int) (any, error) {
		id := strings.ToLower(userIDs[i])
		switch {
		case !httpx.IsUUID(id):
			return nil, fault.Missing("player")
		case seen[id]:
			return nil, fault.Validation("user_id", "user_id is repeated in this request")
		}
		seen[id] = true
		data, err := run(i, id)
		if err != nil {
			// Lỗi kèm dữ liệu riêng (DATA_CONFLICT) nằm trong fault.Error.
			return nil, err
		}
		return data, nil
	})
	results := make([]batchResult, len(userIDs))
	for i, item := range items {
		results[i] = batchResult{UserID: userIDs[i], Envelope: item}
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
