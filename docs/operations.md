# Vận hành

Dành cho người cài đặt, cấu hình và giữ dịch vụ chạy. Thao tác hằng ngày trên trang Admin nằm ở [docs/admin.md](admin.md).

| Cần làm | Đọc |
|---|---|
| Cài và chạy lần đầu | [Cài đặt](operations/install.md) |
| Tra biến môi trường | [Cấu hình](operations/configuration.md) |
| Đưa ra Internet, sao lưu, theo dõi | [Triển khai](operations/deployment.md) |
| Chịu tải lớn hơn | [Mở rộng](operations/scaling.md) |
| Nâng bản mới trên database cũ | [Nâng cấp database cũ](#nâng-cấp-database-cũ) |

## Nâng cấp database cũ

Schema nằm trong `migrations/001_init.sql` và chỉ chạy trên database trống. Database tạo trước khi có tính năng xóa tài khoản, đăng nhập khách, xác minh email version của `user_data` hoặc data token cần chạy một lần, trước khi khởi động bản mới:

```sql
BEGIN;
CREATE TABLE IF NOT EXISTS social_providers (
    provider   text PRIMARY KEY CHECK (provider IN ('google', 'facebook', 'apple')),
    enabled    boolean NOT NULL DEFAULT false,
    client_ids text[] NOT NULL DEFAULT '{}',
    secret_enc text NOT NULL DEFAULT '',
    updated_at timestamptz NOT NULL DEFAULT now()
);
ALTER TABLE social_providers
    ADD COLUMN IF NOT EXISTS team_id text NOT NULL DEFAULT '',
    ADD COLUMN IF NOT EXISTS key_id  text NOT NULL DEFAULT '';
ALTER TABLE players ADD COLUMN IF NOT EXISTS archived_at timestamptz;
CREATE INDEX IF NOT EXISTS players_archived_idx ON players (archived_at) WHERE archived_at IS NOT NULL;
CREATE TABLE IF NOT EXISTS data_deletions (
    code       text PRIMARY KEY,
    player_id  uuid REFERENCES players (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS data_deletions_player_idx ON data_deletions (player_id);
ALTER TABLE players ADD COLUMN IF NOT EXISTS is_guest boolean NOT NULL DEFAULT false;
CREATE TABLE IF NOT EXISTS app_settings (
    id                   boolean PRIMARY KEY DEFAULT true CHECK (id),
    guest_login_enabled  boolean NOT NULL DEFAULT false,
    account_archive_days integer NOT NULL DEFAULT 30 CHECK (account_archive_days BETWEEN 1 AND 3650),
    updated_at           timestamptz NOT NULL DEFAULT now()
);
INSERT INTO app_settings DEFAULT VALUES ON CONFLICT DO NOTHING;
ALTER TABLE players ADD COLUMN IF NOT EXISTS email_verified_at timestamptz;
DROP INDEX IF EXISTS players_email_uq;
CREATE UNIQUE INDEX players_email_uq ON players (lower(email)) WHERE email <> '' AND email_verified_at IS NOT NULL;
CREATE INDEX IF NOT EXISTS players_email_idx ON players (lower(email)) WHERE email <> '';
CREATE TABLE IF NOT EXISTS email_codes (
    player_id  uuid NOT NULL REFERENCES players (id) ON DELETE CASCADE,
    purpose    text NOT NULL CHECK (purpose IN ('verify', 'reset')),
    email      text NOT NULL,
    code_hash  text NOT NULL,
    attempts   integer NOT NULL DEFAULT 0,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (player_id, purpose)
);
CREATE TABLE IF NOT EXISTS smtp_settings (
    id           boolean PRIMARY KEY DEFAULT true CHECK (id),
    enabled      boolean NOT NULL DEFAULT false,
    host         text NOT NULL DEFAULT '',
    port         integer NOT NULL DEFAULT 587 CHECK (port BETWEEN 1 AND 65535),
    security     text NOT NULL DEFAULT 'starttls' CHECK (security IN ('starttls', 'tls', 'none')),
    username     text NOT NULL DEFAULT '',
    password_enc text NOT NULL DEFAULT '',
    from_address text NOT NULL DEFAULT '',
    from_name    text NOT NULL DEFAULT '',
    updated_at   timestamptz NOT NULL DEFAULT now()
);
INSERT INTO smtp_settings DEFAULT VALUES ON CONFLICT DO NOTHING;
ALTER TABLE player_game_data ADD COLUMN IF NOT EXISTS version bigint NOT NULL DEFAULT 1;
CREATE TABLE IF NOT EXISTS data_tokens (
    token_hash text PRIMARY KEY,
    player_id  uuid NOT NULL REFERENCES players (id) ON DELETE CASCADE,
    game_id    uuid NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    session_id uuid REFERENCES player_sessions (id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS data_tokens_expires_idx ON data_tokens (expires_at);
CREATE INDEX IF NOT EXISTS data_tokens_player_idx ON data_tokens (player_id);
CREATE INDEX IF NOT EXISTS data_tokens_session_idx ON data_tokens (session_id);
COMMIT;
```
