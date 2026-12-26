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

// Bans cho biết người chơi nào đang bị ban.
type Bans interface {
	Banned(ctx context.Context, playerIDs []string) (map[string]bool, error)
	BannedIDs(ctx context.Context) ([]string, error)
}

// Games tìm game đang bật.
type Games interface {
	ActiveByCode(ctx context.Context, code string) (game.Game, error)
}

// GameBans kiểm tra lệnh cấm của một game.
type GameBans interface {
	CheckGame(ctx context.Context, playerID, gameID string) error
}

// maxDataBody đủ cho giới hạn lớn nhất của game (1024 KB) kèm khoảng trắng.
const maxDataBody = 2 << 20

type userDataBody struct {
	UserData json.RawMessage `json:"user_data"`
}

// ownGame trả game trong đường dẫn nếu đang bật và người chơi không bị ban ở đó.
func ownGame(r *http.Request, games Games, bans GameBans) (game.Game, error) {
	g, err := games.ActiveByCode(r.Context(), r.PathValue("game_code"))
	if err != nil {
		return g, err
	}
	return g, bans.CheckGame(r.Context(), httpx.ActorFrom(r.Context()).ID, g.ID)
}

// RegisterPublic gắn route của người chơi; guard yêu cầu access token hợp lệ.
func (s *Service) RegisterPublic(mux *http.ServeMux, guard func(http.HandlerFunc) http.HandlerFunc, games Games, bans GameBans) {
	mux.HandleFunc("GET /api/v1/me/data/{game_code}", guard(func(w http.ResponseWriter, r *http.Request) {
		g, err := ownGame(r, games, bans)
		var data json.RawMessage
		if err == nil {
			data, err = s.UserData(r.Context(), httpx.ActorFrom(r.Context()).ID, g.ID)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, userDataBody{data})
	}))
	mux.HandleFunc("PUT /api/v1/me/data/{game_code}", guard(func(w http.ResponseWriter, r *http.Request) {
		g, err := ownGame(r, games, bans)
		var req userDataBody
		if err == nil {
			err = httpx.DecodeLimit(r, &req, maxDataBody)
		}
		var data json.RawMessage
		if err == nil {
			data, err = s.SaveUserData(r.Context(), httpx.ActorFrom(r.Context()).ID, g.ID, req.UserData, g.MaxUserDataKB)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, userDataBody{data})
	}))
	mux.HandleFunc("GET /api/v1/me", guard(func(w http.ResponseWriter, r *http.Request) {
		p, err := s.Get(r.Context(), httpx.ActorFrom(r.Context()).ID)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, p)
	}))
	mux.HandleFunc("PATCH /api/v1/me", guard(func(w http.ResponseWriter, r *http.Request) {
		var req Profile
		if err := httpx.Decode(r, &req); err != nil {
			httpx.Error(w, r, err)
			return
		}
		p, err := s.UpdateProfile(r.Context(), httpx.ActorFrom(r.Context()).ID, req)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, p)
	}))
}

type adminView struct {
	Player
	Banned bool `json:"banned"`
}

func withBans(ctx context.Context, bans Bans, players ...Player) ([]adminView, error) {
	ids := make([]string, len(players))
	for i, p := range players {
		ids[i] = p.ID
	}
	banned, err := bans.Banned(ctx, ids)
	if err != nil {
		return nil, err
	}
	views := make([]adminView, len(players))
	for i, p := range players {
		views[i] = adminView{Player: p, Banned: banned[p.ID]}
	}
	return views, nil
}

// adminFilter đọc q, id, name, email, status (active, banned), from và to.
func adminFilter(r *http.Request, bans Bans) (Filter, error) {
	q := r.URL.Query()
	f := Filter{
		Search: q.Get("q"),
		ID:     strings.TrimSpace(q.Get("id")),
		Name:   strings.TrimSpace(q.Get("name")),
		Email:  strings.TrimSpace(q.Get("email")),
	}
	var err error
	if f.From, err = httpx.QueryTime(r, "from"); err != nil {
		return f, err
	}
	if f.To, err = httpx.QueryTime(r, "to"); err != nil {
		return f, err
	}
	switch r.URL.Query().Get("status") {
	case "":
	case "banned":
		f.Only, err = bans.BannedIDs(r.Context())
	case "active":
		f.Except, err = bans.BannedIDs(r.Context())
	default:
		err = fault.Validation("status", "status must be active or banned")
	}
	return f, err
}

// dataFilter đọc player_id, game_id, from và to.
func dataFilter(r *http.Request) (DataFilter, error) {
	q := r.URL.Query()
	f := DataFilter{PlayerID: q.Get("player_id"), GameID: q.Get("game_id")}
	var err error
	if f.From, err = httpx.QueryTime(r, "from"); err != nil {
		return f, err
	}
	f.To, err = httpx.QueryTime(r, "to")
	return f, err
}

// RegisterAdmin gắn route admin xem người chơi. Admin không sửa hồ sơ hay user_data.
func (s *Service) RegisterAdmin(mux *http.ServeMux, guard httpx.Guard, bans Bans) {
	mux.HandleFunc("GET /api/admin/players", guard.Read(func(w http.ResponseWriter, r *http.Request) {
		page := httpx.ParsePage(r)
		filter, err := adminFilter(r, bans)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		players, total, err := s.List(r.Context(), filter, page)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		views, err := withBans(r.Context(), bans, players...)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, httpx.List[adminView]{Items: views, Total: total, Page: page})
	}))

	mux.HandleFunc("GET /api/admin/game-data", guard.Read(func(w http.ResponseWriter, r *http.Request) {
		page := httpx.ParsePage(r)
		filter, err := dataFilter(r)
		var entries []DataEntry
		var total int
		if err == nil {
			entries, total, err = s.ListData(r.Context(), filter, page)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, httpx.List[DataEntry]{Items: entries, Total: total, Page: page})
	}))

	mux.HandleFunc("GET /api/admin/players/{id}/data", guard.Read(func(w http.ResponseWriter, r *http.Request) {
		id, err := httpx.ID(r, "id")
		var data []GameData
		if err == nil {
			data, err = s.GameData(r.Context(), id)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, data)
	}))
}
