# Vận hành và phát triển

## Cấu hình

Biến môi trường được liệt kê trong [`.env.example`](../.env.example). Khi chạy ngoài Docker còn có `DATABASE_URL`, `PUBLIC_ADDR`, `ADMIN_ADDR`, `INTERNAL_ADDR`, `ADMIN_WEB_DIR`, `DB_MIGRATE_ON_START`.

`PUBLIC_API_URL` và `INTERNAL_API_URL` là địa chỉ gốc hiển thị ở trang **API URLs** (mọi admin đã duyệt đều xem được). Đặt khi dùng tên miền, reverse proxy hoặc khi dịch vụ gọi từ máy khác; hai biến này không đổi cổng nghe. Chạy ngoài Docker mà không đặt thì mặc định là `http://localhost:8090` và `http://localhost:8092`.

## Tài khoản Admin

- Với người chơi, admin chỉ xem hồ sơ và game data; quyền ghi dùng để ban/gỡ ban, đăng xuất phiên và quản lý game.
- Root được tạo lần đầu từ `ADMIN_INIT_*`; đổi mật khẩu trong **My account**.
- Admin mới tự đăng ký, ở trạng thái `pending` cho đến khi root duyệt. Từ chối là xóa.
- Tài khoản đã duyệt có quyền đọc; root bật thêm quyền ghi, hoặc khóa tài khoản.
- **Can manage service keys and social login** là quyền riêng, chỉ root cấp. Quyền ghi không bao gồm nó; không có quyền này thì không thấy trang Service keys và Social login.

## Đăng nhập mạng xã hội

Bật ở **Administration → Social login** (cần quyền **Can manage service keys and social login**). Thay đổi có hiệu lực ngay.

| Provider | Cần nhập |
|---|---|
| Google | OAuth client ID của từng nền tảng (Android, iOS, web) |
| Apple | Bundle ID của app, Services ID nếu đăng nhập trên web |
| Facebook | Một App ID; App Secret nếu nhận access token |

App Secret được mã hóa bằng `SECRETS_ENCRYPTION_KEY` trước khi lưu. Đặt biến này rồi khởi động lại mới lưu được secret. Đổi hoặc mất khóa thì nhập lại secret.

Máy chủ cần gọi ra được `googleapis.com`, `appleid.apple.com`, `facebook.com` và `graph.facebook.com`.

Database: schema nằm trong `migrations/001_init.sql`. Database tạo trước khi có bảng `social_providers` không tự thêm bảng này; chạy câu `CREATE TABLE social_providers` trong file đó một lần.

## Service keys

- SECRET_KEY cho dịch vụ gọi `/internal`. Giá trị chỉ hiện lúc tạo; DB chỉ lưu băm.
- Tắt hoặc xóa có hiệu lực ngay ở request tiếp theo.
- Xoay key không gián đoạn: tạo key mới, đổi bên dịch vụ gọi, rồi tắt key cũ.

## Giới hạn hiện tại

- Chạy **một instance**: bộ đếm giới hạn tần suất nằm trong bộ nhớ.
- Chưa có khôi phục mật khẩu cho người chơi; admin không đặt lại được.
- Đăng nhập mạng xã hội không dùng nonce: token bị lộ dùng lại được đến khi hết hạn.
- Chưa có xóa tài khoản và thu hồi token Apple (App Store yêu cầu khi phát hành iOS), chưa có data deletion URL cho Facebook.
- `user_data` do client của người chơi ghi và dịch vụ không kiểm tra nội dung: đừng tin nó để xếp trận, tính thưởng hay tiền trong game.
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

Chia theo tính năng trong `internal/`: `player`, `auth`, `game`, `ban`, `verify`, `admin`, `audit`, `servicekey`. Hạ tầng dùng chung ở `internal/platform/`, việc ghép module ở `internal/app/`. Quy tắc trong [AGENTS.md](../AGENTS.md).
