# Kiến trúc

Một tiến trình Go, ba HTTP server, một database PostgreSQL. Trang Admin là React (Vite) build ra file tĩnh, do cổng Admin phục vụ.

| Server | Cổng | Xác thực |
|---|---|---|
| Public | 8090 | Access token của người chơi |
| Admin | 8091 | Cookie phiên, kèm header `X-Requested-With` cho request thay đổi dữ liệu |
| Internal | 8092 | SECRET_KEY |

## Thư mục

| Đường dẫn | Nội dung |
|---|---|
| `cmd/account` | Điểm vào, cờ `-healthcheck` |
| `internal/app` | Nơi duy nhất nối module, gắn route, chạy server |
| `internal/platform` | Hạ tầng: `config`, `httpx`, `fault`, `postgres`, `security`, `ratelimit`, `validate` |
| `internal/<module>` | Một tính năng |
| `migrations` | Schema, nhúng vào binary |
| `web/admin` | Trang Admin |
| `test` | Test API trên PostgreSQL thật |

## Module

| Module | Việc |
|---|---|
| `player` | Hồ sơ, `user_data` |
| `auth` | Đăng ký, đăng nhập, phiên, khách, liên kết mạng xã hội, email, xóa tài khoản |
| `social` | Cấu hình provider, xác minh token Google, Facebook, Apple |
| `mailer` | Cấu hình SMTP, gửi mail |
| `game` | Danh mục game |
| `ban` | Lệnh cấm |
| `verify` | `/internal/users/authenticate`, `/internal/users/authenticate/batch` |
| `admin` | Tài khoản admin, phiên, quyền |
| `servicekey` | SECRET_KEY |
| `settings` | Cấu hình đổi lúc đang chạy |
| `audit` | Nhật ký thao tác |

## Nguyên tắc ghép module

- Module tự quản bảng của mình. Cần dữ liệu module khác thì khai báo interface ở phía dùng (ví dụ `auth.Players`, `auth.Bans`) và `internal/app` truyền bản cài đặt vào.
- `platform/` không import module nghiệp vụ.
- Lỗi nghiệp vụ là `*fault.Error` (không biết gì về HTTP); `httpx.Error` đổi sang status và khung phản hồi. Lỗi khác được ghi log và trả `INTERNAL_ERROR`.
- Transaction đi theo `context`: `db.InTx` mở, mọi store gọi `db.Q(ctx)` tự dùng chung, kể cả qua module khác.

## Điểm cần giữ

- Chỉ lưu băm của token, key và mã email; mật khẩu băm Argon2id. Secret cần đọc lại thì mã hóa AES-256-GCM.
- Mọi cách đăng nhập tạo phiên qua `auth.Service.open`, nên tài khoản lưu trữ bị chặn tại một chỗ.
- Khi đổi cách đăng nhập, gọi `LockForUpdate` ở đầu transaction, trước khi khóa bảng khác, để tránh deadlock và ghi đè lẫn nhau.
- Đếm lần thử **trước** khi kiểm tra mật khẩu để request song song không cùng lọt.
