package ban

import (
	"cmp"
	"context"
	"net/http"
	"slices"

	"github.com/KemService/account_service/internal/game"
	"github.com/KemService/account_service/internal/platform/httpx"
)

// Games tra game cho các API người chơi tự xem lệnh cấm.
type Games interface {
	ActiveByCode(ctx context.Context, code string) (game.Game, error)
	ByIDs(ctx context.Context, ids []string) (map[string]game.Game, error)
}

// status trả tình trạng ban toàn cục, hoặc cả ban của game khi có code.
func (s *Service) status(ctx context.Context, games Games, playerID, code string) (Status, error) {
	var gameID *string
	if code != "" {
		g, err := games.ActiveByCode(ctx, code)
		if err != nil {
			return Status{}, err
		}
		gameID = &g.ID
	}
	b, err := s.current(ctx, playerID, gameID)
	if err != nil || b == nil {
		return Status{}, err
	}
	scope := "account"
	if b.GameID != nil {
		scope = "game"
	}
	return Status{Banned: true, Ban: &ScopeNotice{Scope: scope, Notice: b.notice()}}, nil
}

// overview trả mọi lệnh cấm còn hiệu lực, game xếp theo tên.
func (s *Service) overview(ctx context.Context, games Games, playerID string) (Overview, error) {
	out := Overview{Games: []GameNotice{}}
	bans, err := s.currentAll(ctx, playerID)
	if err != nil {
		return out, err
	}
	var ids []string
	for _, b := range bans {
		if b.GameID != nil {
			ids = append(ids, *b.GameID)
		}
	}
	found, err := games.ByIDs(ctx, ids)
	if err != nil {
		return out, err
	}
	for _, b := range bans {
		if b.GameID == nil {
			n := b.notice()
			out.Account = &n
			continue
		}
		g := found[*b.GameID]
		out.Games = append(out.Games, GameNotice{GameCode: g.Code, Name: g.Name, Notice: b.notice()})
	}
	slices.SortFunc(out.Games, func(a, b GameNotice) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.GameCode, b.GameCode))
	})
	return out, nil
}

// RegisterPublic gắn route người chơi xem lệnh cấm của mình.
// guard chỉ kiểm tra phiên, không chặn người đang bị ban.
func (s *Service) RegisterPublic(mux *http.ServeMux, guard func(http.HandlerFunc) http.HandlerFunc, games Games) {
	mux.HandleFunc("POST /api/v1/me/ban/read", guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			// Tùy chọn; không gửi thì chỉ xét ban toàn cục.
			GameCode string `json:"game_code"`
		}
		err := httpx.Decode(r, &req)
		var status Status
		if err == nil {
			status, err = s.status(r.Context(), games, httpx.ActorFrom(r.Context()).ID, req.GameCode)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, status)
	}))
	mux.HandleFunc("GET /api/v1/me/bans", guard(func(w http.ResponseWriter, r *http.Request) {
		overview, err := s.overview(r.Context(), games, httpx.ActorFrom(r.Context()).ID)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, overview)
	}))
}
