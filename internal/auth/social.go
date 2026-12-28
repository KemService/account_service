package auth

import (
	"context"
	"errors"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/security"
	"github.com/KemService/account_service/internal/platform/validate"
	"github.com/KemService/account_service/internal/player"
	"github.com/KemService/account_service/internal/social"
)

// createAttempts đủ cho email trùng, username trùng và hai lần đăng nhập đầu cùng lúc.
const createAttempts = 4

// SocialLogin đăng nhập bằng danh tính đã liên kết, chưa có thì tạo tài khoản mới.
// Không tự gộp theo email vì email của tài khoản cũ chưa được xác minh.
func (s *Service) SocialLogin(ctx context.Context, provider, token, displayName string) (player.Player, Tokens, bool, error) {
	var none player.Player
	if err := s.limitIP(ctx); err != nil {
		return none, Tokens{}, false, err
	}
	displayName, err := validate.DisplayName(displayName, false)
	if err != nil {
		return none, Tokens{}, false, err
	}
	identity, err := s.social.Verify(ctx, provider, token)
	if err != nil {
		return none, Tokens{}, false, err
	}
	if displayName == "" {
		displayName = cleanName(identity.Name)
	}
	email, err := validate.Email(identity.Email, false)
	if err != nil {
		email = ""
	}

	for attempt := 1; ; attempt++ {
		playerID, err := s.store.playerByIdentity(ctx, provider, identity.Subject)
		if err != nil {
			return none, Tokens{}, false, err
		}
		if playerID != "" {
			if err := s.bans.CheckAccount(ctx, playerID); err != nil {
				return none, Tokens{}, false, err
			}
			p, err := s.players.Get(ctx, playerID)
			if err != nil {
				return none, Tokens{}, false, err
			}
			tokens, err := s.open(ctx, playerID)
			return p, tokens, false, err
		}

		p, tokens, err := s.createSocial(ctx, provider, identity.Subject, displayName, email, identity.EmailVerified)
		if err == nil {
			return p, tokens, true, nil
		}
		var f *fault.Error
		if attempt == createAttempts || !errors.As(err, &f) {
			return none, Tokens{}, false, err
		}
		switch f.Code {
		case fault.CodeEmailTaken:
			email = ""
		case fault.CodeUsernameTaken, fault.CodeIdentityInUse:
		default:
			return none, Tokens{}, false, err
		}
	}
}

func (s *Service) createSocial(ctx context.Context, provider, subject, displayName, email string, verified bool) (player.Player, Tokens, error) {
	var p player.Player
	var tokens Tokens
	username, err := randomUsername()
	if err != nil {
		return p, tokens, err
	}
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if p, err = s.players.Create(ctx, username, displayName, email); err != nil {
			return err
		}
		if err = s.store.addIdentity(ctx, p.ID, provider, subject); err != nil {
			return err
		}
		if verified && email != "" {
			if _, err = s.players.MarkEmailVerified(ctx, p.ID, email); err != nil {
				return err
			}
			p.EmailVerified = true
		}
		tokens, err = s.open(ctx, p.ID)
		return err
	})
	return p, tokens, err
}

// randomUsername sinh username cho tài khoản tạo không kèm tên đăng nhập.
func randomUsername() (string, error) {
	random, err := security.NewToken()
	if err != nil {
		return "", err
	}
	// Lấy phần hex của băm để hợp bộ ký tự username.
	return "user_" + security.HashToken(random)[:16], nil
}

// cleanName đưa tên do provider trả về vào giới hạn của display_name.
func cleanName(v string) string {
	v = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || r == utf8.RuneError {
			return -1
		}
		return r
	}, strings.TrimSpace(v))
	if runes := []rune(v); len(runes) > 64 {
		v = strings.TrimSpace(string(runes[:64]))
	}
	return v
}

// Identities liệt kê cách đăng nhập của người chơi.
func (s *Service) Identities(ctx context.Context, playerID string) (Identities, error) {
	methods, err := s.store.methods(ctx, playerID, false)
	out := Identities{Providers: []string{}}
	for _, m := range methods {
		switch m {
		case providerPassword:
			out.HasPassword = true
		case providerGuest:
			out.IsGuest = true
		default:
			out.Providers = append(out.Providers, m)
		}
	}
	return out, err
}

// Link gắn tài khoản mạng xã hội vào người chơi đang đăng nhập.
// Yêu cầu mật khẩu để access token bị lộ không đủ gắn một cách đăng nhập lâu dài.
func (s *Service) Link(ctx context.Context, playerID, provider, token, password string) error {
	if err := s.limitIP(ctx); err != nil {
		return err
	}
	if err := s.checkPassword(ctx, playerID, password); err != nil {
		return err
	}
	identity, err := s.social.Verify(ctx, provider, token)
	if err != nil {
		return err
	}
	owner, err := s.store.playerByIdentity(ctx, provider, identity.Subject)
	if err != nil || owner == playerID {
		return err
	}
	if owner != "" {
		return errIdentityInUse
	}
	return s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.players.LockForUpdate(ctx, playerID); err != nil {
			return err
		}
		if err := s.store.addIdentity(ctx, playerID, provider, identity.Subject); err != nil {
			return err
		}
		// Khách liên kết xong là tài khoản thường; với tài khoản thường thì không đổi gì.
		return s.upgradeGuest(ctx, playerID, "")
	})
}

// Unlink gỡ liên kết, trừ khi đó là cách đăng nhập duy nhất.
func (s *Service) Unlink(ctx context.Context, playerID, provider, password string) error {
	if !social.Known(provider) {
		return fault.Missing("provider")
	}
	if err := s.checkPassword(ctx, playerID, password); err != nil {
		return err
	}
	return s.db.InTx(ctx, func(ctx context.Context) error {
		// Khóa để hai lần gỡ cùng lúc không xóa hết cách đăng nhập.
		methods, err := s.store.methods(ctx, playerID, true)
		if err != nil {
			return err
		}
		if !slices.Contains(methods, provider) {
			return fault.Missing("identity")
		}
		if len(methods) == 1 {
			return errLastMethod
		}
		return s.store.deleteIdentity(ctx, playerID, provider)
	})
}
