# account_service

Dịch vụ tài khoản và xác thực dùng chung cho nhiều game.

| Cổng | Dành cho | Mặc định |
|---|---|---|
| `8090` | Game Client: đăng ký, đăng nhập (mật khẩu, Google, Facebook, Apple), hồ sơ, phiên | công khai |
| `8091` | Trang và API Admin | chỉ `127.0.0.1` |
| `8092` | Dịch vụ game (`/internal`), ví dụ Matchmaking | chỉ `127.0.0.1` |

## Chạy nhanh

```powershell
Copy-Item .env.example .env
```

Đổi mọi giá trị `change_me` trong `.env`, rồi:

```powershell
docker compose --env-file .env -f deploy/docker-compose.yml up -d --build
```

Mở trang Admin tại `http://127.0.0.1:8091`, đăng nhập bằng `ADMIN_INIT_USER` / `ADMIN_INIT_PASSWORD`, thêm game với **game code** giống bên Matchmaking, rồi tạo một key ở **Service keys** cho Matchmaking ([chi tiết](docs/integration/matchmaking.md)).

## Tài liệu

- [API cho Game Client](docs/api/client.md)
- [API nội bộ và tích hợp Matchmaking](docs/integration/matchmaking.md)
- [Vận hành và phát triển](docs/operations.md)

## Giấy phép

Apache-2.0. Xem [LICENSE](LICENSE).
