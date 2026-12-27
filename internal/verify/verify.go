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

// Path là đường dẫn đã công bố trong docs/api/service/authenticate-user.md.
const Path = "/internal/users/authenticate"

// Sessions xác thực access token và phiên của người chơi.
type Sessions interface {
	Authenticate(ctx context.Context, accessToken string) (sessionID, playerID string, err error)
	CheckSession(ctx context.Context, playerID, sessionID string) error
}

// Players kiểm tra người chơi tồn tại và không bị lưu trữ.
type Players interface {
	LockActive(ctx context.Context, playerID string) error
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
	Players  Players
	Data     Data
}

// Result là dữ liệu trả khi thành công.
type Result struct {
	UserID    string `json:"user_id"`
	SessionID string `json:"session_id"`
	// Hai trường dưới chỉ có khi request xác thực yêu cầu read_user_data.
	UserData        json.RawMessage `json:"user_data,omitempty"`
	UserDataVersion *int64          `json:"user_data_version,omitempty"`
}

// withoutData bỏ data của lỗi nghiệp vụ vì hợp đồng yêu cầu data = null.
func withoutData(err error) error {
	var f *fault.Error
	if errors.As(err, &f) {
		return fault.New(f.Kind, f.Code, f.Message)
	}
	return err
}

// sessionError đổi lỗi phiên của người chơi sang 403: 401 dành cho token dịch vụ.
func sessionError(err error) error {
	var f *fault.Error
	if errors.As(err, &f) && f.Kind == fault.Unauthorized {
		return fault.New(fault.Forbidden, fault.CodeInvalidToken, "Your session is invalid or expired. Please sign in again.")
	}
	return err
}

// player trả phiên và người chơi của access token.
func (s *Service) player(ctx context.Context, accessToken string) (Result, error) {
	sessionID, playerID, err := s.Sessions.Authenticate(ctx, accessToken)
	if err != nil {
		return Result{}, sessionError(err)
	}
	return Result{UserID: playerID, SessionID: sessionID}, nil
}

// allow trả res nếu người chơi không bị cấm ở game.
func (s *Service) allow(ctx context.Context, res Result, gameID string) (Result, error) {
	if err := s.Bans.CheckGame(ctx, res.UserID, gameID); err != nil {
		return Result{}, withoutData(err)
	}
	return res, nil
}

// withData thêm user_data của game vào res khi read là true.
func (s *Service) withData(ctx context.Context, res Result, gameID string, read bool) (Result, error) {
	if !read {
		return res, nil
	}
	data, err := s.Data.UserData(ctx, res.UserID, gameID)
	if err != nil {
		return Result{}, err
	}
	res.UserData, res.UserDataVersion = data.UserData, &data.Version
	return res, nil
}

// Verify kiểm tra token, game và lệnh cấm theo đúng thứ tự đó.
func (s *Service) Verify(ctx context.Context, accessToken, gameCode string, readData bool) (Result, error) {
	res, err := s.player(ctx, accessToken)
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

// verifyBatch xác thực nhiều token cho một game, mỗi phần tử một kết quả.
func (s *Service) verifyBatch(r *http.Request, gameID string, tokens []json.RawMessage, readData bool) []httpx.Envelope {
	seen := make(map[string]bool, len(tokens))
	return httpx.Batch(r, len(tokens), func(i int) (any, error) {
		var token *string
		if json.Unmarshal(tokens[i], &token) != nil || token == nil {
			return nil, fault.New(fault.Invalid, fault.CodeInvalidRequest, "item must be an access token string")
		}
		if seen[*token] {
			return nil, fault.Validation("access_token", "access_token is repeated in this request")
		}
		seen[*token] = true
		res, err := s.player(r.Context(), *token)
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
}

// Register gắn route nội bộ; guard yêu cầu SECRET_KEY.
func (s *Service) Register(mux *http.ServeMux, guard func(http.HandlerFunc) http.HandlerFunc) {
	s.registerStatus(mux, guard)
	mux.HandleFunc("POST "+Path, guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			AccessToken string `json:"access_token"`
			GameCode    string `json:"game_code"`
			// Tùy chọn, mặc định false.
			ReadUserData bool `json:"read_user_data"`
		}
		if err := httpx.Decode(r, &req); err != nil {
			httpx.Error(w, r, err)
			return
		}
		if req.AccessToken == "" || strings.TrimSpace(req.GameCode) == "" {
			httpx.Error(w, r, fault.New(fault.Invalid, fault.CodeInvalidRequest, "access_token and game_code are required"))
			return
		}
		res, err := s.Verify(r.Context(), req.AccessToken, strings.TrimSpace(req.GameCode), req.ReadUserData)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, res)
	}))
	mux.HandleFunc("POST "+Path+"/batch", guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			// Từng phần tử giải mã riêng để một phần tử sai kiểu không làm hỏng cả request.
			AccessTokens []json.RawMessage `json:"access_tokens"`
			GameCode     string            `json:"game_code"`
			// Tùy chọn, áp dụng cho mọi token.
			ReadUserData bool `json:"read_user_data"`
		}
		if err := httpx.Decode(r, &req); err != nil {
			httpx.Error(w, r, err)
			return
		}
		code := strings.TrimSpace(req.GameCode)
		if len(req.AccessTokens) == 0 || code == "" {
			httpx.Error(w, r, fault.New(fault.Invalid, fault.CodeInvalidRequest, "access_tokens and game_code are required"))
			return
		}
		g, err := s.Games.ActiveByCode(r.Context(), code)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, s.verifyBatch(r, g.ID, req.AccessTokens, req.ReadUserData))
	}))
}
