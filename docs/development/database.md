# Database

PostgreSQL. Schema nằm trong `migrations/001_init.sql`, nhúng vào binary.

## Bảng theo module

| Module | Bảng |
|---|---|
| `player` | `players`, `player_game_data`, `data_tokens` |
| `auth` | `player_credentials`, `player_sessions`, `email_codes`, `data_deletions` |
| `social` | `social_providers` |
| `mailer` | `smtp_settings` |
| `game` | `games` |
| `ban` | `bans` |
| `admin` | `admin_users`, `admin_sessions` |
| `servicekey` | `service_keys` |
| `settings` | `app_settings` |
| `audit` | `audit_logs` |

Xóa một dòng `players` sẽ xóa theo (cascade) cách đăng nhập, phiên, mã email, `user_data`, data token và lệnh ban của người đó.

## Migration

Khi khởi động (nếu `DB_MIGRATE_ON_START=true`), các file `.sql` chưa áp dụng chạy theo thứ tự tên trong một transaction có khóa advisory, và được ghi vào `schema_migrations`.

- **Chưa phát hành:** đổi schema thì sửa thẳng `001_init.sql`, không thêm file mới, và thêm SQL nâng cấp vào [Nâng cấp database cũ](../operations.md#nâng-cấp-database-cũ). File đã ghi là áp dụng sẽ không chạy lại, nên database cũ phải chạy SQL đó bằng tay.
- **Sau khi phát hành:** không sửa migration cũ; thêm file số tiếp theo.
