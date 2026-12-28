package auth

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
	"github.com/KemService/account_service/internal/platform/postgres"
	"github.com/KemService/account_service/internal/platform/ratelimit"
	"github.com/KemService/account_service/internal/platform/security"
	"github.com/KemService/account_service/internal/player"
	"github.com/KemService/account_service/internal/social"
)

// Players là phần hồ sơ mà auth cần.
type Players interface {
	Create(ctx context.Context, username, displayName, email string) (player.Player, error)
	CreateGuest(ctx context.Context, username, displayName string) (player.Player, error)
	Upgrade(ctx context.Context, id, username string) error
	Get(ctx context.Context, id string) (player.Player, error)
	FindByUsername(ctx context.Context, username string) (player.Player, error)
	LockActive(ctx context.Context, id string) error
	LockForUpdate(ctx context.Context, id string) error
	Archive(ctx context.Context, id string) (player.Archived, error)
	MarkEmailVerified(ctx context.Context, id, email string) (bool, error)
	FindByVerifiedEmail(ctx context.Context, email string) (player.Player, error)
}

// Bans trả lỗi USER_BANNED nếu người chơi đang bị ban toàn cục.
type Bans interface {
	CheckAccount(ctx context.Context, playerID string) error
}

// Social xác minh token và yêu cầu xóa dữ liệu của Google, Facebook, Apple.
type Social interface {
	Verify(ctx context.Context, provider, token string) (social.Identity, error)
	RevokeApple(ctx context.Context, identity social.Identity, code string) (bool, error)
	FacebookDeletion(ctx context.Context, signedRequest string) (string, error)
}

// Settings là cấu hình đổi được lúc đang chạy mà auth cần.
type Settings interface {
	GuestLoginEnabled(ctx context.Context) (bool, error)
}

// Options là cấu hình phiên và giới hạn thử.
type Options struct {
	AccessTTL   time.Duration
	RefreshTTL  time.Duration
	MaxFailures int
	Window      time.Duration
	IPPerMinute int
	// PublicURL là địa chỉ gốc bên ngoài, dùng cho URL trạng thái xóa dữ liệu.
	PublicURL string
}

// Service là nghiệp vụ đăng nhập người chơi.
type Service struct {
	db       *postgres.DB
	store    store
	players  Players
	bans     Bans
	social   Social
	mailer   Mailer
	settings Settings
	limiter  *ratelimit.Limiter
	opts     Options
	// dummyHash giữ thời gian đăng nhập như nhau khi username không tồn tại.
	dummyHash string
}

// NewService tạo Service.
func NewService(db *postgres.DB, players Players, bans Bans, identities Social, mailer Mailer, settings Settings, limiter *ratelimit.Limiter, opts Options) (*Service, error) {
	dummy, err := security.HashPassword("dummy-password-for-timing")
	if err != nil {
		return nil, err
	}
	return &Service{db: db, store: store{db}, players: players, bans: bans, social: identities, mailer: mailer, settings: settings, limiter: limiter, opts: opts, dummyHash: dummy}, nil
}

func (s *Service) limitIP(ctx context.Context) error {
	if s.limiter.Hit("player_ip:"+httpx.ClientFrom(ctx).IP, time.Minute) > s.opts.IPPerMinute {
		return errRateLimited
	}
	return nil
}

func (s *Service) issue(ctx context.Context, playerID string) (Tokens, newSession, error) {
	access, err := security.NewToken()
	if err != nil {
		return Tokens{}, newSession{}, err
	}
	refresh, err := security.NewToken()
	if err != nil {
		return Tokens{}, newSession{}, err
	}
	client, now := httpx.ClientFrom(ctx), time.Now()
	return Tokens{AccessToken: access, RefreshToken: refresh, ExpiresIn: int(s.opts.AccessTTL.Seconds())},
		newSession{
			playerID: playerID, accessHash: security.HashToken(access), refreshHash: security.HashToken(refresh),
			accessExpires: now.Add(s.opts.AccessTTL), refreshExpires: now.Add(s.opts.RefreshTTL),
			ip: client.IP, userAgent: client.UserAgent,
		}, nil
}

// open tạo phiên mới; mọi cách đăng nhập đều qua đây nên tài khoản lưu trữ bị chặn tại một chỗ.
func (s *Service) open(ctx context.Context, playerID string) (Tokens, error) {
	tokens, session, err := s.issue(ctx, playerID)
	if err != nil {
		return Tokens{}, err
	}
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.players.LockActive(ctx, playerID); err != nil {
			return err
		}
		return s.store.createSession(ctx, session)
	})
	if err != nil {
		return Tokens{}, err
	}
	return tokens, nil
}

// Register tạo tài khoản và đăng nhập luôn.
func (s *Service) Register(ctx context.Context, username, password, displayName, email string) (player.Player, Tokens, error) {
	var p player.Player
	var tokens Tokens
	if err := s.limitIP(ctx); err != nil {
		return p, tokens, err
	}
	if err := security.CheckNewPassword("password", password); err != nil {
		return p, tokens, err
	}
	hash, err := security.HashPassword(password)
	if err != nil {
		return p, tokens, err
	}
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if p, err = s.players.Create(ctx, username, displayName, email); err != nil {
			return err
		}
		if err = s.store.setPassword(ctx, p.ID, hash); err != nil {
			return err
		}
		tokens, err = s.open(ctx, p.ID)
		return err
	})
	return p, tokens, err
}

// Login kiểm tra mật khẩu. Chỉ khi mật khẩu đúng mới cho biết tài khoản bị ban.
func (s *Service) Login(ctx context.Context, username, password string) (player.Player, Tokens, error) {
	var none player.Player
	if err := s.limitIP(ctx); err != nil {
		return none, Tokens{}, err
	}
	key := "player_login:" + player.NormalizeUsername(username) + ":" + httpx.ClientFrom(ctx).IP
	// Tính lần thử trước khi kiểm tra để các request song song không cùng lọt qua ngưỡng.
	if s.limiter.Hit(key, s.opts.Window) > s.opts.MaxFailures {
		return none, Tokens{}, errRateLimited
	}

	p, err := s.players.FindByUsername(ctx, username)
	var missing *fault.Error
	if err != nil && !(errors.As(err, &missing) && missing.Kind == fault.NotFound) {
		return none, Tokens{}, err
	}
	hash := ""
	if err == nil {
		if hash, err = s.store.passwordHash(ctx, p.ID); err != nil {
			return none, Tokens{}, err
		}
	}
	known := hash != ""
	if !known {
		hash = s.dummyHash
	}
	match, err := security.VerifyPassword(password, hash)
	if err != nil {
		return none, Tokens{}, err
	}
	if !known || !match {
		return none, Tokens{}, errCredentials
	}
	s.limiter.Reset(key)
	if err := s.bans.CheckAccount(ctx, p.ID); err != nil {
		return none, Tokens{}, err
	}
	var tokens Tokens
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if tokens, err = s.open(ctx, p.ID); err != nil {
			return err
		}
		// Đọc lại sau khi open đã khóa người chơi: mật khẩu vừa bị đổi thì bỏ phiên vừa tạo.
		current, err := s.store.passwordHash(ctx, p.ID)
		if err == nil && current != hash {
			return errCredentials
		}
		return err
	})
	if err != nil {
		return none, Tokens{}, err
	}
	return p, tokens, nil
}

// Refresh đổi refresh token lấy cặp mới.
func (s *Service) Refresh(ctx context.Context, refresh string) (Tokens, error) {
	old := security.HashToken(refresh)
	playerID, err := s.store.byRefresh(ctx, old)
	if err != nil {
		return Tokens{}, err
	}
	if err := s.bans.CheckAccount(ctx, playerID); err != nil {
		return Tokens{}, err
	}
	tokens, session, err := s.issue(ctx, playerID)
	if err != nil {
		return Tokens{}, err
	}
	return tokens, s.store.rotate(ctx, old, session)
}

// Authenticate trả phiên và người chơi của access token. Không kiểm tra ban.
func (s *Service) Authenticate(ctx context.Context, access string) (sessionID, playerID string, err error) {
	if access == "" {
		return "", "", ErrInvalidToken
	}
	if sessionID, playerID, err = s.store.byAccess(ctx, security.HashToken(access)); err != nil {
		return "", "", err
	}
	return sessionID, playerID, s.store.touch(ctx, sessionID)
}

// CheckSession trả ErrInvalidToken nếu phiên không phải của người chơi, đã đăng xuất, bị thu hồi hoặc hết hạn.
// Access token hết hạn không làm mất phiên. Không kiểm tra ban.
func (s *Service) CheckSession(ctx context.Context, playerID, sessionID string) error {
	if !httpx.IsUUID(sessionID) {
		return ErrInvalidToken
	}
	ok, err := s.store.alive(ctx, playerID, sessionID)
	if err != nil {
		return err
	}
	if !ok {
		return ErrInvalidToken
	}
	return nil
}

// checkPassword xác nhận mật khẩu hiện tại của người đã đăng nhập.
// Tài khoản chỉ đăng nhập bằng mạng xã hội chưa có mật khẩu nên không phải nhập.
func (s *Service) checkPassword(ctx context.Context, playerID, password string) error {
	hash, err := s.store.passwordHash(ctx, playerID)
	if err != nil || hash == "" {
		return err
	}
	key := "player_password:" + playerID
	if s.limiter.Hit(key, s.opts.Window) > s.opts.MaxFailures {
		return errRateLimited
	}
	if ok, err := security.VerifyPassword(password, hash); err != nil || !ok {
		return errCurrentPassword
	}
	s.limiter.Reset(key)
	return nil
}

// ChangePassword đổi (hoặc đặt lần đầu) mật khẩu và đăng xuất mọi thiết bị khác.
// Khách đặt mật khẩu thì thành tài khoản thường và được chọn username trong lần đó.
func (s *Service) ChangePassword(ctx context.Context, playerID, keepSession, current, next, username string) error {
	if err := security.CheckNewPassword("new_password", next); err != nil {
		return err
	}
	verified, err := s.store.passwordHash(ctx, playerID)
	if err != nil {
		return err
	}
	if err := s.checkPassword(ctx, playerID, current); err != nil {
		return err
	}
	hash, err := security.HashPassword(next)
	if err != nil {
		return err
	}
	return s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.players.LockForUpdate(ctx, playerID); err != nil {
			return err
		}
		// Mật khẩu có thể vừa được đặt lại sau lúc kiểm tra ở trên.
		latest, err := s.store.passwordHash(ctx, playerID)
		if err != nil {
			return err
		}
		if latest != verified {
			return errCurrentPassword
		}
		methods, err := s.store.methods(ctx, playerID, true)
		if err != nil {
			return err
		}
		if slices.Contains(methods, providerGuest) {
			if err := s.upgradeGuest(ctx, playerID, username); err != nil {
				return err
			}
		} else if username != "" {
			return fault.Validation("username", "only a guest account can choose a username")
		}
		if err := s.store.setPassword(ctx, playerID, hash); err != nil {
			return err
		}
		if err := s.store.deleteCodes(ctx, playerID); err != nil {
			return err
		}
		return s.store.deleteExcept(ctx, playerID, keepSession)
	})
}

// Sessions liệt kê thiết bị đang đăng nhập.
func (s *Service) Sessions(ctx context.Context, playerID, current string) ([]Session, error) {
	list, err := s.store.sessions(ctx, playerID)
	for i := range list {
		list[i].Current = list[i].ID == current
	}
	return list, err
}

// Revoke đăng xuất một thiết bị.
func (s *Service) Revoke(ctx context.Context, playerID, sessionID string) error {
	return s.store.deleteSession(ctx, playerID, sessionID)
}

// RevokeExcept đăng xuất mọi thiết bị trừ keep; keep rỗng là tất cả.
func (s *Service) RevokeExcept(ctx context.Context, playerID, keep string) error {
	return s.store.deleteExcept(ctx, playerID, keep)
}
