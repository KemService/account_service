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
| `POST /api/v1/auth/refresh` | `refresh_token` | Trả cặp token mới; token cũ hết hiệu lực |
| `POST /api/v1/auth/logout` | | Đăng xuất thiết bị này |
| `POST /api/v1/auth/password` | `current_password`, `new_password` | Đăng xuất mọi thiết bị khác |
| `GET /api/v1/auth/sessions` | | Danh sách thiết bị; `current` là máy đang gọi |
| `DELETE /api/v1/auth/sessions/{id}` | | Đăng xuất một thiết bị |
| `DELETE /api/v1/auth/sessions` | | Đăng xuất mọi thiết bị khác |
| `GET /api/v1/me` | | Hồ sơ |
| `PATCH /api/v1/me` | `display_name`, `email` | Trường vắng mặt giữ nguyên, chuỗi rỗng là xóa |
| `GET /api/v1/me/data/{game_code}` | | `data.user_data` của bạn trong game, `{}` nếu chưa có |
| `PUT /api/v1/me/data/{game_code}` | `user_data` | Ghi đè toàn bộ, chưa có thì tạo mới |

`user_data` là một JSON object tùy ý, không chứa ký tự `\u0000`. Giới hạn đặt riêng cho từng game (mặc định 512 KB, tối đa 1024 KB), tính trên JSON đã bỏ khoảng trắng; cả body tối đa 2 MB.

Token: `access_token` sống 60 phút (`expires_in` tính bằng giây), `refresh_token` 30 ngày, tính lại mỗi lần refresh.
Username 3–32 ký tự `a-z 0-9 _ .` (không phân biệt hoa thường); mật khẩu 8–128 ký tự.

## Mã lỗi

| HTTP | `error_code` | Ý nghĩa |
|---|---|---|
| 400 | `VALIDATION_ERROR` | `data.field` là trường sai |
| 400 | `INVALID_REQUEST` | Body không phải JSON object |
| 401 | `INVALID_CREDENTIALS` | Sai username hoặc mật khẩu |
| 401 | `INVALID_TOKEN` | Token hết hạn hoặc đã thu hồi: thử refresh, rồi đăng nhập lại |
| 403 | `GAME_DISABLED` | Game đang tắt |
| 404 | `NOT_FOUND` | Không có game với `game_code` này |
| 403 | `USER_BANNED` | Bị ban. `data` là `{"reason":"...","expires_at":null}`; `null` là vĩnh viễn |
| 409 | `USERNAME_TAKEN`, `EMAIL_TAKEN` | |
| 429 | `RATE_LIMITED` | Thử quá nhiều lần |
