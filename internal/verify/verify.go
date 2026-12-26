// Package verify cung cấp API nội bộ xác thực người chơi cho các dịch vụ game.
package verify

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/KemService/account_service/internal/game"
	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
)

// Path là đường dẫn theo hợp đồng user_service của Matchmaking.
const Path = "/internal/users/authenticate"

// Sessions xác thực access token của người chơi.
type Sessions interface {
	Authenticate(ctx context.Context, accessToken string) (sessionID, playerID string, err error)
}

// Games tìm game đang bật.
type Games interface {
	ActiveByCode(ctx context.Context, code string) (game.Game, error)
}

// Bans kiểm tra lệnh cấm.
type Bans interface {
	CheckGame(ctx context.Context, playerID, gameID string) error
}

// Data đọc user_data theo game.
type Data interface {
	UserData(ctx context.Context, playerID, gameID string) (json.RawMessage, error)
}

// Keys kiểm tra SECRET_KEY của dịch vụ gọi đến.
type Keys interface {
	Check(ctx context.Context, key string) (bool, error)
}

// Service ghép các module để trả lời một lần xác thực.
type Service struct {
	Sessions Sessions
	Games    Games
	Bans     Bans
	Data     Data
	Keys     Keys
}

// Result là dữ liệu trả khi thành công.
type Result struct {
	UserID   string          `json:"user_id"`
	UserData json.RawMessage `json:"user_data"`
}

// Verify kiểm tra token, game và lệnh cấm theo đúng thứ tự đó.
func (s *Service) Verify(ctx context.Context, accessToken, gameCode string) (Result, error) {
	_, playerID, err := s.Sessions.Authenticate(ctx, accessToken)
	if err != nil {
		var f *fault.Error
		if errors.As(err, &f) && f.Kind == fault.Unauthorized {
			// Hợp đồng yêu cầu 403 cho token người chơi; 401 dành cho token dịch vụ.
			return Result{}, fault.New(fault.Forbidden, "INVALID_TOKEN", "Your session is invalid or expired. Please sign in again.")
		}
		return Result{}, err
	}
	g, err := s.Games.ActiveByCode(ctx, gameCode)
	if err != nil {
		var f *fault.Error
		if errors.As(err, &f) && f.Kind == fault.NotFound {
			return Result{}, fault.New(fault.Invalid, "INVALID_REQUEST", "unknown or inactive game_code")
		}
		return Result{}, err
	}
	if err := s.Bans.CheckGame(ctx, playerID, g.ID); err != nil {
		var f *fault.Error
		if errors.As(err, &f) {
			// Hợp đồng: lỗi phải có data = null.
			return Result{}, fault.New(f.Kind, f.Code, f.Message)
		}
		return Result{}, err
	}
	data, err := s.Data.UserData(ctx, playerID, g.ID)
	if err != nil {
		return Result{}, err
	}
	return Result{UserID: playerID, UserData: data}, nil
}

// Register gắn route nội bộ.
func (s *Service) Register(mux *http.ServeMux) {
	mux.HandleFunc("POST "+Path, func(w http.ResponseWriter, r *http.Request) {
		token := httpx.Bearer(r)
		valid, err := s.Keys.Check(r.Context(), token)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		if !valid {
			httpx.Error(w, r, fault.New(fault.Unauthorized, "UNAUTHORIZED", "invalid service token"))
			return
		}
		var req struct {
			AccessToken string `json:"access_token"`
			GameCode    string `json:"game_code"`
		}
		if err := httpx.Decode(r, &req); err != nil {
			httpx.Error(w, r, err)
			return
		}
		if req.AccessToken == "" || strings.TrimSpace(req.GameCode) == "" {
			httpx.Error(w, r, fault.New(fault.Invalid, "INVALID_REQUEST", "access_token and game_code are required"))
			return
		}
		res, err := s.Verify(r.Context(), req.AccessToken, strings.TrimSpace(req.GameCode))
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, res)
	})
}
