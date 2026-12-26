# account_service

Dịch vụ tài khoản và xác thực dùng chung cho nhiều game: đăng ký, đăng nhập (mật khẩu, Google, Facebook, Apple, khách), hồ sơ, dữ liệu người chơi theo game, ban, và trang Admin. Viết bằng Go, dữ liệu trong PostgreSQL, trang Admin bằng React.

| Cổng | Dành cho | Mặc định |
|---|---|---|
| `8090` | Game client | công khai |
| `8091` | Trang và API Admin | chỉ `127.0.0.1` |
| `8092` | Dịch vụ game (`/internal`), ví dụ Matchmaking | chỉ `127.0.0.1` |

## Chạy nhanh

Cần Docker kèm Docker Compose.

```powershell
Copy-Item .env.example .env
```

Đổi mọi giá trị `change_me` và `ADMIN_INIT_PASSWORD` trong `.env`, rồi:

```powershell
docker compose --env-file .env -f deploy/docker-compose.yml up -d --build
```

Mở trang Admin tại `http://127.0.0.1:8091`, đăng nhập bằng `ADMIN_INIT_USER` / `ADMIN_INIT_PASSWORD`, thêm game với **game code** giống bên Matchmaking, rồi tạo một key ở **Service keys**. Các bước đầy đủ: [Cài đặt](docs/operations/install.md).

## Tài liệu

| Bạn là | Bắt đầu từ |
|---|---|
| Người vận hành: cài đặt, cấu hình, triển khai, mở rộng | [Vận hành](docs/operations.md) |
| Admin: người chơi, ban, game, key, đăng nhập, email | [Trang Admin](docs/admin.md) |
| Người làm game client | [API cho Game Client](docs/api/client.md) |
| Người làm service phía server | [API cho dịch vụ](docs/integration/service-api.md), [Matchmaking](docs/integration/matchmaking.md) |
| Người phát triển tiếp dự án | [Phát triển](docs/development.md) |

## Giấy phép

Apache-2.0. Xem [LICENSE](LICENSE).
