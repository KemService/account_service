package player

import (
	"context"
	"encoding/json"
	"regexp"
	"strings"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
	"github.com/KemService/account_service/internal/platform/postgres"
	"github.com/KemService/account_service/internal/platform/validate"
)

var usernamePattern = regexp.MustCompile(`^[a-z0-9_.]{3,32}$`)

// Service là nghiệp vụ hồ sơ người chơi.
type Service struct{ store store }

// NewService tạo Service.
func NewService(db *postgres.DB) *Service { return &Service{store: store{db}} }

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

// List trả người chơi khớp bộ lọc, mới nhất trước.
func (s *Service) List(ctx context.Context, f Filter, page httpx.Page) ([]Player, int, error) {
	f.Search = strings.TrimSpace(f.Search)
	return s.store.list(ctx, f, page)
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
