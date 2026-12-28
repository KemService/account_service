package social

import (
	"net/http"

	"github.com/KemService/account_service/internal/platform/httpx"
)

// Guard chỉ cho admin có quyền quản lý key đi qua.
type Guard interface {
	ManageKeys(http.HandlerFunc) http.HandlerFunc
}

// RegisterAdmin gắn route cấu hình provider.
func (s *Service) RegisterAdmin(mux *http.ServeMux, guard Guard, audit httpx.Auditor) {
	mux.HandleFunc("GET /api/admin/social-providers", guard.ManageKeys(func(w http.ResponseWriter, r *http.Request) {
		list, err := s.List(r.Context())
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, list)
	}))
	mux.HandleFunc("PUT /api/admin/social-providers/{provider}", guard.ManageKeys(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Enabled   bool     `json:"enabled"`
			ClientIDs []string `json:"client_ids"`
			Secret    *string  `json:"secret"`
			TeamID    string   `json:"team_id"`
			KeyID     string   `json:"key_id"`
		}
		err := httpx.Decode(r, &req)
		var p Provider
		if err == nil {
			p, err = s.Save(r.Context(), r.PathValue("provider"), Change{req.Enabled, req.ClientIDs, req.Secret, req.TeamID, req.KeyID})
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		audit.Record(r.Context(), "social_provider.update", "social_provider", p.Provider,
			map[string]any{"enabled": p.Enabled, "client_ids": p.ClientIDs, "team_id": p.TeamID, "key_id": p.KeyID, "secret_changed": req.Secret != nil})
		httpx.OK(w, p)
	}))
}
