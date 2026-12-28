package player

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/KemService/account_service/internal/game"
	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
)

// Bans cho biết người chơi nào đang bị ban.
type Bans interface {
	Banned(ctx context.Context, playerIDs []string) (map[string]bool, error)
	BannedIDs(ctx context.Context) ([]string, error)
}

// Games tìm game đang bật và tra game theo id.
type Games interface {
	ActiveByCode(ctx context.Context, code string) (game.Game, error)
	ByIDs(ctx context.Context, ids []string) (map[string]game.Game, error)
}

// GameBans kiểm tra lệnh cấm của một game.
type GameBans interface {
	CheckGame(ctx context.Context, playerID, gameID string) error
}

// maxDataBody đủ cho giới hạn lớn nhất của game (1024 KB) kèm khoảng trắng.
const maxDataBody = 2 << 20

// PasswordConfirm kiểm tra mật khẩu hiện tại của người chơi.
type PasswordConfirm func(ctx context.Context, playerID, password string) error

// saveDataBody là body ghi user_data; version bắt buộc.
type saveDataBody struct {
	UserData json.RawMessage `json:"user_data"`
	Version  *int64          `json:"version"`
}

// activeGame trả game theo game_code bắt buộc nếu đang bật.
func activeGame(ctx context.Context, games Games, code string) (game.Game, error) {
	if err := httpx.Required("game_code", code); err != nil {
		return game.Game{}, err
	}
	return games.ActiveByCode(ctx, code)
}

// ownGame trả game nếu đang bật và người chơi không bị ban ở đó.
func ownGame(r *http.Request, games Games, bans GameBans, code string) (game.Game, error) {
	g, err := activeGame(r.Context(), games, code)
	if err != nil {
		return g, err
	}
	return g, bans.CheckGame(r.Context(), httpx.ActorFrom(r.Context()).ID, g.ID)
}

// RegisterPublic gắn route của người chơi; guard yêu cầu access token hợp lệ.
func (s *Service) RegisterPublic(mux *http.ServeMux, guard func(http.HandlerFunc) http.HandlerFunc, games Games, bans GameBans, confirm PasswordConfirm) {
	mux.HandleFunc("POST /api/v1/me/data/read", guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			GameCode string `json:"game_code"`
		}
		var g game.Game
		err := httpx.Decode(r, &req)
		if err == nil {
			g, err = ownGame(r, games, bans, req.GameCode)
		}
		var data Snapshot
		if err == nil {
			data, err = s.UserData(r.Context(), httpx.ActorFrom(r.Context()).ID, g.ID)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, data)
	}))
	mux.HandleFunc("PUT /api/v1/me/data", guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			GameCode string `json:"game_code"`
			saveDataBody
		}
		var g game.Game
		err := httpx.DecodeLimit(r, &req, maxDataBody)
		if err == nil {
			g, err = ownGame(r, games, bans, req.GameCode)
		}
		var data Snapshot
		if err == nil {
			data, err = s.SaveUserData(r.Context(), httpx.ActorFrom(r.Context()).ID, g.ID, req.UserData, req.Version, g.MaxUserDataKB)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, data)
	}))
	mux.HandleFunc("POST /api/v1/me/games/read", guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			GameCode string `json:"game_code"`
		}
		var g game.Game
		err := httpx.Decode(r, &req)
		if err == nil {
			// Chỉ đọc nên ban theo game không chặn.
			g, err = activeGame(r.Context(), games, req.GameCode)
		}
		var data Snapshot
		if err == nil {
			data, err = s.UserData(r.Context(), httpx.ActorFrom(r.Context()).ID, g.ID)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		// version 0 là chưa từng lưu user_data.
		httpx.OK(w, map[string]any{"game_code": g.Code, "played": data.Version > 0})
	}))
	mux.HandleFunc("GET /api/v1/me/games", guard(func(w http.ResponseWriter, r *http.Request) {
		items, err := s.PlayedGames(r.Context(), games, httpx.ActorFrom(r.Context()).ID)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, map[string]any{"items": items})
	}))
	mux.HandleFunc("GET /api/v1/me", guard(func(w http.ResponseWriter, r *http.Request) {
		p, err := s.Get(r.Context(), httpx.ActorFrom(r.Context()).ID)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, p)
	}))
	s.registerAvatar(mux, guard)
	mux.HandleFunc("PATCH /api/v1/me", guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Profile
			CurrentPassword string `json:"current_password"`
		}
		if err := httpx.Decode(r, &req); err != nil {
			httpx.Error(w, r, err)
			return
		}
		id := httpx.ActorFrom(r.Context()).ID
		// Bỏ email đã xác minh là bỏ cách lấy lại tài khoản nên cần mật khẩu.
		guarded, err := s.ChangesVerifiedEmail(r.Context(), id, req.Profile)
		if err == nil && guarded {
			err = confirm(r.Context(), id, req.CurrentPassword)
		}
		var p Player
		if err == nil {
			p, err = s.UpdateProfile(r.Context(), id, req.Profile)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, p)
	}))
}

// RegisterInternal gắn route cho dịch vụ game đọc và ghi user_data; guard yêu cầu SECRET_KEY.
// Người chơi bị ban vẫn đọc ghi được, ví dụ kết quả trận kết thúc sau khi bị ban.
func (s *Service) RegisterInternal(mux *http.ServeMux, guard func(http.HandlerFunc) http.HandlerFunc, games Games) {
	s.registerBatch(mux, guard, games)
	const path = "/internal/users/data"
	target := func(ctx context.Context, userID, code string) (string, game.Game, error) {
		id, err := httpx.ParseID("user_id", userID)
		if err != nil {
			return "", game.Game{}, err
		}
		g, err := activeGame(ctx, games, code)
		return id, g, err
	}
	mux.HandleFunc("POST "+path+"/read", guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			UserID   string `json:"user_id"`
			GameCode string `json:"game_code"`
		}
		var id string
		var g game.Game
		err := httpx.Decode(r, &req)
		if err == nil {
			id, g, err = target(r.Context(), req.UserID, req.GameCode)
		}
		var data Snapshot
		if err == nil {
			data, err = s.withActive(r.Context(), id, func(ctx context.Context) (Snapshot, error) {
				return s.UserData(ctx, id, g.ID)
			})
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, data)
	}))
	mux.HandleFunc("PUT "+path, guard(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			UserID   string `json:"user_id"`
			GameCode string `json:"game_code"`
			saveDataBody
		}
		var id string
		var g game.Game
		err := httpx.DecodeLimit(r, &req, maxDataBody)
		if err == nil {
			id, g, err = target(r.Context(), req.UserID, req.GameCode)
		}
		var data Snapshot
		if err == nil {
			data, err = s.withActive(r.Context(), id, func(ctx context.Context) (Snapshot, error) {
				return s.SaveUserData(ctx, id, g.ID, req.UserData, req.Version, g.MaxUserDataKB)
			})
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, data)
	}))
}

type adminView struct {
	Player
	Banned      bool       `json:"banned"`
	ArchivedAt  *time.Time `json:"archived_at"`
	DeletableAt *time.Time `json:"deletable_at"`
	Deletable   bool       `json:"deletable"`
}

func (s *Service) adminViews(ctx context.Context, bans Bans, players ...Player) ([]adminView, error) {
	ids := make([]string, len(players))
	for i, p := range players {
		ids[i] = p.ID
	}
	banned, err := bans.Banned(ctx, ids)
	if err != nil {
		return nil, err
	}
	retention, err := s.retention.ArchiveRetention(ctx)
	if err != nil {
		return nil, err
	}
	views := make([]adminView, len(players))
	for i, p := range players {
		views[i] = adminView{Player: p, Banned: banned[p.ID]}
		if p.ArchivedAt != nil {
			a := archivedAt(*p.ArchivedAt, retention)
			views[i].ArchivedAt, views[i].DeletableAt = &a.ArchivedAt, &a.DeletableAt
			views[i].Deletable = !time.Now().Before(a.DeletableAt)
		}
	}
	return views, nil
}

// adminFilter đọc q, id, name, email, status (active, banned, archived, deletable), guest (true), from và to.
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
	switch q.Get("guest") {
	case "":
	case "true":
		f.Guest = true
	default:
		return f, fault.Validation("guest", "guest must be true")
	}
	archived := true
	switch q.Get("status") {
	case "":
	case "banned":
		f.Only, err = bans.BannedIDs(r.Context())
	case "active":
		archived = false
		f.Archived = &archived
		f.Except, err = bans.BannedIDs(r.Context())
	case "archived":
		f.Archived = &archived
	case "deletable":
		f.Deletable = true
	default:
		err = fault.Validation("status", "status must be active, banned, archived or deletable")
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

// RegisterAdmin gắn route admin xem người chơi, khôi phục và xóa hẳn tài khoản lưu trữ.
// Admin không sửa hồ sơ hay user_data.
func (s *Service) RegisterAdmin(mux *http.ServeMux, guard httpx.Guard, audit httpx.Auditor, bans Bans) {
	change := func(action string, run func(context.Context, string) error) http.HandlerFunc {
		return guard.Write(func(w http.ResponseWriter, r *http.Request) {
			id, err := httpx.ID(r, "id")
			if err == nil {
				err = run(r.Context(), id)
			}
			if err != nil {
				httpx.Error(w, r, err)
				return
			}
			audit.Record(r.Context(), action, "player", id, nil)
			httpx.OK(w, nil)
		})
	}
	mux.HandleFunc("POST /api/admin/players/{id}/restore", change("player.restore", s.Restore))
	mux.HandleFunc("DELETE /api/admin/players/{id}", change("player.purge", s.Purge))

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
		views, err := s.adminViews(r.Context(), bans, players...)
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

	s.registerAdminAvatar(mux, guard)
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
