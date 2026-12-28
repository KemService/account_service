package player

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
	"github.com/KemService/account_service/internal/platform/postgres"
	"github.com/KemService/account_service/internal/platform/ratelimit"
	"github.com/KemService/account_service/internal/platform/validate"
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9_.]{3,32}$`)

var errUsername = fault.Validation("username", "username must be 3-32 characters of a-z, 0-9, '_' or '.'")

// Retention cho biết thời gian lưu trữ tối thiểu trước khi xóa hẳn; đổi được lúc đang chạy.
type Retention interface {
	ArchiveRetention(ctx context.Context) (time.Duration, error)
}

// Service là nghiệp vụ hồ sơ người chơi.
type Service struct {
	store     store
	retention Retention
	limiter   *ratelimit.Limiter
}

// NewService tạo Service.
func NewService(db *postgres.DB, retention Retention, limiter *ratelimit.Limiter) *Service {
	return &Service{store: store{db}, retention: retention, limiter: limiter}
}

// NormalizeUsername đưa username về dạng lưu trữ.
func NormalizeUsername(v string) string { return strings.ToLower(strings.TrimSpace(v)) }

// Create tạo hồ sơ mới; tên và email được để trống.
func (s *Service) Create(ctx context.Context, username, displayName, email string) (Player, error) {
	username = NormalizeUsername(username)
	if !usernamePattern.MatchString(username) {
		return Player{}, errUsername
	}
	displayName, err := validate.DisplayName(displayName, false)
	if err != nil {
		return Player{}, err
	}
	if email, err = validate.Email(email, false); err != nil {
		return Player{}, err
	}
	return s.store.create(ctx, username, displayName, email)
}

// CreateGuest tạo hồ sơ tài khoản khách.
func (s *Service) CreateGuest(ctx context.Context, username, displayName string) (Player, error) {
	return s.store.createGuest(ctx, username, displayName)
}

// Upgrade chuyển tài khoản khách thành tài khoản thường; username rỗng là giữ tên cũ.
func (s *Service) Upgrade(ctx context.Context, id, username string) error {
	username = NormalizeUsername(username)
	if username != "" && !usernamePattern.MatchString(username) {
		return errUsername
	}
	_, err := s.store.upgrade(ctx, id, username)
	return err
}

// Get trả hồ sơ theo id.
func (s *Service) Get(ctx context.Context, id string) (Player, error) { return s.store.byID(ctx, id) }

// FindByUsername trả hồ sơ theo username.
func (s *Service) FindByUsername(ctx context.Context, username string) (Player, error) {
	return s.store.byUsername(ctx, NormalizeUsername(username))
}

// MarkEmailVerified đánh dấu email đã xác minh; false là người chơi đã đổi sang email khác.
// Email đã được người khác xác minh trả EMAIL_TAKEN.
func (s *Service) MarkEmailVerified(ctx context.Context, id, email string) (bool, error) {
	return s.store.markEmailVerified(ctx, id, email)
}

// FindByVerifiedEmail trả người chơi đã xác minh email này.
func (s *Service) FindByVerifiedEmail(ctx context.Context, email string) (Player, error) {
	return s.store.byVerifiedEmail(ctx, email)
}

// ChangesVerifiedEmail cho biết thay đổi này có bỏ một email đã xác minh không.
func (s *Service) ChangesVerifiedEmail(ctx context.Context, id string, p Profile) (bool, error) {
	if p.Email == nil {
		return false, nil
	}
	current, err := s.store.byID(ctx, id)
	if err != nil {
		return false, err
	}
	return current.EmailVerified && !strings.EqualFold(current.Email, strings.TrimSpace(*p.Email)), nil
}

// UpdateProfile đổi tên và email.
func (s *Service) UpdateProfile(ctx context.Context, id string, p Profile) (Player, error) {
	if p.DisplayName != nil {
		v, err := validate.DisplayName(*p.DisplayName, false)
		if err != nil {
			return Player{}, err
		}
		p.DisplayName = &v
	}
	if p.Email != nil {
		v, err := validate.Email(*p.Email, false)
		if err != nil {
			return Player{}, err
		}
		p.Email = &v
	}
	return s.store.update(ctx, id, p)
}

func archivedAt(at time.Time, retention time.Duration) Archived {
	return Archived{ArchivedAt: at, DeletableAt: at.Add(retention)}
}

func (s *Service) archived(ctx context.Context, at time.Time) (Archived, error) {
	retention, err := s.retention.ArchiveRetention(ctx)
	if err != nil {
		return Archived{}, err
	}
	return archivedAt(at, retention), nil
}

// LockActive trả lỗi ACCOUNT_ARCHIVED nếu tài khoản đã lưu trữ.
// Gọi trong transaction để tài khoản không bị lưu trữ trước khi transaction xong.
func (s *Service) LockActive(ctx context.Context, id string) error {
	at, err := s.store.lockActive(ctx, id)
	return s.rejectArchived(ctx, at, err)
}

// LockForUpdate như LockActive nhưng các transaction cùng gọi phải chờ nhau; dùng khi đổi cách đăng nhập.
// Gọi đầu transaction, trước khi khóa dòng của bảng khác. Trả ACCOUNT_ARCHIVED thì dòng vẫn được giữ khóa.
func (s *Service) LockForUpdate(ctx context.Context, id string) error {
	at, err := s.store.lockForUpdate(ctx, id)
	return s.rejectArchived(ctx, at, err)
}

// rejectArchived trả lỗi ACCOUNT_ARCHIVED nếu at khác nil.
func (s *Service) rejectArchived(ctx context.Context, at *time.Time, err error) error {
	if err != nil || at == nil {
		return err
	}
	data, err := s.archived(ctx, *at)
	if err != nil {
		return err
	}
	return &fault.Error{Kind: fault.Forbidden, Code: fault.CodeAccountArchived,
		Message: "this account is scheduled for deletion, contact support to restore it", Data: data}
}

// Archive khóa tài khoản theo yêu cầu xóa; gọi lại không đổi mốc thời gian.
func (s *Service) Archive(ctx context.Context, id string) (Archived, error) {
	p, err := s.store.archive(ctx, id)
	if err != nil {
		return Archived{}, err
	}
	return s.archived(ctx, *p.ArchivedAt)
}

// Restore mở lại tài khoản lưu trữ.
func (s *Service) Restore(ctx context.Context, id string) error {
	ok, err := s.store.restore(ctx, id)
	return s.changed(ctx, id, ok, err, "this account is not archived")
}

// Purge xóa hẳn tài khoản đã lưu trữ đủ lâu.
func (s *Service) Purge(ctx context.Context, id string) error {
	retention, err := s.retention.ArchiveRetention(ctx)
	if err != nil {
		return err
	}
	ok, err := s.store.purge(ctx, id, retention)
	return s.changed(ctx, id, ok, err,
		fmt.Sprintf("only accounts archived for at least %d days can be deleted", int(retention.Hours()/24)))
}

// changed phân biệt người chơi không tồn tại với sai trạng thái khi không có dòng nào đổi.
func (s *Service) changed(ctx context.Context, id string, ok bool, err error, message string) error {
	if err != nil || ok {
		return err
	}
	if _, err := s.store.byID(ctx, id); err != nil {
		return err
	}
	return fault.New(fault.Conflict, fault.CodeInvalidStatusTransition, message)
}

// List trả người chơi khớp bộ lọc, mới nhất trước.
func (s *Service) List(ctx context.Context, f Filter, page httpx.Page) ([]Player, int, error) {
	f.Search = strings.TrimSpace(f.Search)
	retention, err := s.retention.ArchiveRetention(ctx)
	if err != nil {
		return nil, 0, err
	}
	return s.store.list(ctx, f, retention, page)
}

// GameData trả user_data của mọi game đã có dữ liệu.
func (s *Service) GameData(ctx context.Context, playerID string) ([]GameData, error) {
	if _, err := s.store.byID(ctx, playerID); err != nil {
		return nil, err
	}
	return s.store.gameData(ctx, playerID)
}

// UserData trả user_data và version trong một game.
func (s *Service) UserData(ctx context.Context, playerID, gameID string) (Snapshot, error) {
	return s.store.userData(ctx, playerID, gameID)
}

// PlayedGames trả game người chơi đã có user_data, mới lưu trước, kể cả game đã tắt.
func (s *Service) PlayedGames(ctx context.Context, games Games, playerID string) ([]PlayedGame, error) {
	rows, err := s.store.playedGames(ctx, playerID)
	if err != nil {
		return nil, err
	}
	ids := make([]string, len(rows))
	for i, d := range rows {
		ids[i] = d.GameID
	}
	found, err := games.ByIDs(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]PlayedGame, len(rows))
	for i, d := range rows {
		g := found[d.GameID]
		out[i] = PlayedGame{Code: g.Code, Name: g.Name, Active: g.Active, LastSavedAt: d.UpdatedAt}
	}
	return out, nil
}

// SaveUserData ghi đè user_data của một game và trả dạng đã lưu kèm version mới.
// version là version đã đọc; đã cũ thì trả DATA_CONFLICT kèm bản hiện tại.
// maxKB là giới hạn của game, tính trên JSON đã bỏ khoảng trắng.
func (s *Service) SaveUserData(ctx context.Context, playerID, gameID string, data json.RawMessage, version *int64, maxKB int) (Snapshot, error) {
	var compact bytes.Buffer
	if err := json.Compact(&compact, data); err != nil || compact.Len() == 0 || compact.Bytes()[0] != '{' {
		return Snapshot{}, fault.Validation("user_data", "user_data must be a JSON object")
	}
	if compact.Len() > maxKB*1024 {
		return Snapshot{}, fault.Validation("user_data", fmt.Sprintf("user_data is larger than %d KB", maxKB))
	}
	if version == nil || *version < 0 {
		return Snapshot{}, fault.Validation("version", "version is required, use 0 when there is no data yet")
	}
	saved := json.RawMessage(compact.Bytes())
	next, ok, err := s.store.saveUserData(ctx, playerID, gameID, saved, *version)
	if err != nil {
		return Snapshot{}, err
	}
	if !ok {
		current, err := s.store.userData(ctx, playerID, gameID)
		if err != nil {
			return Snapshot{}, err
		}
		return Snapshot{}, &fault.Error{Kind: fault.Conflict, Code: fault.CodeDataConflict,
			Message: "user_data was changed since this version, merge with the current data and retry", Data: current}
	}
	return Snapshot{UserData: saved, Version: next}, nil
}

// withActive chạy fn khi người chơi tồn tại và không bị lưu trữ cho đến hết fn.
// Dùng cho dịch vụ: request của họ không qua phiên đăng nhập của người chơi.
func (s *Service) withActive(ctx context.Context, playerID string, fn func(context.Context) (Snapshot, error)) (Snapshot, error) {
	var out Snapshot
	err := s.store.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.LockActive(ctx, playerID); err != nil {
			return err
		}
		var err error
		out, err = fn(ctx)
		return err
	})
	return out, err
}

// Usernames tra username theo id.
func (s *Service) Usernames(ctx context.Context, ids []string) (map[string]string, error) {
	return s.store.usernames(ctx, ids)
}

// ListData trả user_data của mọi người chơi, mới cập nhật trước.
func (s *Service) ListData(ctx context.Context, f DataFilter, page httpx.Page) ([]DataEntry, int, error) {
	if f.PlayerID != "" && !httpx.IsUUID(f.PlayerID) {
		return nil, 0, fault.Validation("player_id", "unknown player")
	}
	if f.GameID != "" && !httpx.IsUUID(f.GameID) {
		return nil, 0, fault.Validation("game_id", "unknown game")
	}
	return s.store.listData(ctx, f, page)
}
