# Triển khai

## Cổng nào mở cho ai

| Cổng | Cho ai | Nên mở |
|---|---|---|
| `8090` | Game client, Facebook | Internet, qua reverse proxy HTTPS |
| `8091` | Admin | Chỉ máy cục bộ, VPN hoặc mạng riêng |
| `8092` | Dịch vụ game | Chỉ mạng riêng. Không bao giờ đưa ra Internet |

## Reverse proxy HTTPS

Dịch vụ chỉ nói HTTP, nên đặt reverse proxy HTTPS trước cổng `8090`. Ví dụ khối `location` của nginx:

```nginx
location / {
    proxy_pass http://127.0.0.1:8090;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    client_max_body_size 2m;
}
```

Kèm theo trong `.env`:

```ini
PUBLIC_BIND=127.0.0.1
TRUST_PROXY_HEADERS=true
PUBLIC_API_URL=https://account.example.com
```

`TRUST_PROXY_HEADERS` lấy địa chỉ cuối trong `X-Forwarded-For`. Bật khi client vẫn gọi thẳng được cổng `8090` thì giới hạn tần suất theo IP bị giả mạo.

Đưa cả trang Admin qua HTTPS thì đặt thêm `ADMIN_COOKIE_SECURE=true`.

## Kết nối ra ngoài

| Đến | Khi nào |
|---|---|
| `googleapis.com`, `appleid.apple.com`, `facebook.com`, `graph.facebook.com` | Bật đăng nhập mạng xã hội |
| Máy chủ SMTP | Bật gửi email |

## Khóa mã hóa secret

`SECRETS_ENCRYPTION_KEY` mã hóa Facebook App Secret, Apple private key và mật khẩu SMTP trong database. Cất khóa này riêng với bản sao lưu database. Đổi hoặc mất khóa thì phải nhập lại các secret trên trang Admin.

## Sao lưu

Mọi dữ liệu nằm trong PostgreSQL (volume `postgres_data`). Sao lưu thêm file `.env`. Tạo bản dump:

```powershell
docker compose --env-file .env -f deploy/docker-compose.yml exec postgres pg_dump -U account_user -d account -Fc -f /tmp/account.dump
```

```powershell
docker compose --env-file .env -f deploy/docker-compose.yml cp postgres:/tmp/account.dump ./account.dump
```

File dump chứa dữ liệu người chơi: không commit. `docker compose down -v` xóa cả volume database.

## Theo dõi

- `GET /healthz` có ở cả ba cổng: 200 khi kết nối được database, 503 khi không. Compose dùng nó làm healthcheck (`account -healthcheck`).
- Log là JSON ra stdout:

```powershell
docker compose --env-file .env -f deploy/docker-compose.yml logs -f account
```

- Mỗi phản hồi có header `X-Request-Id`; lỗi `INTERNAL_ERROR` ghi log kèm `request_id` này.
- Thao tác của admin xem ở **Administration → Audit log**.

## Cập nhật bản mới

Sao lưu trước. Nếu database tạo từ bản cũ, chạy [SQL nâng cấp](../operations.md#nâng-cấp-database-cũ), rồi build và khởi động lại bằng lệnh `up -d --build` ở [Cài đặt](install.md). Dịch vụ dừng êm: chờ request đang chạy tối đa 10 giây.
