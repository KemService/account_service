package player

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/KemService/account_service/internal/game"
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
	const path = "/internal/users/data/batch"
	mux.HandleFunc("POST "+path+"/read", guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			GameCode string `json:"game_code"`
			// Từng phần tử giải mã riêng để một phần tử sai kiểu không làm hỏng cả request.
			UserIDs []json.RawMessage `json:"user_ids"`
		}
		var g game.Game
		err := httpx.Decode(r, &req)
		if err == nil {
			g, err = activeGame(r.Context(), games, req.GameCode)
		}
		if err == nil && len(req.UserIDs) == 0 {
			err = errNoUsers
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		ids := make([]string, len(req.UserIDs))
		for i, raw := range req.UserIDs {
			// Phần tử không phải chuỗi để rỗng và bị báo NOT_FOUND.
			if json.Unmarshal(raw, &ids[i]) != nil {
				ids[i] = ""
			}
		}
		httpx.OK(w, runBatch(r, ids, func(_ int, id string) (Snapshot, error) {
			return s.withActive(r.Context(), id, func(ctx context.Context) (Snapshot, error) {
				return s.UserData(ctx, id, g.ID)
			})
		}))
	}))
	mux.HandleFunc("PUT "+path, guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			GameCode string `json:"game_code"`
			// Từng phần tử giải mã riêng để một phần tử sai kiểu không làm hỏng cả request.
			Items []json.RawMessage `json:"items"`
		}
		var g game.Game
		err := httpx.DecodeLimit(r, &req, maxBatchBody)
		if err == nil {
			g, err = activeGame(r.Context(), games, req.GameCode)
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
