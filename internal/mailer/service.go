// Package mailer cấu hình máy chủ SMTP và gửi email.
package mailer

import (
	"context"
	"errors"
	"log/slog"
	"net/textproto"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/postgres"
	"github.com/KemService/account_service/internal/platform/security"
	"github.com/KemService/account_service/internal/platform/validate"
)

// Cách mã hóa kết nối SMTP.
const (
	StartTLS = "starttls"
	TLS      = "tls"
	None     = "none"
)

// secretLabel gắn bản mã với mật khẩu SMTP.
const secretLabel = "smtp"

var errUnavailable = fault.New(fault.Unavailable, fault.CodeServiceUnavailable, "email is not available right now, try again later")

// Settings là cấu hình SMTP; mật khẩu không bao giờ trả ra.
type Settings struct {
	Enabled     bool      `json:"enabled"`
	Host        string    `json:"host"`
	Port        int       `json:"port"`
	Security    string    `json:"security"`
	Username    string    `json:"username"`
	HasPassword bool      `json:"has_password"`
	FromAddress string    `json:"from_address"`
	FromName    string    `json:"from_name"`
	UpdatedAt   time.Time `json:"updated_at"`

	passwordEnc string
}

// Change là cấu hình mới. Password nil là giữ nguyên, rỗng là xóa.
type Change struct {
	Enabled     bool    `json:"enabled"`
	Host        string  `json:"host"`
	Port        int     `json:"port"`
	Security    string  `json:"security"`
	Username    string  `json:"username"`
	Password    *string `json:"password"`
	FromAddress string  `json:"from_address"`
	FromName    string  `json:"from_name"`
}

// Service lưu cấu hình SMTP và gửi mail.
type Service struct {
	db  *postgres.DB
	key []byte
}

// NewService tạo Service. key rỗng thì không lưu được mật khẩu.
func NewService(db *postgres.DB, key []byte) *Service { return &Service{db: db, key: key} }

const columns = `enabled, host, port, security, username, password_enc, from_address, from_name, updated_at`

func scan(row pgx.Row) (Settings, error) {
	var v Settings
	err := row.Scan(&v.Enabled, &v.Host, &v.Port, &v.Security, &v.Username, &v.passwordEnc, &v.FromAddress, &v.FromName, &v.UpdatedAt)
	v.HasPassword = v.passwordEnc != ""
	return v, err
}

// Get trả cấu hình hiện tại.
func (s *Service) Get(ctx context.Context) (Settings, error) {
	return scan(s.db.Q(ctx).QueryRow(ctx, `SELECT `+columns+` FROM smtp_settings`))
}

func (c *Change) validate() error {
	c.Host, c.Username = strings.TrimSpace(c.Host), strings.TrimSpace(c.Username)
	c.FromAddress, c.FromName = strings.TrimSpace(c.FromAddress), strings.TrimSpace(c.FromName)
	if len(c.Host) > 253 || strings.ContainsFunc(c.Host, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
		return fault.Validation("host", "host must be a server name or IP address")
	}
	if c.Port < 1 || c.Port > 65535 {
		return fault.Validation("port", "port must be between 1 and 65535")
	}
	if !slices.Contains([]string{StartTLS, TLS, None}, c.Security) {
		return fault.Validation("security", "security must be starttls, tls or none")
	}
	if len(c.Username) > 255 {
		return fault.Validation("username", "username is too long")
	}
	if utf8.RuneCountInString(c.FromName) > 64 || strings.ContainsFunc(c.FromName, unicode.IsControl) {
		return fault.Validation("from_name", "sender name must be at most 64 characters without control characters")
	}
	if _, err := validate.Email(c.FromAddress, false); err != nil {
		return fault.Validation("from_address", "sender address must be a valid email address")
	}
	if c.Enabled && c.Host == "" {
		return fault.Validation("host", "add a host before enabling")
	}
	if c.Enabled && c.FromAddress == "" {
		return fault.Validation("from_address", "add a sender address before enabling")
	}
	return nil
}

// Save ghi cấu hình.
func (s *Service) Save(ctx context.Context, c Change) (Settings, error) {
	if err := c.validate(); err != nil {
		return Settings{}, err
	}
	var encrypted *string
	if c.Password != nil {
		secret := *c.Password
		switch {
		case secret == "":
		case len(secret) > 512:
			return Settings{}, fault.Validation("password", "password is too long")
		case len(s.key) == 0:
			return Settings{}, fault.Validation("password", "set SECRETS_ENCRYPTION_KEY on the server before saving a password")
		default:
			var err error
			if secret, err = security.Encrypt(s.key, secretLabel, secret); err != nil {
				return Settings{}, err
			}
		}
		encrypted = &secret
	}
	var out Settings
	err := s.db.InTx(ctx, func(ctx context.Context) error {
		old, err := scan(s.db.Q(ctx).QueryRow(ctx, `SELECT `+columns+` FROM smtp_settings FOR UPDATE`))
		if err != nil {
			return err
		}
		// Không gửi mật khẩu đã lưu đến một máy chủ khác.
		if c.Password == nil && old.HasPassword && !strings.EqualFold(old.Host, c.Host) {
			return fault.Validation("password", "enter the password again when changing the host")
		}
		out, err = scan(s.db.Q(ctx).QueryRow(ctx,
			`UPDATE smtp_settings SET enabled=$1, host=$2, port=$3, security=$4, username=$5,
			 password_enc=COALESCE($6,password_enc), from_address=$7, from_name=$8, updated_at=now() RETURNING `+columns,
			c.Enabled, c.Host, c.Port, c.Security, c.Username, encrypted, c.FromAddress, c.FromName))
		return err
	})
	return out, err
}

// Ready trả SERVICE_UNAVAILABLE nếu chưa bật gửi mail.
func (s *Service) Ready(ctx context.Context) error {
	v, err := s.Get(ctx)
	if err == nil && !v.Enabled {
		return errUnavailable
	}
	return err
}

// Send gửi một email văn bản. Lỗi của máy chủ mail trả SERVICE_UNAVAILABLE.
func (s *Service) Send(ctx context.Context, to, subject, body string) error {
	v, err := s.Get(ctx)
	if err != nil {
		return err
	}
	if !v.Enabled {
		return errUnavailable
	}
	if err := s.deliver(ctx, v, to, subject, body); err != nil {
		// Phản hồi của máy chủ mail có thể chứa địa chỉ người nhận nên chỉ ghi mã.
		reason := err.Error()
		var reply *textproto.Error
		if errors.As(err, &reply) {
			reason = "SMTP status " + itoa(reply.Code)
		}
		slog.Error("send email failed", "error", reason)
		return errUnavailable
	}
	return nil
}
