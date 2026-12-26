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
	"github.com/KemService/account_service/internal/platform/validate"
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9_.]{3,32}$`)

// Service là nghiệp vụ hồ sơ người chơi.
type Service struct {
	store store
	// retention là thời gian lưu trữ tối thiểu trước khi xóa hẳn.
	retention time.Duration
}

// NewService tạo Service.
func NewService(db *postgres.DB, retention time.Duration) *Service {
	return &Service{store: store{db}, retention: retention}
}

// NormalizeUsername đưa username về dạng lưu trữ.
func NormalizeUsername(v string) string { return strings.ToLower(strings.TrimSpace(v)) }

// Create tạo hồ sơ mới; tên và email được để trống.
func (s *Service) Create(ctx context.Context, username, displayName, email string) (Player, error) {
	username = NormalizeUsername(username)
	if !usernamePattern.MatchString(username) {
		return Player{}, fault.Validation("username", "username must be 3-32 characters of a-z, 0-9, '_' or '.'")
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

// Get trả hồ sơ theo id.
func (s *Service) Get(ctx context.Context, id string) (Player, error) { return s.store.byID(ctx, id) }

// FindByUsername trả hồ sơ theo username.
func (s *Service) FindByUsername(ctx context.Context, username string) (Player, error) {
	return s.store.byUsername(ctx, NormalizeUsername(username))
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

func (s *Service) archived(at time.Time) Archived {
	return Archived{ArchivedAt: at, DeletableAt: at.Add(s.retention)}
}

// LockActive trả lỗi ACCOUNT_ARCHIVED nếu tài khoản đã lưu trữ.
// Gọi trong transaction để tài khoản không bị lưu trữ trước khi transaction xong.
func (s *Service) LockActive(ctx context.Context, id string) error {
	at, err := s.store.lockActive(ctx, id)
	if err != nil || at == nil {
		return err
	}
	return &fault.Error{Kind: fault.Forbidden, Code: fault.CodeAccountArchived,
		Message: "this account is scheduled for deletion, contact support to restore it", Data: s.archived(*at)}
}

// Archive khóa tài khoản theo yêu cầu xóa; gọi lại không đổi mốc thời gian.
func (s *Service) Archive(ctx context.Context, id string) (Archived, error) {
	p, err := s.store.archive(ctx, id)
	if err != nil {
		return Archived{}, err
	}
	return s.archived(*p.ArchivedAt), nil
}

// Restore mở lại tài khoản lưu trữ.
func (s *Service) Restore(ctx context.Context, id string) error {
	ok, err := s.store.restore(ctx, id)
	return s.changed(ctx, id, ok, err, "this account is not archived")
}

// Purge xóa hẳn tài khoản đã lưu trữ đủ lâu.
func (s *Service) Purge(ctx context.Context, id string) error {
	ok, err := s.store.purge(ctx, id, s.retention)
	return s.changed(ctx, id, ok, err,
		fmt.Sprintf("only accounts archived for at least %d days can be deleted", int(s.retention.Hours()/24)))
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
	return s.store.list(ctx, f, s.retention, page)
}

// GameData trả user_data của mọi game đã có dữ liệu.
func (s *Service) GameData(ctx context.Context, playerID string) ([]GameData, error) {
	if _, err := s.store.byID(ctx, playerID); err != nil {
		return nil, err
	}
	return s.store.gameData(ctx, playerID)
}

// UserData trả user_data trong một game, {} nếu chưa có.
func (s *Service) UserData(ctx context.Context, playerID, gameID string) (json.RawMessage, error) {
	return s.store.userData(ctx, playerID, gameID)
}

// SaveUserData ghi đè user_data của một game và trả dạng đã lưu.
// maxKB là giới hạn của game, tính trên JSON đã bỏ khoảng trắng.
func (s *Service) SaveUserData(ctx context.Context, playerID, gameID string, data json.RawMessage, maxKB int) (json.RawMessage, error) {
	var compact bytes.Buffer
	if err := json.Compact(&compact, data); err != nil || compact.Len() == 0 || compact.Bytes()[0] != '{' {
		return nil, fault.Validation("user_data", "user_data must be a JSON object")
	}
	if compact.Len() > maxKB*1024 {
		return nil, fault.Validation("user_data", fmt.Sprintf("user_data is larger than %d KB", maxKB))
	}
	saved := json.RawMessage(compact.Bytes())
	return saved, s.store.saveUserData(ctx, playerID, gameID, saved)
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
