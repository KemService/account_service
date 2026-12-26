CREATE TABLE players (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    username     text NOT NULL,
    display_name text NOT NULL DEFAULT '',
    email        text NOT NULL DEFAULT '',
    -- Thời điểm người chơi chứng minh sở hữu email; NULL là chưa xác minh.
    email_verified_at timestamptz,
    created_at   timestamptz NOT NULL DEFAULT now(),
    -- Thời điểm bị lưu trữ do người chơi yêu cầu xóa; NULL là đang hoạt động.
    archived_at  timestamptz,
    -- Tài khoản khách: chỉ đăng nhập bằng guest token, chưa đặt mật khẩu hay liên kết mạng xã hội.
    is_guest     boolean NOT NULL DEFAULT false,
    CONSTRAINT players_username_format CHECK (username ~ '^[a-z0-9_.]{3,32}$')
);
CREATE UNIQUE INDEX players_username_uq ON players (username);
-- Chỉ email đã xác minh mới phải duy nhất.
CREATE UNIQUE INDEX players_email_uq ON players (lower(email)) WHERE email <> '' AND email_verified_at IS NOT NULL;
CREATE INDEX players_email_idx ON players (lower(email)) WHERE email <> '';
CREATE INDEX players_archived_idx ON players (archived_at) WHERE archived_at IS NOT NULL;

-- Yêu cầu xóa dữ liệu từ Facebook. player_id NULL là đã xử lý xong.
CREATE TABLE data_deletions (
    code       text PRIMARY KEY,
    player_id  uuid REFERENCES players (id) ON DELETE SET NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX data_deletions_player_idx ON data_deletions (player_id);

-- Mỗi cách đăng nhập một dòng. Với provider 'password', subject là id người chơi.
CREATE TABLE player_credentials (
    player_id   uuid NOT NULL REFERENCES players (id) ON DELETE CASCADE,
    provider    text NOT NULL,
    subject     text NOT NULL,
    secret_hash text NOT NULL DEFAULT '',
    PRIMARY KEY (player_id, provider),
    UNIQUE (provider, subject)
);

-- Cấu hình đăng nhập mạng xã hội; secret_enc là secret đã mã hóa, không lưu bản rõ:
-- App Secret của Facebook, hoặc private key .p8 của Apple (dùng cùng team_id và key_id).
CREATE TABLE social_providers (
    provider   text PRIMARY KEY CHECK (provider IN ('google', 'facebook', 'apple')),
    enabled    boolean NOT NULL DEFAULT false,
    client_ids text[] NOT NULL DEFAULT '{}',
    secret_enc text NOT NULL DEFAULT '',
    team_id    text NOT NULL DEFAULT '',
    key_id     text NOT NULL DEFAULT '',
    updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE player_sessions (
    id                 uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    player_id          uuid NOT NULL REFERENCES players (id) ON DELETE CASCADE,
    access_hash        text NOT NULL UNIQUE,
    refresh_hash       text NOT NULL UNIQUE,
    access_expires_at  timestamptz NOT NULL,
    refresh_expires_at timestamptz NOT NULL,
    ip                 text NOT NULL DEFAULT '',
    user_agent         text NOT NULL DEFAULT '',
    created_at         timestamptz NOT NULL DEFAULT now(),
    last_used_at       timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX player_sessions_player_idx ON player_sessions (player_id);

CREATE TABLE games (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    code       text NOT NULL UNIQUE,
    name       text NOT NULL,
    active     boolean NOT NULL DEFAULT true,
    -- Giới hạn kích thước user_data (KB) của mỗi người chơi trong game.
    max_user_data_kb integer NOT NULL DEFAULT 512 CHECK (max_user_data_kb BETWEEN 1 AND 1024),
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE player_game_data (
    player_id  uuid NOT NULL REFERENCES players (id) ON DELETE CASCADE,
    game_id    uuid NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    user_data  jsonb NOT NULL DEFAULT '{}'::jsonb,
    -- Tăng 1 sau mỗi lần ghi; lần ghi mang version cũ bị từ chối.
    version    bigint NOT NULL DEFAULT 1,
    updated_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (player_id, game_id),
    CONSTRAINT player_game_data_object CHECK (jsonb_typeof(user_data) = 'object')
);

-- Token đọc user_data và ghi một lần; chỉ lưu băm, xóa khi đã ghi hoặc hết hạn.
CREATE TABLE data_tokens (
    token_hash text PRIMARY KEY,
    player_id  uuid NOT NULL REFERENCES players (id) ON DELETE CASCADE,
    game_id    uuid NOT NULL REFERENCES games (id) ON DELETE CASCADE,
    -- Phiên đã tạo token, mất phiên thì mất token; NULL là do dịch vụ tạo.
    session_id uuid REFERENCES player_sessions (id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX data_tokens_expires_idx ON data_tokens (expires_at);
CREATE INDEX data_tokens_player_idx ON data_tokens (player_id);
CREATE INDEX data_tokens_session_idx ON data_tokens (session_id);

CREATE TABLE admin_users (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    username      text NOT NULL,
    password_hash text NOT NULL,
    display_name  text NOT NULL DEFAULT '',
    email         text NOT NULL DEFAULT '',
    is_root       boolean NOT NULL DEFAULT false,
    status        text NOT NULL DEFAULT 'pending',
    can_read      boolean NOT NULL DEFAULT false,
    can_write     boolean NOT NULL DEFAULT false,
    can_manage_keys boolean NOT NULL DEFAULT false,
    created_at    timestamptz NOT NULL DEFAULT now(),
    last_login_at timestamptz,
    CONSTRAINT admin_users_status CHECK (status IN ('pending', 'active', 'disabled')),
    CONSTRAINT admin_users_write_implies_read CHECK (NOT can_write OR can_read),
    CONSTRAINT admin_users_root CHECK (NOT is_root OR (status = 'active' AND can_read AND can_write)),
    CONSTRAINT admin_users_root_keys CHECK (NOT is_root OR can_manage_keys)
);
CREATE UNIQUE INDEX admin_users_username_uq ON admin_users (lower(username));
CREATE UNIQUE INDEX admin_users_email_uq ON admin_users (lower(email)) WHERE email <> '';
CREATE UNIQUE INDEX admin_users_single_root_uq ON admin_users (is_root) WHERE is_root;

CREATE TABLE admin_sessions (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    admin_id     uuid NOT NULL REFERENCES admin_users (id) ON DELETE CASCADE,
    token_hash   text NOT NULL UNIQUE,
    expires_at   timestamptz NOT NULL,
    ip           text NOT NULL DEFAULT '',
    user_agent   text NOT NULL DEFAULT '',
    created_at   timestamptz NOT NULL DEFAULT now(),
    last_used_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX admin_sessions_admin_idx ON admin_sessions (admin_id);

-- game_id NULL là ban toàn cục; expires_at NULL là vĩnh viễn.
CREATE TABLE bans (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    player_id  uuid NOT NULL REFERENCES players (id) ON DELETE CASCADE,
    game_id    uuid REFERENCES games (id) ON DELETE CASCADE,
    reason     text NOT NULL,
    note       text NOT NULL DEFAULT '',
    expires_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    created_by text NOT NULL,
    lifted_at  timestamptz,
    lifted_by  text NOT NULL DEFAULT ''
);
CREATE INDEX bans_player_idx ON bans (player_id);

CREATE TABLE audit_logs (
    id          bigserial PRIMARY KEY,
    actor_id    text NOT NULL DEFAULT '',
    actor_name  text NOT NULL DEFAULT '',
    action      text NOT NULL,
    target_type text NOT NULL,
    target_id   text NOT NULL DEFAULT '',
    details     jsonb NOT NULL DEFAULT '{}'::jsonb,
    ip          text NOT NULL DEFAULT '',
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_logs_created_idx ON audit_logs (created_at DESC);

-- Secret của dịch vụ gọi /internal; chỉ lưu băm.
CREATE TABLE service_keys (
    id          uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    name        text NOT NULL,
    description text NOT NULL DEFAULT '',
    key_hash    text NOT NULL UNIQUE,
    active      boolean NOT NULL DEFAULT true,
    created_at  timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX service_keys_created_idx ON service_keys (created_at DESC, id);

-- Cấu hình đổi được trên trang Admin; luôn đúng một dòng.
CREATE TABLE app_settings (
    id                   boolean PRIMARY KEY DEFAULT true CHECK (id),
    guest_login_enabled  boolean NOT NULL DEFAULT false,
    account_archive_days integer NOT NULL DEFAULT 30 CHECK (account_archive_days BETWEEN 1 AND 3650),
    updated_at           timestamptz NOT NULL DEFAULT now()
);
INSERT INTO app_settings DEFAULT VALUES;

-- Mã 6 số đã gửi qua email; mỗi người mỗi mục đích một mã còn hiệu lực. Chỉ lưu băm.
CREATE TABLE email_codes (
    player_id  uuid NOT NULL REFERENCES players (id) ON DELETE CASCADE,
    purpose    text NOT NULL CHECK (purpose IN ('verify', 'reset')),
    email      text NOT NULL,
    code_hash  text NOT NULL,
    attempts   integer NOT NULL DEFAULT 0,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (player_id, purpose)
);

-- Máy chủ gửi mail; password_enc là mật khẩu đã mã hóa. Luôn đúng một dòng.
CREATE TABLE smtp_settings (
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
INSERT INTO smtp_settings DEFAULT VALUES;
