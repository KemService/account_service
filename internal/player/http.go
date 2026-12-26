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

// Games tìm game đang bật.
type Games interface {
	ActiveByCode(ctx context.Context, code string) (game.Game, error)
	ActiveByID(ctx context.Context, id string) (game.Game, error)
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

// ownGame trả game trong đường dẫn nếu đang bật và người chơi không bị ban ở đó.
func ownGame(r *http.Request, games Games, bans GameBans) (game.Game, error) {
	g, err := games.ActiveByCode(r.Context(), r.PathValue("game_code"))
	if err != nil {
		return g, err
	}
	return g, bans.CheckGame(r.Context(), httpx.ActorFrom(r.Context()).ID, g.ID)
}

// RegisterPublic gắn route của người chơi; guard yêu cầu access token hợp lệ.
func (s *Service) RegisterPublic(mux *http.ServeMux, guard func(http.HandlerFunc) http.HandlerFunc, games Games, bans GameBans, confirm PasswordConfirm) {
	s.registerDataTokenUse(mux, games, bans)
	mux.HandleFunc("GET /api/v1/me/data/{game_code}", guard(func(w http.ResponseWriter, r *http.Request) {
		g, err := ownGame(r, games, bans)
		var ttl time.Duration
		if err == nil {
			ttl, err = dataTokenQuery(r)
		}
		actor := httpx.ActorFrom(r.Context())
		var data Snapshot
		if err == nil {
			data, err = s.UserData(r.Context(), actor.ID, g.ID)
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		s.writeData(w, r, data, actor.ID, g.ID, actor.SessionID, ttl)
	}))
	mux.HandleFunc("PUT /api/v1/me/data/{game_code}", guard(func(w http.ResponseWriter, r *http.Request) {
		g, err := ownGame(r, games, bans)
		var req saveDataBody
		if err == nil {
			err = httpx.DecodeLimit(r, &req, maxDataBody)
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
	mux.HandleFunc("GET /api/v1/me", guard(func(w http.ResponseWriter, r *http.Request) {
		p, err := s.Get(r.Context(), httpx.ActorFrom(r.Context()).ID)
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		httpx.OK(w, p)
	}))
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
// Người chơi bị ban vẫn đọc ghi được, ví dụ kết quả trận kết thúc sau khi bị ban, nhưng không tạo được data token.
func (s *Service) RegisterInternal(mux *http.ServeMux, guard func(http.HandlerFunc) http.HandlerFunc, games Games, bans GameBans) {
	const path = "/internal/users/{user_id}/data/{game_code}"
	target := func(r *http.Request) (string, game.Game, error) {
		id, err := httpx.ID(r, "user_id")
		if err != nil {
			return "", game.Game{}, err
		}
		g, err := games.ActiveByCode(r.Context(), r.PathValue("game_code"))
		return id, g, err
	}
	mux.HandleFunc("GET "+path, guard(func(w http.ResponseWriter, r *http.Request) {
		id, g, err := target(r)
		var ttl time.Duration
		if err == nil {
			ttl, err = dataTokenQuery(r)
		}
		var data Snapshot
		if err == nil {
			data, err = s.withActive(r.Context(), id, func(ctx context.Context) (Snapshot, error) {
				// Đọc thì người bị ban vẫn được; xin token thì không.
				if ttl != 0 {
					if err := bans.CheckGame(ctx, id, g.ID); err != nil {
						return Snapshot{}, err
					}
				}
				return s.UserData(ctx, id, g.ID)
			})
		}
		if err != nil {
			httpx.Error(w, r, err)
			return
		}
		s.writeData(w, r, data, id, g.ID, "", ttl)
	}))
	mux.HandleFunc("PUT "+path, guard(func(w http.ResponseWriter, r *http.Request) {
		id, g, err := target(r)
		var req saveDataBody
		if err == nil {
			err = httpx.DecodeLimit(r, &req, maxDataBody)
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
