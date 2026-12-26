package player

import (
	"context"
	"net/http"

	"github.com/KemService/account_service/internal/platform/httpx"
)

// Bans cho biết người chơi nào đang bị ban.
type Bans interface {
	Banned(ctx context.Context, playerIDs []string) (map[string]bool, error)
}

// RegisterPublic gắn route của người chơi; guard yêu cầu access token hợp lệ.
func (s *Service) RegisterPublic(mux *http.ServeMux, guard func(http.HandlerFunc) http.HandlerFunc) {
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

// RegisterAdmin gắn route admin xem người chơi. Admin không sửa hồ sơ hay user_data.
func (s *Service) RegisterAdmin(mux *http.ServeMux, guard httpx.Guard, bans Bans) {
	mux.HandleFunc("GET /api/admin/players", guard.Read(func(w http.ResponseWriter, r *http.Request) {
		page := httpx.ParsePage(r)
		players, total, err := s.List(r.Context(), r.URL.Query().Get("q"), page)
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
