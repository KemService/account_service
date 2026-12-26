# Xác thực

[← API cho Game Client](client.md)

## Đăng ký và đăng nhập

```http
POST /api/v1/auth/register

{"username":"alice","password":"mat-khau-dai","display_name":"Alice","email":"alice@example.com"}
```

```json
{"success":true,"error_code":"","error_message":"","data":{
  "player":{"id":"<uuid>","username":"alice","display_name":"Alice","email":"alice@example.com",
            "created_at":"2026-01-01T00:00:00Z","email_verified":false,"is_guest":false},
  "access_token":"...","refresh_token":"...","expires_in":3600}}
```

`register` trả HTTP 201, `login` (`username`, `password`) trả HTTP 200, cùng dạng `data`.

- Username 3–32 ký tự `a-z 0-9 _ .`, không phân biệt hoa thường.
- Mật khẩu 8–128 ký tự.
- `display_name` tối đa 64 ký tự; `email` là tùy chọn và cần [xác minh](account.md#xác-minh-email) để lấy lại mật khẩu.
- Sai username hoặc mật khẩu trả `INVALID_CREDENTIALS`. Thử sai nhiều lần trả `RATE_LIMITED` (mặc định 5 lần trong 15 phút). `USER_BANNED` chỉ trả khi mật khẩu đúng.

## Token

`access_token` sống 60 phút (`expires_in` tính bằng giây), `refresh_token` 30 ngày, tính lại mỗi lần refresh. Người vận hành có thể đổi hai thời hạn này, nên đọc `expires_in`.

```http
POST /api/v1/auth/refresh

{"refresh_token":"..."}
```

Trả cặp `access_token`, `refresh_token`, `expires_in` mới; **token cũ hết hiệu lực**. Lưu cặp mới ngay và đừng gọi refresh song song.

Gặp `INVALID_TOKEN`: refresh một lần, vẫn lỗi thì đưa người chơi về màn hình đăng nhập. Lưu token ở Keychain (iOS) hoặc Keystore (Android).

## Phiên

| Route | Tác dụng |
|---|---|
| `POST /api/v1/auth/logout` | Đăng xuất thiết bị này |
| `GET /api/v1/auth/sessions` | Danh sách thiết bị: `id`, `ip`, `user_agent`, `created_at`, `last_used_at`, `expires_at`, `current` |
| `DELETE /api/v1/auth/sessions/{id}` | Đăng xuất một thiết bị |
| `DELETE /api/v1/auth/sessions` | Đăng xuất mọi thiết bị khác |

## Đăng nhập khách

`POST /api/v1/auth/guest`:

- Không gửi `guest_token`: tạo tài khoản khách, trả `player`, token, `guest_token` và `created: true` (HTTP 201). Username sinh ngẫu nhiên dạng `user_…`.
- Gửi `guest_token`: đăng nhập lại, `created: false` (HTTP 200). Token sai trả `INVALID_CREDENTIALS`.
- Admin tắt đăng nhập khách thì không tạo được tài khoản mới (`PROVIDER_DISABLED`); khách cũ vẫn đăng nhập được.

`guest_token` chỉ trả **một lần**, không hết hạn và không cấp lại được. Lưu ở Keychain hoặc Keystore; mất token hoặc gỡ game là mất tài khoản. Đăng xuất phiên không thu hồi token này.

`player.is_guest` cho biết tài khoản đang là khách. Khách giữ tài khoản (cùng `user_id` và `user_data`) bằng một trong hai cách, sau đó `guest_token` hết hiệu lực:

- **Đặt mật khẩu:** `POST /api/v1/auth/password` với `new_password`, không cần `current_password`. Có thể gửi `username` để chọn tên đăng nhập (chỉ trong lần này; trùng trả `USERNAME_TAKEN` và không đổi gì). Sau đó đăng nhập bằng `/auth/login`.
- **Liên kết mạng xã hội:** `PUT /api/v1/auth/identities/{provider}`. Nếu trả `IDENTITY_IN_USE` thì tài khoản mạng xã hội đó thuộc người khác; hai tài khoản không gộp được.
