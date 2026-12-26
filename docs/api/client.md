# API cho Game Client

Gốc: `http://<host>:8090`. Mọi phản hồi có dạng:

```json
{"success":true,"error_code":"","error_message":"","data":{}}
```

Bốn trường luôn có mặt. Khi thành công, `error_code` và `error_message` là chuỗi rỗng.
Khi lỗi, `success` là `false`, `error_code` là mã ở bảng dưới và `error_message` là câu tiếng Anh hiển thị được cho người chơi.
Route cần đăng nhập dùng header `Authorization: Bearer <access_token>`.

| Route | Body | Ghi chú |
|---|---|---|
| `POST /api/v1/auth/register` | `username`, `password`, tùy chọn `display_name`, `email` | Trả `player` và token |
| `POST /api/v1/auth/login` | `username`, `password` | Trả `player` và token |
| `POST /api/v1/auth/social/{provider}` | `token`, tùy chọn `display_name` | Đăng nhập Google, Facebook, Apple; xem bên dưới |
| `GET /api/v1/auth/identities` | | `has_password` và `providers` đã liên kết |
| `PUT /api/v1/auth/identities/{provider}` | `token`, `current_password` | Liên kết tài khoản mạng xã hội |
| `DELETE /api/v1/auth/identities/{provider}` | `current_password` | Hủy liên kết |
| `POST /api/v1/auth/refresh` | `refresh_token` | Trả cặp token mới; token cũ hết hiệu lực |
| `POST /api/v1/auth/logout` | | Đăng xuất thiết bị này |
| `POST /api/v1/auth/password` | `current_password`, `new_password` | Đăng xuất mọi thiết bị khác |
| `GET /api/v1/auth/sessions` | | Danh sách thiết bị; `current` là máy đang gọi |
| `DELETE /api/v1/auth/sessions/{id}` | | Đăng xuất một thiết bị |
| `DELETE /api/v1/auth/sessions` | | Đăng xuất mọi thiết bị khác |
| `GET /api/v1/me` | | Hồ sơ |
| `PATCH /api/v1/me` | `display_name`, `email` | Trường vắng mặt giữ nguyên, chuỗi rỗng là xóa |
| `POST /api/v1/me/delete` | xem bên dưới | Yêu cầu xóa tài khoản |
| `GET /api/v1/me/data/{game_code}` | | `data.user_data` của bạn trong game, `{}` nếu chưa có |
| `PUT /api/v1/me/data/{game_code}` | `user_data` | Ghi đè toàn bộ, chưa có thì tạo mới |

`user_data` là một JSON object tùy ý, không chứa ký tự `\u0000`. Giới hạn đặt riêng cho từng game (mặc định 512 KB, tối đa 1024 KB), tính trên JSON đã bỏ khoảng trắng; cả body tối đa 2 MB.

Token: `access_token` sống 60 phút (`expires_in` tính bằng giây), `refresh_token` 30 ngày, tính lại mỗi lần refresh.
Username 3–32 ký tự `a-z 0-9 _ .` (không phân biệt hoa thường); mật khẩu 8–128 ký tự.

## Đăng nhập Google, Facebook, Apple

`{provider}` là `google`, `facebook` hoặc `apple`. Game đăng nhập bằng SDK của provider rồi gửi token nhận được vào trường `token`:

| Provider | `token` |
|---|---|
| `google` | ID token |
| `apple` | Identity token |
| `facebook` | Access token, hoặc authentication token (JWT) của Limited Login trên iOS |

- Danh tính đã liên kết: trả `player`, token và `created: false` (HTTP 200).
- Chưa liên kết: tạo tài khoản mới, `created: true` (HTTP 201). Username sinh ngẫu nhiên dạng `user_…`. `display_name` lấy từ body, nếu trống thì lấy tên trong token. Apple không đưa tên vào token nên game tự gửi.
- Không tự gộp theo email: người đã có tài khoản phải đăng nhập rồi liên kết. Email đã có tài khoản khác dùng thì tài khoản mới để trống email.

Liên kết và hủy liên kết:

- Tài khoản có mật khẩu phải gửi đúng `current_password`.
- Mỗi người một tài khoản cho mỗi provider; không hủy được cách đăng nhập cuối cùng.
- Tài khoản chỉ đăng nhập mạng xã hội đặt mật khẩu lần đầu bằng `POST /api/v1/auth/password` với `current_password` rỗng.

## Xóa tài khoản

`POST /api/v1/me/delete` khóa tài khoản ngay và đăng xuất mọi thiết bị. Dữ liệu được giữ một thời gian để người chơi liên hệ hỗ trợ khôi phục, sau đó admin xóa hẳn. Game nên hiển thị `deletable_at` cho người chơi biết.

| Trường | Khi nào gửi |
|---|---|
| `current_password` | Tài khoản có mật khẩu (`has_password` ở `GET /api/v1/auth/identities`) |
| `provider`, `token` | Tài khoản không có mật khẩu: đăng nhập lại bằng SDK rồi gửi token mới |
| `authorization_code` | Tùy chọn, để thu hồi quyền của app trên Apple ID; gửi kèm `provider` là `apple` và `token` |

```json
{"archived_at":"2026-01-01T00:00:00Z","deletable_at":"2026-01-31T00:00:00Z","apple_revoked":true}
```

- Người chơi đã liên kết Apple: cho đăng nhập lại bằng Sign in with Apple ngay trước khi xóa để có `authorization_code` mới. Mã chỉ dùng một lần, sống 5 phút. Chỉ hỗ trợ mã lấy từ app iOS, không hỗ trợ mã lấy qua web có `redirect_uri`.
- Mã sai trả `SOCIAL_TOKEN_INVALID`, Apple đang lỗi trả `SERVICE_UNAVAILABLE`; cả hai trường hợp tài khoản chưa bị khóa. Có thể gọi lại không kèm mã.
- `apple_revoked` là `false` khi không gửi mã hoặc máy chủ chưa cấu hình private key: hướng dẫn người chơi tự gỡ app trong cài đặt Apple ID.
- Người đang bị ban vẫn xóa được. Đăng nhập vào tài khoản đã khóa trả `ACCOUNT_ARCHIVED`.

Hai route dành cho Facebook, game không gọi:

- `POST /api/v1/auth/facebook/data-deletion`: nhận form `signed_request`. Khi thành công trả `{"url":"...","confirmation_code":"..."}` không có khung chung, theo quy định của Facebook.
- `GET /data-deletion/{code}`: trang HTML cho biết trạng thái yêu cầu.

## Mã lỗi

| HTTP | `error_code` | Ý nghĩa |
|---|---|---|
| 400 | `VALIDATION_ERROR` | `data.field` là trường sai |
| 400 | `INVALID_REQUEST` | Body không phải JSON object |
| 401 | `SOCIAL_TOKEN_INVALID` | Token Google, Facebook, Apple sai hoặc hết hạn: đăng nhập lại bằng SDK |
| 403 | `PROVIDER_DISABLED` | Cách đăng nhập này chưa bật |
| 409 | `IDENTITY_IN_USE` | Tài khoản mạng xã hội đã gắn với người chơi khác |
| 409 | `PROVIDER_ALREADY_LINKED` | Đã liên kết một tài khoản của provider này |
| 409 | `LAST_LOGIN_METHOD` | Không thể hủy cách đăng nhập cuối cùng |
| 503 | `SERVICE_UNAVAILABLE` | Provider đang lỗi hoặc cấu hình sai: thử lại sau |
| 401 | `INVALID_CREDENTIALS` | Sai username hoặc mật khẩu |
| 401 | `INVALID_TOKEN` | Token hết hạn hoặc đã thu hồi: thử refresh, rồi đăng nhập lại |
| 403 | `GAME_DISABLED` | Game đang tắt |
| 404 | `NOT_FOUND` | Không có game với `game_code` này |
| 403 | `USER_BANNED` | Bị ban. `data` là `{"reason":"...","expires_at":null}`; `null` là vĩnh viễn |
| 403 | `ACCOUNT_ARCHIVED` | Tài khoản đã yêu cầu xóa. `data` là `{"archived_at":"...","deletable_at":"..."}`: liên hệ hỗ trợ để khôi phục |
| 409 | `USERNAME_TAKEN`, `EMAIL_TAKEN` | |
| 429 | `RATE_LIMITED` | Thử quá nhiều lần |
