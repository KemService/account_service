# API cho Game Client

Dành cho người làm game client. Gốc: `http://<host>:8090` (ngoài Internet dùng địa chỉ HTTPS của người vận hành).

| Chủ đề | Đọc |
|---|---|
| Đăng ký, đăng nhập, token, phiên, khách | [Xác thực](authentication.md) |
| Google, Facebook, Apple | [Đăng nhập mạng xã hội](social-login.md) |
| Hồ sơ, email, mật khẩu, xóa tài khoản | [Tài khoản](account.md) |
| Lưu dữ liệu game | [user_data](game-data.md) |
| Mã lỗi | [Mã lỗi](errors.md) |

## Quy ước chung

Request body là một JSON object, tối đa 64 KB (riêng ghi `user_data`: 2 MB). Trường lạ bị bỏ qua.

Mọi phản hồi có dạng:

```json
{"success":true,"error_code":"","error_message":"","data":{}}
```

Bốn trường luôn có mặt. Khi thành công, `error_code` và `error_message` là chuỗi rỗng. Khi lỗi, `success` là `false`, `error_code` là [mã lỗi](errors.md) và `error_message` là câu tiếng Anh hiển thị được cho người chơi. Hãy xử lý theo `error_code`, không theo câu chữ.

Route cần đăng nhập dùng header `Authorization: Bearer <access_token>`.

Game chạy trên trình duyệt: người vận hành phải thêm origin của game vào `CORS_ALLOWED_ORIGINS`.

## Toàn bộ route

| Route | Cần token | Body | Chi tiết |
|---|---|---|---|
| `POST /api/v1/auth/register` | | `username`, `password`, tùy chọn `display_name`, `email` | [Xác thực](authentication.md#đăng-ký-và-đăng-nhập) |
| `POST /api/v1/auth/login` | | `username`, `password` | [Xác thực](authentication.md#đăng-ký-và-đăng-nhập) |
| `POST /api/v1/auth/refresh` | | `refresh_token` | [Token](authentication.md#token) |
| `POST /api/v1/auth/logout` | có | | [Phiên](authentication.md#phiên) |
| `GET /api/v1/auth/sessions` | có | | [Phiên](authentication.md#phiên) |
| `DELETE /api/v1/auth/sessions/{id}` | có | | [Phiên](authentication.md#phiên) |
| `DELETE /api/v1/auth/sessions` | có | | [Phiên](authentication.md#phiên) |
| `POST /api/v1/auth/guest` | | tùy chọn `guest_token`, `display_name` | [Khách](authentication.md#đăng-nhập-khách) |
| `POST /api/v1/auth/social/{provider}` | | `token`, tùy chọn `display_name` | [Mạng xã hội](social-login.md) |
| `GET /api/v1/auth/identities` | có | | [Mạng xã hội](social-login.md#liên-kết-và-hủy-liên-kết) |
| `PUT /api/v1/auth/identities/{provider}` | có | `token`, `current_password` | [Mạng xã hội](social-login.md#liên-kết-và-hủy-liên-kết) |
| `DELETE /api/v1/auth/identities/{provider}` | có | `current_password` | [Mạng xã hội](social-login.md#liên-kết-và-hủy-liên-kết) |
| `POST /api/v1/auth/password` | có | `current_password`, `new_password`, `username` | [Mật khẩu](account.md#đổi-mật-khẩu) |
| `POST /api/v1/auth/password/forgot` | | `email` | [Quên mật khẩu](account.md#quên-mật-khẩu) |
| `POST /api/v1/auth/password/reset` | | `email`, `code`, `new_password` | [Quên mật khẩu](account.md#quên-mật-khẩu) |
| `GET /api/v1/me` | có | | [Hồ sơ](account.md#hồ-sơ) |
| `PATCH /api/v1/me` | có | `display_name`, `email`, `current_password` | [Hồ sơ](account.md#hồ-sơ) |
| `POST /api/v1/me/email/verification` | có | `current_password` | [Email](account.md#xác-minh-email) |
| `POST /api/v1/me/email/verify` | có | `code` | [Email](account.md#xác-minh-email) |
| `POST /api/v1/me/delete` | có | tùy loại tài khoản | [Xóa tài khoản](account.md#xóa-tài-khoản) |
| `GET /api/v1/me/data/{game_code}` | có | query tùy chọn `create_data_token`, `data_token_expires_in` | [user_data](game-data.md) |
| `PUT /api/v1/me/data/{game_code}` | có | `user_data`, `version` | [user_data](game-data.md) |
| `GET /api/v1/data` | data token | | [Data token](game-data.md#data-token) |
| `PUT /api/v1/data` | data token | `user_data`, `version` | [Data token](game-data.md#data-token) |
| `GET /healthz` | | | 200 khi dịch vụ sẵn sàng |

Hai route dành cho Facebook, game không gọi:

- `POST /api/v1/auth/facebook/data-deletion`: nhận form `signed_request`. Khi thành công trả `{"url":"...","confirmation_code":"..."}` không có khung chung, theo quy định của Facebook.
- `GET /data-deletion/{code}`: trang HTML cho biết trạng thái yêu cầu.
