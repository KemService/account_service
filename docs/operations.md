# Vận hành và phát triển

## Cấu hình

Biến môi trường được liệt kê trong [`.env.example`](../.env.example). Khi chạy ngoài Docker còn có `DATABASE_URL`, `PUBLIC_ADDR`, `ADMIN_ADDR`, `INTERNAL_ADDR`, `ADMIN_WEB_DIR`, `DB_MIGRATE_ON_START`.

## Tài khoản Admin

- Với người chơi, admin chỉ xem hồ sơ, game data và phiên; quyền ghi dùng để ban/gỡ ban và quản lý game.
- Root được tạo lần đầu từ `ADMIN_INIT_*`; đổi mật khẩu trong **My account**.
- Admin mới tự đăng ký, ở trạng thái `pending` cho đến khi root duyệt. Từ chối là xóa.
- Tài khoản đã duyệt có quyền đọc; root bật thêm quyền ghi, hoặc khóa tài khoản.

## Giới hạn hiện tại

- Chạy **một instance**: bộ đếm giới hạn tần suất nằm trong bộ nhớ.
- Chưa có khôi phục mật khẩu cho người chơi; admin không đặt lại được.
- Chưa có API ghi `user_data`; admin chỉ xem.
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

Chia theo tính năng trong `internal/`: `player`, `auth`, `game`, `ban`, `verify`, `admin`, `audit`. Hạ tầng dùng chung ở `internal/platform/`, việc ghép module ở `internal/app/`. Quy tắc trong [AGENTS.md](../AGENTS.md).
