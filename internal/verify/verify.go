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
	"github.com/KemService/account_service/internal/player"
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

// Data đọc user_data và version theo game.
type Data interface {
	UserData(ctx context.Context, playerID, gameID string) (player.Snapshot, error)
}

// Service ghép các module để trả lời một lần xác thực.
type Service struct {
	Sessions Sessions
	Games    Games
	Bans     Bans
	Data     Data
}

// Result là dữ liệu trả khi thành công.
type Result struct {
	UserID   string          `json:"user_id"`
	UserData json.RawMessage `json:"user_data"`
	// UserDataVersion là version dịch vụ gửi kèm khi ghi user_data.
	UserDataVersion int64 `json:"user_data_version"`
}

// Verify kiểm tra token, game và lệnh cấm theo đúng thứ tự đó.
func (s *Service) Verify(ctx context.Context, accessToken, gameCode string) (Result, error) {
	_, playerID, err := s.Sessions.Authenticate(ctx, accessToken)
	if err != nil {
		var f *fault.Error
		if errors.As(err, &f) && f.Kind == fault.Unauthorized {
			// Hợp đồng yêu cầu 403 cho token người chơi; 401 dành cho token dịch vụ.
			return Result{}, fault.New(fault.Forbidden, fault.CodeInvalidToken, "Your session is invalid or expired. Please sign in again.")
		}
		return Result{}, err
	}
	g, err := s.Games.ActiveByCode(ctx, gameCode)
	if err != nil {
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
	return Result{UserID: playerID, UserData: data.UserData, UserDataVersion: data.Version}, nil
}

// Register gắn route nội bộ; guard yêu cầu SECRET_KEY.
func (s *Service) Register(mux *http.ServeMux, guard func(http.HandlerFunc) http.HandlerFunc) {
	mux.HandleFunc("POST "+Path, guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			AccessToken string `json:"access_token"`
			GameCode    string `json:"game_code"`
		}
		if err := httpx.Decode(r, &req); err != nil {
			httpx.Error(w, r, err)
			return
		}
		if req.AccessToken == "" || strings.TrimSpace(req.GameCode) == "" {
			httpx.Error(w, r, fault.New(fault.Invalid, fault.CodeInvalidRequest, "access_token and game_code are required"))
			return
		}
		res, err := s.Verify(r.Context(), req.AccessToken, strings.TrimSpace(req.GameCode))
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, res)
	}))
}
