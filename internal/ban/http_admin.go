package ban

import (
	"net/http"

	"github.com/KemService/account_service/internal/platform/httpx"
)

// RegisterAdmin gắn route ban/unban.
func (s *Service) RegisterAdmin(mux *http.ServeMux, guard httpx.Guard, audit httpx.Auditor) {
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
