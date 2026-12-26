# Cấu hình

Dịch vụ đọc cấu hình từ biến môi trường; sửa xong phải khởi động lại. Biến để trống dùng giá trị mặc định. Với Docker Compose, đặt trong `.env` (mẫu: [`.env.example`](../../.env.example)).

Đăng nhập khách, thời gian lưu tài khoản đã xóa, email và đăng nhập mạng xã hội cấu hình trên trang Admin, có hiệu lực ngay: xem [Đăng nhập và email](../admin/login-and-email.md).

## Chỉ dùng cho Docker Compose

| Biến | Mặc định | Ý nghĩa |
|---|---|---|
| `POSTGRES_DB` | `account` | Tên database |
| `POSTGRES_USER` | `account_user` | User database |
| `POSTGRES_PASSWORD` | bắt buộc | Chỉ chữ và số. Chỉ có tác dụng khi tạo volume database lần đầu |
| `PUBLIC_BIND`, `PUBLIC_PORT` | `0.0.0.0`, `8090` | Địa chỉ và cổng máy chủ cho API người chơi |
| `ADMIN_BIND`, `ADMIN_PORT` | `127.0.0.1`, `8091` | Như trên, cho trang Admin |
| `INTERNAL_BIND`, `INTERNAL_PORT` | `127.0.0.1`, `8092` | Như trên, cho `/internal` |

Compose chỉ chuyển vào container những biến khai trong `deploy/docker-compose.yml`; biến khác đặt trong `.env` không có tác dụng.

## Địa chỉ và kết nối

| Biến | Mặc định | Ý nghĩa |
|---|---|---|
| `DATABASE_URL` | bắt buộc | Chuỗi kết nối PostgreSQL. Compose tự ghép |
| `DB_MIGRATE_ON_START` | `true` | Chạy migration khi khởi động |
| `PUBLIC_ADDR` | `:8090` | Địa chỉ nghe của API người chơi |
| `ADMIN_ADDR` | `127.0.0.1:8091` | Địa chỉ nghe của Admin. Trong container là `:8091` |
| `INTERNAL_ADDR` | `127.0.0.1:8092` | Địa chỉ nghe của `/internal`. Trong container là `:8092` |
| `ADMIN_WEB_DIR` | `web/admin/dist` | Thư mục trang Admin đã build. Image Docker đặt sẵn |
| `PUBLIC_API_URL` | `http://localhost:8090` | Địa chỉ gốc bên ngoài: hiện ở trang **API URLs** và trong URL trạng thái xóa dữ liệu gửi Facebook |
| `INTERNAL_API_URL` | `http://localhost:8092` | Địa chỉ gốc dịch vụ game dùng, hiện ở **API URLs** |

Hai biến `*_API_URL` không đổi cổng nghe. Compose ghép mặc định theo `PUBLIC_PORT` và `INTERNAL_PORT`. Mọi admin đã duyệt đều xem được hai địa chỉ này.

## Phiên đăng nhập và giới hạn thử

| Biến | Mặc định | Ý nghĩa |
|---|---|---|
| `ACCESS_TOKEN_TTL_MIN` | `60` | Access token của người chơi sống bao nhiêu phút |
| `REFRESH_TOKEN_TTL_DAYS` | `30` | Refresh token, tính lại mỗi lần refresh |
| `ADMIN_SESSION_TTL_MIN` | `720` | Phiên admin, gia hạn mỗi lần dùng |
| `LOGIN_MAX_FAILURES` | `5` | Số lần thử mật khẩu trong một cửa sổ (đăng nhập theo username và IP; nhập mật khẩu hiện tại theo tài khoản) |
| `LOGIN_WINDOW_SEC` | `900` | Độ dài cửa sổ trên, tính bằng giây |
| `RATE_LIMIT_IP_PER_MIN` | `30` | Số request xác thực mỗi IP mỗi phút (đăng ký, đăng nhập, email, liên kết, xóa tài khoản) |

Các biến số nhận từ 1 đến 1000000.

## Bảo mật và log

| Biến | Mặc định | Ý nghĩa |
|---|---|---|
| `ADMIN_INIT_USER` | `admin` (`.env.example` đặt `admin_root`) | Username root: 3–64 ký tự `a-z A-Z 0-9 . _ -` |
| `ADMIN_INIT_PASSWORD` | trống | 8–128 ký tự. Bắt buộc khi database chưa có admin nào |
| `ADMIN_COOKIE_SECURE` | `false` | Đặt `true` khi trang Admin chạy qua HTTPS |
| `SECRETS_ENCRYPTION_KEY` | trống | 32 byte base64. Trống thì không lưu được secret trên trang Admin |
| `CORS_ALLOWED_ORIGINS` | trống | Origin của game web, cách nhau dấu phẩy; `*` là mọi origin |
| `TRUST_PROXY_HEADERS` | `false` | Lấy IP client từ `X-Forwarded-For`. Chỉ bật sau reverse proxy. Không áp dụng cho cổng `/internal` |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, `error` |

`TEST_DATABASE_URL` và `ADMIN_API_PROXY_TARGET` chỉ dùng khi [phát triển](../development/setup-and-testing.md).
