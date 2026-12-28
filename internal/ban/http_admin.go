package ban

import (
	"net/http"

	"github.com/KemService/account_service/internal/platform/httpx"
)

// adminFilter đọc player_id, game_id, status, from và to.
func adminFilter(r *http.Request) (Filter, error) {
	q := r.URL.Query()
	f := Filter{PlayerID: q.Get("player_id"), GameID: q.Get("game_id"), Status: q.Get("status")}
	var err error
	if f.From, err = httpx.QueryTime(r, "from"); err != nil {
		return f, err
	}
	f.To, err = httpx.QueryTime(r, "to")
	return f, err
}

// RegisterAdmin gắn route lịch sử ban và ban/unban.
func (s *Service) RegisterAdmin(mux *http.ServeMux, guard httpx.Guard, audit httpx.Auditor, players Players) {
	mux.HandleFunc("GET /api/admin/bans", guard.Read(func(w http.ResponseWriter, r *http.Request) {
		page := httpx.ParsePage(r)
		filter, err := adminFilter(r)
		var entries []Entry
		var total int
		if err == nil {
			entries, total, err = s.Search(r.Context(), players, filter, page)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, httpx.List[Entry]{Items: entries, Total: total, Page: page})
	}))
	mux.HandleFunc("GET /api/admin/players/{id}/bans", guard.Read(func(w http.ResponseWriter, r *http.Request) {
		id, err := httpx.ID(r, "id")
		var list []Ban
		if err == nil {
			list, err = s.List(r.Context(), id)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, list)
	}))
	mux.HandleFunc("POST /api/admin/players/{id}/bans", guard.Write(func(w http.ResponseWriter, r *http.Request) {
		id, err := httpx.ID(r, "id")
		var req Request
		if err == nil {
			err = httpx.Decode(r, &req)
		}
		var b Ban
		if err == nil {
			b, err = s.Create(r.Context(), id, httpx.ActorFrom(r.Context()).Name, req)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		audit.Record(r.Context(), "player.ban", "player", id,
			map[string]any{"ban_id": b.ID, "game_id": b.GameID, "reason": b.Reason, "expires_at": b.ExpiresAt})
		httpx.Created(w, b)
	}))
	mux.HandleFunc("POST /api/admin/bans/{id}/lift", guard.Write(func(w http.ResponseWriter, r *http.Request) {
		id, err := httpx.ID(r, "id")
		var b Ban
		if err == nil {
			b, err = s.Lift(r.Context(), id, httpx.ActorFrom(r.Context()).Name)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		audit.Record(r.Context(), "player.unban", "player", b.PlayerID, map[string]any{"ban_id": b.ID})
		httpx.OK(w, b)
	}))
}
