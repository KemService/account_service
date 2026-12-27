package verify

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
)

// statusItem là một cặp người chơi và phiên nhận từ authenticate.
type statusItem struct {
	UserID    string `json:"user_id"`
	SessionID string `json:"session_id"`
}

// statusResult là kết quả của một phần tử, kèm lại cặp đã gửi.
type statusResult struct {
	statusItem
	httpx.Envelope
}

// signedIn kiểm tra người chơi còn hoạt động và phiên còn đăng nhập.
func (s *Service) signedIn(ctx context.Context, item statusItem) (Result, error) {
	userID := strings.ToLower(item.UserID)
	if !httpx.IsUUID(userID) {
		return Result{}, fault.Missing("player")
	}
	if err := s.Players.LockActive(ctx, userID); err != nil {
		return Result{}, withoutData(err)
	}
	sessionID := strings.ToLower(item.SessionID)
	if err := s.Sessions.CheckSession(ctx, userID, sessionID); err != nil {
		return Result{}, sessionError(err)
	}
	return Result{UserID: userID, SessionID: sessionID}, nil
}

// Status kiểm tra người chơi, phiên, game và lệnh cấm theo đúng thứ tự đó.
func (s *Service) Status(ctx context.Context, item statusItem, gameCode string, readData bool) (Result, error) {
	res, err := s.signedIn(ctx, item)
	if err != nil {
		return Result{}, err
	}
	g, err := s.Games.ActiveByCode(ctx, gameCode)
	if err != nil {
		return Result{}, err
	}
	res, err = s.allow(ctx, res, g.ID)
	if err != nil {
		return Result{}, err
	}
	return s.withData(ctx, res, g.ID, readData)
}

// statusBatch kiểm tra nhiều phiên cho một game, mỗi phần tử một kết quả.
func (s *Service) statusBatch(r *http.Request, gameID string, raw []json.RawMessage, readData bool) []statusResult {
	items := make([]statusItem, len(raw))
	invalid := make([]bool, len(raw))
	for i := range raw {
		invalid[i] = json.Unmarshal(raw[i], &items[i]) != nil || items[i].SessionID == ""
	}
	seen := make(map[statusItem]bool, len(raw))
	envelopes := httpx.Batch(r, len(raw), func(i int) (any, error) {
		if invalid[i] {
			return nil, fault.New(fault.Invalid, fault.CodeInvalidRequest, "item must be an object with user_id and session_id")
		}
		key := statusItem{strings.ToLower(items[i].UserID), strings.ToLower(items[i].SessionID)}
		if seen[key] {
			return nil, fault.Validation("session_id", "session_id is repeated in this request")
		}
		seen[key] = true
		res, err := s.signedIn(r.Context(), items[i])
		if err != nil {
			return nil, err
		}
		res, err = s.allow(r.Context(), res, gameID)
		if err != nil {
			return nil, err
		}
		res, err = s.withData(r.Context(), res, gameID, readData)
		if err != nil {
			return nil, err
		}
		return res, nil
	})
	results := make([]statusResult, len(raw))
	for i, envelope := range envelopes {
		results[i] = statusResult{statusItem: items[i], Envelope: envelope}
	}
	return results
}

// registerStatus gắn route kiểm tra lại người chơi đã xác thực mà không cần access token.
func (s *Service) registerStatus(mux *http.ServeMux, guard func(http.HandlerFunc) http.HandlerFunc) {
	mux.HandleFunc("GET /internal/users/{user_id}/status/{game_code}", guard(func(w http.ResponseWriter, r *http.Request) {
		item := statusItem{UserID: r.PathValue("user_id"), SessionID: r.URL.Query().Get("session_id")}
		if item.SessionID == "" {
			httpx.Error(w, r, fault.New(fault.Invalid, fault.CodeInvalidRequest, "session_id is required"))
			return
		}
		// Tùy chọn, mặc định false.
		var readData bool
		if raw := r.URL.Query().Get("read_user_data"); raw != "" {
			var err error
			if readData, err = strconv.ParseBool(raw); err != nil {
				httpx.Error(w, r, fault.New(fault.Invalid, fault.CodeInvalidRequest, "read_user_data must be true or false"))
				return
			}
		}
		res, err := s.Status(r.Context(), item, r.PathValue("game_code"), readData)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, res)
	}))
	mux.HandleFunc("POST /internal/status/{game_code}", guard(func(w http.ResponseWriter, r *http.Request) {
		g, err := s.Games.ActiveByCode(r.Context(), r.PathValue("game_code"))
		var req struct {
			// Từng phần tử giải mã riêng để một phần tử sai kiểu không làm hỏng cả request.
			Items []json.RawMessage `json:"items"`
			// Tùy chọn, áp dụng cho mọi phần tử.
			ReadUserData bool `json:"read_user_data"`
		}
		if err == nil {
			err = httpx.Decode(r, &req)
		}
		if err == nil && len(req.Items) == 0 {
			err = fault.New(fault.Invalid, fault.CodeInvalidRequest, "items is required")
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, s.statusBatch(r, g.ID, req.Items, req.ReadUserData))
	}))
}
