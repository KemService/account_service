# Cài đặt

## Cần có

- Docker kèm Docker Compose.
- Ba cổng trống: `8090` (người chơi), `8091` (Admin), `8092` (dịch vụ game).

Không dùng Docker thì cần Go, Node và PostgreSQL theo [phiên bản đang dùng](../development/dependencies.md).

## Chạy bằng Docker Compose

```powershell
Copy-Item .env.example .env
```

Sửa `.env` trước khi chạy:

- Đổi mọi giá trị `change_me`. `POSTGRES_PASSWORD` chỉ dùng chữ và số vì được ghép vào chuỗi kết nối.
- Đổi cả `ADMIN_INIT_PASSWORD`: giá trị mẫu là một mật khẩu thật, ai đọc repo cũng biết.
- Nên đặt `SECRETS_ENCRYPTION_KEY` ngay (cần để lưu App Secret, Apple private key, mật khẩu SMTP). Tạo bằng:

```powershell
openssl rand -base64 32
```

Khởi động:

```powershell
docker compose --env-file .env -f deploy/docker-compose.yml up -d --build
```

Kiểm tra:

```powershell
curl.exe http://127.0.0.1:8090/healthz
```

Dịch vụ tự tạo schema khi database còn trống. Máy có `make` thì dùng `make up` và `make down`.

## Lần đầu đăng nhập

1. Mở `http://127.0.0.1:8091`, đăng nhập bằng `ADMIN_INIT_USER` / `ADMIN_INIT_PASSWORD`. Tài khoản root này chỉ được tạo khi chưa có admin nào: sửa `.env` về sau không đổi mật khẩu.
2. Đổi mật khẩu ở **My account → Change password**.
3. Thêm game ở **Management → Games**.
4. Tạo key cho dịch vụ game ở **Management → Service keys**.

Chi tiết: [Games và Service keys](../admin/games-and-keys.md), [tích hợp Matchmaking](../integration/matchmaking.md).

## Chạy ngoài Docker

Cần một PostgreSQL trống. Build trang Admin rồi chạy dịch vụ từ gốc repo:

```powershell
npm --prefix web/admin ci
```

```powershell
npm --prefix web/admin run build
```

```powershell
$env:DATABASE_URL='postgres://user:password@127.0.0.1:5432/account?sslmode=disable'; $env:ADMIN_INIT_PASSWORD='<mat khau root>'; go run ./cmd/account
```

Dịch vụ không tự đọc file `.env`: đặt biến môi trường trong shell hoặc trình quản lý tiến trình. `ADMIN_INIT_PASSWORD` bắt buộc khi database chưa có admin nào.
