package auth

import (
	"context"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/security"
	"github.com/KemService/account_service/internal/platform/validate"
	"github.com/KemService/account_service/internal/player"
)

var (
	errGuestDisabled = fault.New(fault.Forbidden, fault.CodeProviderDisabled, "guest sign-in is not enabled")
	errGuestToken    = fault.New(fault.Unauthorized, fault.CodeInvalidCredentials, "invalid guest token")
)

// GuestResult là kết quả đăng nhập khách. GuestToken chỉ có khi vừa tạo tài khoản.
type GuestResult struct {
	Player player.Player `json:"player"`
	Tokens
	GuestToken string `json:"guest_token,omitempty"`
	Created    bool   `json:"created"`
}

// GuestLogin đăng nhập bằng guest token; token rỗng là tạo tài khoản khách mới.
// Tắt đăng nhập khách chỉ chặn tạo mới để khách cũ không mất tài khoản.
func (s *Service) GuestLogin(ctx context.Context, token, displayName string) (GuestResult, error) {
	var out GuestResult
	if err := s.limitIP(ctx); err != nil {
		return out, err
	}
	if token == "" {
		return s.createGuest(ctx, displayName)
	}
	playerID, err := s.store.playerByIdentity(ctx, providerGuest, security.HashToken(token))
	if err != nil {
		return out, err
	}
	if playerID == "" {
		return out, errGuestToken
	}
	if err := s.bans.CheckAccount(ctx, playerID); err != nil {
		return out, err
	}
	if out.Player, err = s.players.Get(ctx, playerID); err != nil {
		return out, err
	}
	out.Tokens, err = s.open(ctx, playerID)
	return out, err
}

func (s *Service) createGuest(ctx context.Context, displayName string) (GuestResult, error) {
	out := GuestResult{Created: true}
	enabled, err := s.settings.GuestLoginEnabled(ctx)
	if err != nil {
		return out, err
	}
	if !enabled {
		return out, errGuestDisabled
	}
	if displayName, err = validate.DisplayName(displayName, false); err != nil {
		return out, err
	}
	username, err := randomUsername()
	if err != nil {
		return out, err
	}
	if out.GuestToken, err = security.NewToken(); err != nil {
		return out, err
	}
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if out.Player, err = s.players.CreateGuest(ctx, username, displayName); err != nil {
			return err
		}
		if err = s.store.addIdentity(ctx, out.Player.ID, providerGuest, security.HashToken(out.GuestToken)); err != nil {
			return err
		}
		out.Tokens, err = s.open(ctx, out.Player.ID)
		return err
	})
	return out, err
}

// upgradeGuest biến tài khoản khách thành tài khoản thường: guest token hết hiệu lực.
// username rỗng là giữ tên cũ. Phải gọi trong transaction, sau khi đã thêm cách đăng nhập mới.
func (s *Service) upgradeGuest(ctx context.Context, playerID, username string) error {
	if err := s.players.Upgrade(ctx, playerID, username); err != nil {
		return err
	}
	return s.store.deleteIdentity(ctx, playerID, providerGuest)
}
