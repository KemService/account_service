// Package social cấu hình đăng nhập Google, Facebook, Apple và xác minh token của họ.
package social

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"time"
	"unicode"

	"github.com/jackc/pgx/v5"

	"github.com/KemService/account_service/internal/platform/fault"
	"github.com/KemService/account_service/internal/platform/postgres"
	"github.com/KemService/account_service/internal/platform/security"
)

// Các provider được hỗ trợ.
const (
	Google   = "google"
	Facebook = "facebook"
	Apple    = "apple"
)

var providers = []string{Google, Facebook, Apple}

const (
	maxClientIDs   = 10
	maxClientIDLen = 255
	maxSecretLen   = 255
	maxKeyLen      = 2048 // private key .p8 của Apple
)

// Identity là danh tính đã được provider xác nhận. Email chỉ có khi dùng được.
type Identity struct {
	Subject string
	Email   string
	// EmailVerified là provider bảo đảm người dùng sở hữu email; Facebook không bảo đảm.
	EmailVerified bool
	Name          string
	// ClientID là client ID (audience) mà token được cấp cho.
	ClientID string
}

// Provider là cấu hình của một provider; secret không bao giờ trả ra.
type Provider struct {
	Provider  string     `json:"provider"`
	Enabled   bool       `json:"enabled"`
	ClientIDs []string   `json:"client_ids"`
	HasSecret bool       `json:"has_secret"`
	TeamID    string     `json:"team_id"`
	KeyID     string     `json:"key_id"`
	UpdatedAt *time.Time `json:"updated_at"`

	secretEnc string
}

// Change là cấu hình mới. Secret nil là giữ nguyên, rỗng là xóa.
// Secret là App Secret của Facebook hoặc private key .p8 của Apple; TeamID và KeyID chỉ dùng cho Apple.
type Change struct {
	Enabled   bool
	ClientIDs []string
	Secret    *string
	TeamID    string
	KeyID     string
}

// Service là nghiệp vụ đăng nhập mạng xã hội.
type Service struct {
	db     *postgres.DB
	key    []byte
	client *http.Client
	keys   keyCache
}

// NewService tạo Service. key rỗng thì không lưu được secret; client nil dùng mặc định.
func NewService(db *postgres.DB, key []byte, client *http.Client) *Service {
	if client == nil {
		client = &http.Client{Timeout: 10 * time.Second}
	}
	return &Service{db: db, key: key, client: client}
}

// Known cho biết provider có được hỗ trợ không.
func Known(provider string) bool { return slices.Contains(providers, provider) }

const columns = `provider, enabled, client_ids, secret_enc, team_id, key_id, updated_at`

func scan(row pgx.Row) (Provider, error) {
	var p Provider
	err := row.Scan(&p.Provider, &p.Enabled, &p.ClientIDs, &p.secretEnc, &p.TeamID, &p.KeyID, &p.UpdatedAt)
	p.HasSecret = p.secretEnc != ""
	return p, err
}

// get trả cấu hình; chưa lưu lần nào là đang tắt.
func (s *Service) get(ctx context.Context, provider string) (Provider, error) {
	p, err := scan(s.db.Q(ctx).QueryRow(ctx, `SELECT `+columns+` FROM social_providers WHERE provider=$1`, provider))
	if postgres.NoRows(err) {
		return Provider{Provider: provider, ClientIDs: []string{}}, nil
	}
	return p, err
}

// List trả cấu hình của mọi provider.
func (s *Service) List(ctx context.Context) ([]Provider, error) {
	list := make([]Provider, 0, len(providers))
	for _, name := range providers {
		p, err := s.get(ctx, name)
		if err != nil {
			return nil, err
		}
		list = append(list, p)
	}
	return list, nil
}

func checkClientIDs(provider string, ids []string) ([]string, error) {
	out := []string{}
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" || slices.Contains(out, id) {
			continue
		}
		if len(id) > maxClientIDLen || strings.ContainsFunc(id, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) {
			return nil, fault.Validation("client_ids", "client IDs must be at most 255 characters without spaces")
		}
		out = append(out, id)
	}
	if len(out) > maxClientIDs {
		return nil, fault.Validation("client_ids", "at most 10 client IDs are allowed")
	}
	// Facebook cấp id người dùng riêng theo app, nên chỉ dùng một app.
	if provider == Facebook && len(out) > 1 {
		return nil, fault.Validation("client_ids", "Facebook supports exactly one App ID")
	}
	return out, nil
}

// Save ghi cấu hình một provider.
func (s *Service) Save(ctx context.Context, provider string, c Change) (Provider, error) {
	if !Known(provider) {
		return Provider{}, fault.Missing("provider")
	}
	ids, err := checkClientIDs(provider, c.ClientIDs)
	if err != nil {
		return Provider{}, err
	}
	if c.Enabled && len(ids) == 0 {
		return Provider{}, fault.Validation("client_ids", "add a client ID before enabling")
	}
	c.TeamID, c.KeyID = strings.TrimSpace(c.TeamID), strings.TrimSpace(c.KeyID)
	if err := checkAppleIDs(provider, c); err != nil {
		return Provider{}, err
	}
	var encrypted *string
	if c.Secret != nil {
		secret := strings.TrimSpace(*c.Secret)
		switch {
		case secret == "":
		case provider == Google:
			return Provider{}, fault.Validation("secret", "Google does not use a secret")
		case provider == Facebook && len(secret) > maxSecretLen:
			return Provider{}, fault.Validation("secret", "app secret is too long")
		case provider == Apple && !validAppleKey(secret):
			return Provider{}, fault.Validation("secret", "private key must be the content of the .p8 file from Apple")
		case len(s.key) == 0:
			return Provider{}, fault.Validation("secret", "set SECRETS_ENCRYPTION_KEY on the server before saving a secret")
		default:
			if secret, err = security.Encrypt(s.key, provider, secret); err != nil {
				return Provider{}, err
			}
		}
		encrypted = &secret
	}
	return scan(s.db.Q(ctx).QueryRow(ctx,
		`INSERT INTO social_providers (provider, enabled, client_ids, secret_enc, team_id, key_id)
		 VALUES ($1,$2,$3,COALESCE($4,''),$5,$6)
		 ON CONFLICT (provider) DO UPDATE SET enabled=EXCLUDED.enabled, client_ids=EXCLUDED.client_ids,
		 secret_enc=COALESCE($4, social_providers.secret_enc), team_id=EXCLUDED.team_id, key_id=EXCLUDED.key_id, updated_at=now() RETURNING `+columns,
		provider, c.Enabled, ids, encrypted, c.TeamID, c.KeyID))
}
