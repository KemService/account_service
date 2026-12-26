package player

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/KemService/account_service/internal/game"
	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
	"github.com/KemService/account_service/internal/platform/postgres"
	"github.com/KemService/account_service/internal/platform/security"
)

// Data token cho phép bất cứ ai cầm nó đọc user_data của đúng một người chơi trong một game,
// và ghi thành công đúng một lần.

const (
	defaultDataTokenSeconds = 300
	maxDataTokenSeconds     = 24 * 60 * 60
)

var errDataToken = fault.New(fault.Unauthorized, fault.CodeInvalidToken, "data token is invalid, expired or already used")

// DataToken là token vừa tạo; giá trị chỉ có ở đây, DB chỉ lưu băm.
type DataToken struct {
	Token     string
	ExpiresAt time.Time
}

// DataTokenTTL đổi số giây người gọi yêu cầu thành thời hạn; nil là mặc định.
func DataTokenTTL(seconds *int) (time.Duration, error) {
	n := defaultDataTokenSeconds
	if seconds != nil {
		n = *seconds
	}
	if n < 1 || n > maxDataTokenSeconds {
		return 0, fault.Validation("data_token_expires_in", "data_token_expires_in must be 1-86400 seconds")
	}
	return time.Duration(n) * time.Second, nil
}

// CreateDataToken tạo token cho một người chơi và game. sessionID rỗng là do dịch vụ tạo;
// khác rỗng thì token mất theo phiên đăng nhập đó. Người gọi kiểm tra game và ban trước.
func (s *Service) CreateDataToken(ctx context.Context, playerID, gameID, sessionID string, ttl time.Duration) (DataToken, error) {
	token, err := security.NewToken()
	if err != nil {
		return DataToken{}, err
	}
	out := DataToken{Token: token}
	err = s.store.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.LockActive(ctx, playerID); err != nil {
			return err
		}
		out.ExpiresAt, err = s.store.createDataToken(ctx, security.HashToken(token), playerID, gameID, sessionID, ttl)
		return err
	})
	if err != nil {
		return DataToken{}, err
	}
	return out, nil
}

// DeleteExpiredDataTokens xóa token đã hết hạn.
func (s *Service) DeleteExpiredDataTokens(ctx context.Context) error {
	return s.store.deleteExpiredDataTokens(ctx)
}

// dataTarget là người chơi và game mà một token còn hạn trỏ tới.
type dataTarget struct{ hash, playerID, gameID string }

func (s *Service) dataTarget(ctx context.Context, token string) (dataTarget, error) {
	if token == "" {
		return dataTarget{}, errDataToken
	}
	return s.store.dataToken(ctx, security.HashToken(token))
}

// allowed trả game của token nếu game đang bật và người chơi không bị ban.
func allowed(ctx context.Context, t dataTarget, games Games, bans GameBans) (game.Game, error) {
	g, err := games.ActiveByID(ctx, t.gameID)
	if err != nil {
		return g, err
	}
	return g, bans.CheckGame(ctx, t.playerID, t.gameID)
}

// saveWithDataToken ghi user_data và xóa token trong cùng transaction: ghi lỗi thì token còn,
// còn hai lần ghi cùng lúc thì lần sau không xóa được dòng nào.
func (s *Service) saveWithDataToken(ctx context.Context, t dataTarget, req saveDataBody, games Games, bans GameBans) (Snapshot, error) {
	return s.withActive(ctx, t.playerID, func(ctx context.Context) (Snapshot, error) {
		if err := s.store.consumeDataToken(ctx, t.hash); err != nil {
			return Snapshot{}, err
		}
		g, err := allowed(ctx, t, games, bans)
		if err != nil {
			return Snapshot{}, err
		}
		return s.SaveUserData(ctx, t.playerID, t.gameID, req.UserData, req.Version, g.MaxUserDataKB)
	})
}

// dataTokenQuery đọc create_data_token và data_token_expires_in của API đọc user_data.
// Trả 0 khi không yêu cầu token; thời hạn chỉ được xét khi có yêu cầu.
func dataTokenQuery(r *http.Request) (time.Duration, error) {
	q := r.URL.Query()
	switch q.Get("create_data_token") {
	case "", "false":
		return 0, nil
	case "true":
	default:
		return 0, fault.Validation("create_data_token", "create_data_token must be true or false")
	}
	v := q.Get("data_token_expires_in")
	if v == "" {
		return DataTokenTTL(nil)
	}
	n, err := strconv.Atoi(v)
	if err != nil {
		n = 0 // không phải số thì báo lỗi như ngoài khoảng
	}
	return DataTokenTTL(&n)
}

// dataView là user_data đã đọc, kèm token nếu người gọi yêu cầu.
type dataView struct {
	Snapshot
	DataToken          string     `json:"data_token,omitempty"`
	DataTokenExpiresAt *time.Time `json:"data_token_expires_at,omitempty"`
}

// writeData trả user_data và tạo data token khi ttl khác 0.
func (s *Service) writeData(w http.ResponseWriter, r *http.Request, data Snapshot, playerID, gameID, sessionID string, ttl time.Duration) {
	view := dataView{Snapshot: data}
	if ttl != 0 {
		token, err := s.CreateDataToken(r.Context(), playerID, gameID, sessionID, ttl)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		view.DataToken, view.DataTokenExpiresAt = token.Token, &token.ExpiresAt
		w.Header().Set("Cache-Control", "no-store")
	}
	httpx.OK(w, view)
}

// registerDataTokenUse gắn route đọc ghi bằng data token; token là xác thực duy nhất.
func (s *Service) registerDataTokenUse(mux *http.ServeMux, games Games, bans GameBans) {
	mux.HandleFunc("GET /api/v1/data", func(w http.ResponseWriter, r *http.Request) {
		t, err := s.dataTarget(r.Context(), httpx.Bearer(r))
		var data Snapshot
		if err == nil {
			data, err = s.withActive(r.Context(), t.playerID, func(ctx context.Context) (Snapshot, error) {
				if _, err := allowed(ctx, t, games, bans); err != nil {
					return Snapshot{}, err
				}
				return s.UserData(ctx, t.playerID, t.gameID)
			})
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, data)
	})
	mux.HandleFunc("PUT /api/v1/data", func(w http.ResponseWriter, r *http.Request) {
		// Tra token trước để request không có token hợp lệ không được đọc body lớn.
		t, err := s.dataTarget(r.Context(), httpx.Bearer(r))
		var req saveDataBody
		if err == nil {
			err = httpx.DecodeLimit(r, &req, maxDataBody)
		}
		var data Snapshot
		if err == nil {
			data, err = s.saveWithDataToken(r.Context(), t, req, games, bans)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, data)
	})
}

func (s store) createDataToken(ctx context.Context, hash, playerID, gameID, sessionID string, ttl time.Duration) (time.Time, error) {
	var expires time.Time
	err := s.db.Q(ctx).QueryRow(ctx,
		`INSERT INTO data_tokens (token_hash, player_id, game_id, session_id, expires_at)
		 VALUES ($1,$2,$3,NULLIF($4,'')::uuid, now() + make_interval(secs => $5)) RETURNING expires_at`,
		hash, playerID, gameID, sessionID, ttl.Seconds()).Scan(&expires)
	// Phiên vừa bị đăng xuất trong lúc tạo.
	if postgres.MissingReference(err) {
		return expires, errDataToken
	}
	return expires, err
}

func (s store) dataToken(ctx context.Context, hash string) (dataTarget, error) {
	t := dataTarget{hash: hash}
	err := s.db.Q(ctx).QueryRow(ctx,
		`SELECT player_id, game_id FROM data_tokens WHERE token_hash=$1 AND expires_at > now()`, hash).
		Scan(&t.playerID, &t.gameID)
	if postgres.NoRows(err) {
		return t, errDataToken
	}
	return t, err
}

func (s store) consumeDataToken(ctx context.Context, hash string) error {
	tag, err := s.db.Q(ctx).Exec(ctx, `DELETE FROM data_tokens WHERE token_hash=$1 AND expires_at > now()`, hash)
	if err == nil && tag.RowsAffected() == 0 {
		return errDataToken
	}
	return err
}

func (s store) deleteExpiredDataTokens(ctx context.Context) error {
	_, err := s.db.Q(ctx).Exec(ctx, `DELETE FROM data_tokens WHERE expires_at <= now()`)
	return err
}
