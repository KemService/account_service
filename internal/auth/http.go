package auth

import (
	"net/http"

	"github.com/KemService/account_service/internal/platform/httpx"
	"github.com/KemService/account_service/internal/player"
)

// session xác thực Bearer token và gắn actor.
func (s *Service) session(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sessionID, playerID, err := s.Authenticate(r.Context(), httpx.Bearer(r))
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		next(w, r.WithContext(httpx.WithActor(r.Context(), httpx.Actor{ID: playerID, SessionID: sessionID})))
	}
}

// SessionGuard chỉ yêu cầu đăng nhập, không chặn người bị ban.
// Dành cho API người bị ban vẫn cần gọi.
func (s *Service) SessionGuard(next http.HandlerFunc) http.HandlerFunc { return s.session(next) }

// Guard yêu cầu đăng nhập và tài khoản không bị ban.
func (s *Service) Guard(next http.HandlerFunc) http.HandlerFunc {
	return s.session(func(w http.ResponseWriter, r *http.Request) {
		if err := s.bans.CheckAccount(r.Context(), httpx.ActorFrom(r.Context()).ID); err != nil {
			httpx.Error(w, r, err)
			return
		}
		next(w, r)
	})
}

type loginResult struct {
	Player player.Player `json:"player"`
	Tokens
}

// RegisterPublic gắn route đăng ký, đăng nhập và phiên của người chơi.
func (s *Service) RegisterPublic(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/v1/auth/register", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Username    string `json:"username"`
			Password    string `json:"password"`
			DisplayName string `json:"display_name"`
			Email       string `json:"email"`
		}
		if err := httpx.Decode(r, &req); err != nil {
			httpx.Error(w, r, err)
			return
		}
		p, tokens, err := s.Register(r.Context(), req.Username, req.Password, req.DisplayName, req.Email)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.Created(w, loginResult{p, tokens})
	})

	mux.HandleFunc("POST /api/v1/auth/login", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Username string `json:"username"`
			Password string `json:"password"`
		}
		if err := httpx.Decode(r, &req); err != nil {
			httpx.Error(w, r, err)
			return
		}
		p, tokens, err := s.Login(r.Context(), req.Username, req.Password)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, loginResult{p, tokens})
	})

	mux.HandleFunc("POST /api/v1/auth/refresh", func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			RefreshToken string `json:"refresh_token"`
		}
		if err := httpx.Decode(r, &req); err != nil {
			httpx.Error(w, r, err)
			return
		}
		tokens, err := s.Refresh(r.Context(), req.RefreshToken)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, tokens)
	})

	s.registerGuest(mux)
	s.registerSocial(mux)
	s.registerDeletion(mux)
	s.registerEmail(mux)

	// Người bị ban vẫn đăng xuất được nên dùng session thay vì Guard.
	mux.HandleFunc("POST /api/v1/auth/logout", s.session(func(w http.ResponseWriter, r *http.Request) {
		a := httpx.ActorFrom(r.Context())
		if err := s.Revoke(r.Context(), a.ID, a.SessionID); err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, nil)
	}))

	mux.HandleFunc("POST /api/v1/auth/password", s.Guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			CurrentPassword string `json:"current_password"`
			NewPassword     string `json:"new_password"`
			Username        string `json:"username"`
		}
		a := httpx.ActorFrom(r.Context())
		err := httpx.Decode(r, &req)
		if err == nil {
			err = s.ChangePassword(r.Context(), a.ID, a.SessionID, req.CurrentPassword, req.NewPassword, req.Username)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, nil)
	}))

	mux.HandleFunc("GET /api/v1/auth/sessions", s.Guard(func(w http.ResponseWriter, r *http.Request) {
		a := httpx.ActorFrom(r.Context())
		list, err := s.Sessions(r.Context(), a.ID, a.SessionID)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, list)
	}))

	mux.HandleFunc("POST /api/v1/auth/sessions/revoke", s.Guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			SessionID string `json:"session_id"`
		}
		var id string
		err := httpx.Decode(r, &req)
		if err == nil {
			id, err = httpx.ParseID("session_id", req.SessionID)
		}
		if err == nil {
			err = s.Revoke(r.Context(), httpx.ActorFrom(r.Context()).ID, id)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, nil)
	}))

	// Đăng xuất mọi thiết bị khác.
	mux.HandleFunc("DELETE /api/v1/auth/sessions", s.Guard(func(w http.ResponseWriter, r *http.Request) {
		a := httpx.ActorFrom(r.Context())
		if err := s.RevokeExcept(r.Context(), a.ID, a.SessionID); err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, nil)
	}))
}

// RegisterAdmin gắn route admin xem và đăng xuất phiên của người chơi.
func (s *Service) RegisterAdmin(mux *http.ServeMux, guard httpx.Guard, audit httpx.Auditor) {
	mux.HandleFunc("GET /api/admin/players/{id}/identities", guard.Read(func(w http.ResponseWriter, r *http.Request) {
		id, err := httpx.ID(r, "id")
		var identities Identities
		if err == nil {
			identities, err = s.Identities(r.Context(), id)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, identities)
	}))
	mux.HandleFunc("DELETE /api/admin/players/{id}/sessions/{session_id}", guard.Write(func(w http.ResponseWriter, r *http.Request) {
		id, err := httpx.ID(r, "id")
		var session string
		if err == nil {
			session, err = httpx.ID(r, "session_id")
		}
		if err == nil {
			err = s.Revoke(r.Context(), id, session)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		audit.Record(r.Context(), "player.session.revoke", "player", id, map[string]any{"session_id": session})
		httpx.OK(w, nil)
	}))
	mux.HandleFunc("DELETE /api/admin/players/{id}/sessions", guard.Write(func(w http.ResponseWriter, r *http.Request) {
		id, err := httpx.ID(r, "id")
		if err == nil {
			err = s.RevokeExcept(r.Context(), id, "")
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		audit.Record(r.Context(), "player.session.revoke_all", "player", id, nil)
		httpx.OK(w, nil)
	}))
	mux.HandleFunc("GET /api/admin/players/{id}/sessions", guard.Read(func(w http.ResponseWriter, r *http.Request) {
		id, err := httpx.ID(r, "id")
		var list []Session
		if err == nil {
			list, err = s.Sessions(r.Context(), id, "")
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, list)
	}))
}
