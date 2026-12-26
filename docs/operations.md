# Vận hành và phát triển

## Cấu hình

Biến môi trường được liệt kê trong [`.env.example`](../.env.example). Khi chạy ngoài Docker còn có `DATABASE_URL`, `PUBLIC_ADDR`, `ADMIN_ADDR`, `INTERNAL_ADDR`, `ADMIN_WEB_DIR`, `DB_MIGRATE_ON_START`.

`PUBLIC_API_URL` và `INTERNAL_API_URL` là địa chỉ gốc hiển thị ở trang **API URLs** (mọi admin đã duyệt đều xem được); `PUBLIC_API_URL` còn dùng cho URL trạng thái xóa dữ liệu gửi Facebook. Đặt khi dùng tên miền, reverse proxy hoặc khi dịch vụ gọi từ máy khác; hai biến này không đổi cổng nghe. Chạy ngoài Docker mà không đặt thì mặc định là `http://localhost:8090` và `http://localhost:8092`.

## Tài khoản Admin

- Với người chơi, admin chỉ xem hồ sơ và game data; quyền ghi dùng để ban/gỡ ban, đăng xuất phiên, khôi phục hoặc xóa hẳn tài khoản lưu trữ, và quản lý game.
- Root được tạo lần đầu từ `ADMIN_INIT_*`; đổi mật khẩu trong **My account**.
- Admin mới tự đăng ký, ở trạng thái `pending` cho đến khi root duyệt. Từ chối là xóa.
- Tài khoản đã duyệt có quyền đọc; root bật thêm quyền ghi, hoặc khóa tài khoản.
- **Can manage service keys and social login** là quyền riêng, chỉ root cấp. Quyền ghi không bao gồm nó; không có quyền này thì không thấy trang Service keys và Social login.

## Xóa tài khoản người chơi

Người chơi yêu cầu xóa trong game thì tài khoản bị **lưu trữ**: không đăng nhập được, còn nguyên dữ liệu, username và email. Thời điểm lưu trữ nằm ở cột `players.archived_at`.

- **Khôi phục**: người chơi liên hệ hỗ trợ; sau khi xác minh đúng chủ tài khoản, mở người chơi trong **Management → Archived accounts** và chọn **Restore**.
- **Xóa hẳn**: ở trang **Archived accounts**, bật **Ready to delete only** (lâu nhất ở đầu), mở từng người chơi và chọn **Delete permanently**. Chỉ xóa được sau số ngày đặt ở **Administration → Config** (mặc định 30).
- Không có tác vụ tự xóa. App Store yêu cầu xóa thật chứ không chỉ khóa, nên cần kiểm tra danh sách này định kỳ.
- Xóa hẳn mất cả lệnh ban: người bị ban đăng ký lại được bằng cùng tài khoản mạng xã hội.
- Nhật ký thao tác vẫn giữ id người chơi. Dữ liệu theo `user_id` ở Matchmaking hoặc dịch vụ khác không tự xóa theo.

## Trang Config

**Administration → Config** (cần quyền **Can manage service keys and social login**), có hiệu lực ngay:

- **Guest login:** cho tạo tài khoản khách mới, mặc định tắt. Tắt thì khách cũ vẫn đăng nhập được. Khách bị ban tạo được tài khoản khách mới, chỉ có giới hạn tần suất theo IP; tắt nếu bị lạm dụng. Tài khoản khách bỏ hoang không tự xóa.
- **Account deletion:** số ngày giữ tài khoản lưu trữ trước khi được xóa hẳn (1–3650). Đổi số này áp dụng cả cho tài khoản đã lưu trữ. Biến `ACCOUNT_ARCHIVE_DAYS` cũ không còn dùng.

## Gửi email

Cấu hình ở **Administration → Email** (cần quyền **Can manage service keys and social login**), có hiệu lực ngay. Dùng để gửi mã xác minh email và mã đặt lại mật khẩu.

- Nhập host, port, kiểu mã hóa, username, password và địa chỉ người gửi, bấm **Save**, rồi dùng **Send a test email** trước khi bật **Send email**.
- Password được mã hóa bằng `SECRETS_ENCRYPTION_KEY`; đặt biến này trước khi lưu. Đổi host thì phải nhập lại password.
- Kiểu **None** không mã hóa, chỉ dùng cho relay nội bộ không cần đăng nhập.
- Máy chủ cần kết nối ra được máy chủ SMTP.

## Đăng nhập mạng xã hội

Bật ở **Administration → Social login** (cần quyền **Can manage service keys and social login**). Thay đổi có hiệu lực ngay.

| Provider | Cần nhập |
|---|---|
| Google | OAuth client ID của từng nền tảng (Android, iOS, web) |
| Apple | Bundle ID của app, Services ID nếu đăng nhập trên web; Team ID, Key ID và private key (`.p8`) để thu hồi token khi xóa tài khoản |
| Facebook | Một App ID; App Secret nếu nhận access token |

**Data deletion URL của Facebook**: lưu App Secret, rồi chép URL ở thẻ Facebook vào mục Data Deletion Request URL của app. URL phải là HTTPS công khai nên cần đặt `PUBLIC_API_URL`. Khi Facebook gửi yêu cầu: còn cách đăng nhập khác thì chỉ gỡ liên kết Facebook (tên và email trong hồ sơ giữ nguyên); chỉ có Facebook hoặc đang bị ban toàn cục thì lưu trữ tài khoản.

App Secret và private key của Apple được mã hóa bằng `SECRETS_ENCRYPTION_KEY` trước khi lưu. Đặt biến này rồi khởi động lại mới lưu được secret. Đổi hoặc mất khóa thì nhập lại secret.

Máy chủ cần gọi ra được `googleapis.com`, `appleid.apple.com`, `facebook.com` và `graph.facebook.com`.

## Nâng cấp database cũ

Schema nằm trong `migrations/001_init.sql` và chỉ chạy trên database trống. Database tạo trước khi có tính năng xóa tài khoản, đăng nhập khách, xác minh email hoặc version của `user_data` cần chạy một lần, trước khi khởi động bản mới:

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
COMMIT;
```

## Service keys

- SECRET_KEY cho dịch vụ gọi `/internal`. Giá trị chỉ hiện lúc tạo; DB chỉ lưu băm.
- Tắt hoặc xóa có hiệu lực ngay ở request tiếp theo.
- Xoay key không gián đoạn: tạo key mới, đổi bên dịch vụ gọi, rồi tắt key cũ.

## Giới hạn hiện tại

- Chạy **một instance**: bộ đếm giới hạn tần suất nằm trong bộ nhớ.
- Người chơi chỉ lấy lại được mật khẩu qua email đã xác minh; admin không đặt lại được.
- Đăng nhập mạng xã hội không dùng nonce: token bị lộ dùng lại được đến khi hết hạn.
- `user_data` do cả client của người chơi và dịch vụ game ghi, Account Service không kiểm tra nội dung: đừng tin nó để xếp trận, tính thưởng hay tiền trong game. `version` chỉ chống ghi đè bằng bản cũ, không chống gian lận.
- Đặt reverse proxy HTTPS trước cổng `8090` khi ra Internet.

## Phát triển

```powershell
go vet ./...
```

Test cần một PostgreSQL trống (mỗi lần chạy tạo schema riêng rồi xóa):

```powershell
$env:TEST_DATABASE_URL='postgres://user:password@127.0.0.1:5432/dbname?sslmode=disable'; go test ./...
```

Trang Admin (dev server proxy `/api` sang `127.0.0.1:8091`):

```powershell
npm --prefix web/admin run dev
```

## Cấu trúc mã

Chia theo tính năng trong `internal/`: `player`, `auth`, `game`, `ban`, `verify`, `admin`, `audit`, `servicekey`, `social`, `settings`, `mailer`. Hạ tầng dùng chung ở `internal/platform/`, việc ghép module ở `internal/app/`. Quy tắc trong [AGENTS.md](../AGENTS.md).
