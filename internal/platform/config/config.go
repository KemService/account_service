// Package config đọc cấu hình từ biến môi trường.
package config

import (
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/KemService/account_service/internal/platform/security"
)

// Config là cấu hình của dịch vụ.
type Config struct {
	DatabaseURL    string
	MigrateOnStart bool

	PublicAddr   string
	AdminAddr    string
	InternalAddr string

	// Địa chỉ gốc bên ngoài của API: hiển thị trên trang Admin và ghép URL trạng thái xóa dữ liệu.
	PublicAPIURL   string
	InternalAPIURL string

	TrustProxy  bool
	CORSOrigins []string

	AccessTTL  time.Duration
	RefreshTTL time.Duration
	// ArchiveRetention là thời gian lưu trữ tối thiểu trước khi admin được xóa hẳn tài khoản.
	ArchiveRetention time.Duration
	LoginMaxFailures int
	LoginWindow      time.Duration
	IPPerMinute      int

	AdminInitUser     string
	AdminInitPassword string
	AdminSessionTTL   time.Duration
	AdminCookieSecure bool
	AdminWebDir       string

	// SecretsKey mã hóa secret cần đọc lại (Facebook App Secret); rỗng là không lưu được.
	SecretsKey []byte
	// OutboundHTTP gọi Google, Facebook, Apple; nil là mặc định. Test dùng để giả lập.
	OutboundHTTP *http.Client

	LogLevel string
}

// Load đọc và kiểm tra cấu hình.
func Load() (*Config, error) {
	var errs []error
	str := func(key, fallback string) string {
		if v := strings.TrimSpace(os.Getenv(key)); v != "" {
			return v
		}
		return fallback
	}
	num := func(key string, fallback int) int {
		v := str(key, "")
		if v == "" {
			return fallback
		}
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 1_000_000 {
			errs = append(errs, fmt.Errorf("%s must be a positive integer", key))
		}
		return n
	}
	flag := func(key string, fallback bool) bool {
		v := str(key, "")
		if v == "" {
			return fallback
		}
		b, err := strconv.ParseBool(v)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s must be true or false", key))
		}
		return b
	}

	url := func(key, fallback string) string {
		return strings.TrimRight(str(key, fallback), "/")
	}

	c := &Config{
		DatabaseURL:    str("DATABASE_URL", ""),
		MigrateOnStart: flag("DB_MIGRATE_ON_START", true),
		PublicAddr:     str("PUBLIC_ADDR", ":8090"),
		// Admin và internal mặc định chỉ nghe trên máy cục bộ.
		AdminAddr:    str("ADMIN_ADDR", "127.0.0.1:8091"),
		InternalAddr: str("INTERNAL_ADDR", "127.0.0.1:8092"),
		TrustProxy:   flag("TRUST_PROXY_HEADERS", false),

		PublicAPIURL:   url("PUBLIC_API_URL", "http://localhost:8090"),
		InternalAPIURL: url("INTERNAL_API_URL", "http://localhost:8092"),

		AccessTTL:        time.Duration(num("ACCESS_TOKEN_TTL_MIN", 60)) * time.Minute,
		RefreshTTL:       time.Duration(num("REFRESH_TOKEN_TTL_DAYS", 30)) * 24 * time.Hour,
		ArchiveRetention: time.Duration(num("ACCOUNT_ARCHIVE_DAYS", 30)) * 24 * time.Hour,
		LoginMaxFailures: num("LOGIN_MAX_FAILURES", 5),
		LoginWindow:      time.Duration(num("LOGIN_WINDOW_SEC", 900)) * time.Second,
		IPPerMinute:      num("RATE_LIMIT_IP_PER_MIN", 30),

		AdminInitUser: str("ADMIN_INIT_USER", "admin"),
		// Mật khẩu giữ nguyên khoảng trắng.
		AdminInitPassword: os.Getenv("ADMIN_INIT_PASSWORD"),
		AdminSessionTTL:   time.Duration(num("ADMIN_SESSION_TTL_MIN", 720)) * time.Minute,
		AdminCookieSecure: flag("ADMIN_COOKIE_SECURE", false),
		AdminWebDir:       str("ADMIN_WEB_DIR", "web/admin/dist"),

		LogLevel: str("LOG_LEVEL", "info"),
	}
	if v := str("SECRETS_ENCRYPTION_KEY", ""); v != "" {
		key, err := base64.StdEncoding.DecodeString(v)
		if err != nil || len(key) != security.SecretKeySize {
			errs = append(errs, errors.New("SECRETS_ENCRYPTION_KEY must be 32 bytes in base64"))
		}
		c.SecretsKey = key
	}
	for _, o := range strings.Split(str("CORS_ALLOWED_ORIGINS", ""), ",") {
		if o = strings.TrimSpace(o); o != "" {
			c.CORSOrigins = append(c.CORSOrigins, o)
		}
	}
	if c.DatabaseURL == "" {
		errs = append(errs, errors.New("DATABASE_URL is required"))
	}
	return c, errors.Join(errs...)
}
