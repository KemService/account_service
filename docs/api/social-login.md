# Đăng nhập Google, Facebook, Apple

[← API cho Game Client](client.md)

Admin phải bật provider và nhập client ID trước ([hướng dẫn](../admin/login-and-email.md#social-login)); chưa bật trả `PROVIDER_DISABLED`.

## Đăng nhập

`POST /api/v1/auth/social/{provider}` với `{provider}` là `google`, `facebook` hoặc `apple`. Game đăng nhập bằng SDK của provider rồi gửi token nhận được vào trường `token`:

| Provider | `token` |
|---|---|
| `google` | ID token |
| `apple` | Identity token |
| `facebook` | Access token, hoặc authentication token (JWT) của Limited Login trên iOS |

- Danh tính đã liên kết: trả `player`, token và `created: false` (HTTP 200).
- Chưa liên kết: tạo tài khoản mới, `created: true` (HTTP 201). Username sinh ngẫu nhiên dạng `user_…`. `display_name` lấy từ body, nếu trống thì lấy tên trong token. Apple không đưa tên vào token nên game tự gửi.
- Không tự gộp theo email: người đã có tài khoản phải đăng nhập rồi liên kết. Email đã được tài khoản khác xác minh thì tài khoản mới để trống email.
- Token sai hoặc hết hạn trả `SOCIAL_TOKEN_INVALID`; provider đang lỗi trả `SERVICE_UNAVAILABLE`.

## Liên kết và hủy liên kết

`GET /api/v1/auth/identities` trả `has_password`, `providers` đã liên kết và `is_guest`.

- `PUT /api/v1/auth/identities/{provider}` với `token`, `current_password` để liên kết.
- `DELETE /api/v1/auth/identities/{provider}` với `current_password` để hủy.
- Tài khoản có mật khẩu phải gửi đúng `current_password`.
- Mỗi người một tài khoản cho mỗi provider (`PROVIDER_ALREADY_LINKED`); tài khoản mạng xã hội đã thuộc người khác trả `IDENTITY_IN_USE`; không hủy được cách đăng nhập cuối cùng (`LAST_LOGIN_METHOD`).
- Tài khoản chỉ đăng nhập mạng xã hội đặt mật khẩu lần đầu bằng [`POST /api/v1/auth/password`](account.md#đổi-mật-khẩu) với `current_password` rỗng.
