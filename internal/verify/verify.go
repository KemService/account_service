// Package verify cung cấp API nội bộ xác thực người chơi cho các dịch vụ game.
package verify

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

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

// DataTokens tạo token đọc ghi user_data.
type DataTokens interface {
	CreateDataToken(ctx context.Context, playerID, gameID, sessionID string, ttl time.Duration) (player.DataToken, error)
}

// Service ghép các module để trả lời một lần xác thực.
type Service struct {
	Sessions Sessions
	Games    Games
	Bans     Bans
	Data     Data
	Tokens   DataTokens
}

// Result là dữ liệu trả khi thành công.
type Result struct {
	UserID string `json:"user_id"`
	// Hai trường dưới chỉ có khi request yêu cầu đọc user_data.
	UserData json.RawMessage `json:"user_data,omitempty"`
	// UserDataVersion là version dịch vụ gửi kèm khi ghi user_data.
	UserDataVersion *int64 `json:"user_data_version,omitempty"`
	// Hai trường dưới chỉ có khi đọc user_data và yêu cầu tạo data token.
	DataToken          string     `json:"data_token,omitempty"`
	DataTokenExpiresAt *time.Time `json:"data_token_expires_at,omitempty"`
}

// withoutData bỏ data của lỗi nghiệp vụ vì hợp đồng yêu cầu data = null.
func withoutData(err error) error {
	var f *fault.Error
	if errors.As(err, &f) {
		return fault.New(f.Kind, f.Code, f.Message)
	}
	return err
}

// Verify kiểm tra token, game và lệnh cấm theo đúng thứ tự đó.
// readData thì trả thêm user_data, và chỉ khi đó tokenTTL khác 0 mới tạo data token với thời hạn đó.
func (s *Service) Verify(ctx context.Context, accessToken, gameCode string, readData bool, tokenTTL time.Duration) (Result, error) {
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
		return Result{}, withoutData(err)
	}
	res := Result{UserID: playerID}
	if !readData {
		return res, nil
	}
	data, err := s.Data.UserData(ctx, playerID, g.ID)
	if err != nil {
		return Result{}, err
	}
	res.UserData, res.UserDataVersion = data.UserData, &data.Version
	if tokenTTL != 0 {
		// Token tính là do dịch vụ tạo nên không gắn với phiên của người chơi.
		token, err := s.Tokens.CreateDataToken(ctx, playerID, g.ID, "", tokenTTL)
		if err != nil {
			return Result{}, withoutData(err)
		}
		res.DataToken, res.DataTokenExpiresAt = token.Token, &token.ExpiresAt
	}
	return res, nil
}

// Register gắn route nội bộ; guard yêu cầu SECRET_KEY.
func (s *Service) Register(mux *http.ServeMux, guard func(http.HandlerFunc) http.HandlerFunc) {
	mux.HandleFunc("POST "+Path, guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			AccessToken string `json:"access_token"`
			GameCode    string `json:"game_code"`
			// Tùy chọn; CreateDataToken chỉ có tác dụng khi ReadUserData, thời hạn chỉ khi tạo token.
			ReadUserData       bool `json:"read_user_data"`
			CreateDataToken    bool `json:"create_data_token"`
			DataTokenExpiresIn *int `json:"data_token_expires_in"`
		}
		if err := httpx.Decode(r, &req); err != nil {
			httpx.Error(w, r, err)
			return
		}
		if req.AccessToken == "" || strings.TrimSpace(req.GameCode) == "" {
			httpx.Error(w, r, fault.New(fault.Invalid, fault.CodeInvalidRequest, "access_token and game_code are required"))
			return
		}
		var ttl time.Duration
		if req.ReadUserData && req.CreateDataToken {
			var err error
			if ttl, err = player.DataTokenTTL(req.DataTokenExpiresIn); err != nil {
				httpx.Error(w, r, fault.New(fault.Invalid, fault.CodeInvalidRequest, "data_token_expires_in must be 1-86400 seconds"))
				return
			}
		}
		res, err := s.Verify(r.Context(), req.AccessToken, strings.TrimSpace(req.GameCode), req.ReadUserData, ttl)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		if res.DataToken != "" {
			w.Header().Set("Cache-Control", "no-store")
		}
		httpx.OK(w, res)
	}))
}
