package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"errors"
	"fmt"
	"log/slog"
	"math/big"
	"strings"
	"time"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/httpx"
	"github.com/KemService/account_service/internal/platform/security"
	"github.com/KemService/account_service/internal/platform/validate"
)

const (
	codeTTL      = 10 * time.Minute
	codeCooldown = time.Minute
	codeAttempts = 5
	codesPerHour = 5
	// resetTimeout giới hạn việc gửi mã đặt lại chạy nền.
	resetTimeout = 30 * time.Second
)

// Mục đích của mã gửi qua email.
const (
	purposeVerify = "verify"
	purposeReset  = "reset"
)

var errCode = fault.New(fault.Invalid, fault.CodeInvalidCode, "the code is incorrect or has expired")

// Mailer gửi email.
type Mailer interface {
	// Ready trả lỗi nếu chưa gửi được mail.
	Ready(ctx context.Context) error
	Send(ctx context.Context, to, subject, body string) error
}

// ConfirmPassword kiểm tra mật khẩu hiện tại; tài khoản không có mật khẩu thì luôn qua.
func (s *Service) ConfirmPassword(ctx context.Context, playerID, password string) error {
	return s.checkPassword(ctx, playerID, password)
}

func newCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		return "", fmt.Errorf("generate code: %w", err)
	}
	return fmt.Sprintf("%06d", n.Int64()), nil
}

func codeHash(playerID, code string) string { return security.HashToken(playerID + ":" + code) }

// sendCode tạo mã mới, thay mã cũ, rồi gửi. Gửi quá dày trả RATE_LIMITED.
func (s *Service) sendCode(ctx context.Context, playerID, purpose, email, subject, intro string) error {
	if s.limiter.Hit("email_code:"+purpose+":"+playerID, time.Hour) > codesPerHour {
		return errRateLimited
	}
	code, err := newCode()
	if err != nil {
		return err
	}
	hash := codeHash(playerID, code)
	issued, err := s.store.issueCode(ctx, playerID, purpose, email, hash, codeTTL, codeCooldown)
	if err != nil {
		return err
	}
	if !issued {
		return errRateLimited
	}
	body := fmt.Sprintf("%s\n\nYour code is: %s\n\nIt expires in %d minutes. If you did not ask for it, ignore this email.",
		intro, code, int(codeTTL.Minutes()))
	if err := s.mailer.Send(ctx, email, subject, body); err != nil {
		// Thư không đi thì bỏ mã để người chơi thử lại được ngay.
		if cleanup := s.store.consumeCode(ctx, playerID, purpose, hash); cleanup != nil && !errors.Is(cleanup, errCode) {
			slog.Warn("delete unsent code failed", "error", cleanup.Error())
		}
		return err
	}
	return nil
}

// checkCode tính một lần thử rồi so mã; trả email đã nhận mã và băm của mã.
// Không gọi trong transaction, để lần thử sai không bị rollback.
func (s *Service) checkCode(ctx context.Context, playerID, purpose, code string) (email, hash string, err error) {
	email, stored, err := s.store.attemptCode(ctx, playerID, purpose, codeAttempts)
	if err != nil {
		return "", "", err
	}
	hash = codeHash(playerID, strings.TrimSpace(code))
	if subtle.ConstantTimeCompare([]byte(hash), []byte(stored)) != 1 {
		return "", "", errCode
	}
	return email, hash, nil
}

// RequestVerification gửi mã xác minh đến email trong hồ sơ.
// Yêu cầu mật khẩu vì email đã xác minh đặt lại được mật khẩu.
func (s *Service) RequestVerification(ctx context.Context, playerID, password string) error {
	if err := s.limitIP(ctx); err != nil {
		return err
	}
	p, err := s.players.Get(ctx, playerID)
	if err != nil {
		return err
	}
	if p.Email == "" {
		return fault.Validation("email", "add an email to your profile first")
	}
	if p.EmailVerified {
		return nil
	}
	if err := s.checkPassword(ctx, playerID, password); err != nil {
		return err
	}
	if err := s.mailer.Ready(ctx); err != nil {
		return err
	}
	return s.sendCode(ctx, playerID, purposeVerify, p.Email, "Verify your email",
		"Enter this code in the game to verify your email.")
}

// VerifyEmail đánh dấu email đã xác minh bằng mã đã gửi.
func (s *Service) VerifyEmail(ctx context.Context, playerID, code string) error {
	if err := s.limitIP(ctx); err != nil {
		return err
	}
	email, hash, err := s.checkCode(ctx, playerID, purposeVerify, code)
	if err != nil {
		return err
	}
	return s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.store.consumeCode(ctx, playerID, purposeVerify, hash); err != nil {
			return err
		}
		ok, err := s.players.MarkEmailVerified(ctx, playerID, email)
		if err == nil && !ok {
			return errCode // email đã đổi sau khi gửi mã
		}
		return err
	})
}

// ForgotPassword gửi mã đặt lại nếu email đã xác minh thuộc một tài khoản có mật khẩu.
// Việc tra cứu và gửi chạy nền để phản hồi không cho biết email có tồn tại hay không.
func (s *Service) ForgotPassword(ctx context.Context, email string) error {
	if err := s.limitIP(ctx); err != nil {
		return err
	}
	email, err := validate.Email(email, true)
	if err != nil {
		return err
	}
	// Giới hạn theo địa chỉ, áp dụng cả khi không có tài khoản nào.
	if s.limiter.Hit("password_forgot:"+strings.ToLower(email), time.Hour) > codesPerHour {
		return errRateLimited
	}
	if err := s.mailer.Ready(ctx); err != nil {
		return err
	}
	requestID := httpx.RequestID(ctx)
	background, cancel := context.WithTimeout(context.WithoutCancel(ctx), resetTimeout)
	go func() {
		defer cancel()
		err := s.sendReset(background, email)
		var expected *fault.Error
		if err != nil && !errors.As(err, &expected) {
			slog.Error("send password reset failed", "request_id", requestID, "error", err.Error())
		}
	}()
	return nil
}

func (s *Service) sendReset(ctx context.Context, email string) error {
	p, err := s.players.FindByVerifiedEmail(ctx, email)
	if err != nil || p.ArchivedAt != nil {
		return err
	}
	hash, err := s.store.passwordHash(ctx, p.ID)
	if err != nil || hash == "" {
		return err
	}
	return s.sendCode(ctx, p.ID, purposeReset, p.Email, "Reset your password",
		fmt.Sprintf("Someone asked to reset the password of your account. Your username is %s.", p.Username))
}

// ResetPassword đặt mật khẩu mới bằng mã đã gửi và đăng xuất mọi thiết bị.
func (s *Service) ResetPassword(ctx context.Context, email, code, next string) error {
	if err := s.limitIP(ctx); err != nil {
		return err
	}
	if err := security.CheckNewPassword("new_password", next); err != nil {
		return err
	}
	p, err := s.players.FindByVerifiedEmail(ctx, strings.TrimSpace(email))
	var missing *fault.Error
	if errors.As(err, &missing) && missing.Kind == fault.NotFound {
		return errCode
	}
	if err != nil {
		return err
	}
	sentTo, hash, err := s.checkCode(ctx, p.ID, purposeReset, code)
	if err != nil {
		return err
	}
	if !strings.EqualFold(sentTo, p.Email) {
		return errCode
	}
	password, err := security.HashPassword(next)
	if err != nil {
		return err
	}
	err = s.db.InTx(ctx, func(ctx context.Context) error {
		if err := s.players.LockForUpdate(ctx, p.ID); err != nil {
			return err
		}
		if err := s.store.consumeCode(ctx, p.ID, purposeReset, hash); err != nil {
			return err
		}
		if err := s.store.setPassword(ctx, p.ID, password); err != nil {
			return err
		}
		if err := s.store.deleteCodes(ctx, p.ID); err != nil {
			return err
		}
		return s.store.deleteExcept(ctx, p.ID, "")
	})
	if err != nil {
		return err
	}
	// Người vừa đặt lại được đăng nhập ngay, không bị các lần thử sai trước đó chặn.
	s.limiter.Reset("player_login:" + p.Username + ":" + httpx.ClientFrom(ctx).IP)
	s.limiter.Reset("player_password:" + p.ID)
	return nil
}
