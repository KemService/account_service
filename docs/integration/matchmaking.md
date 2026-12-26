# API nội bộ và tích hợp Matchmaking

Account Service đóng vai `user_service` trong tài liệu của Game Matchmaking Server.

```http
POST http://<host>:8092/internal/users/authenticate
Authorization: Bearer <SECRET_KEY>
Content-Type: application/json

{"access_token":"<token người chơi>","game_code":"chess"}
```

```json
{"success":true,"error_code":"","error_message":"","data":{"user_id":"<uuid>","user_data":{"mmr":1500},"user_data_version":3}}
```

Khi thành công, `error_code` và `error_message` là chuỗi rỗng.

Kiểm tra theo thứ tự; khi lỗi `data` là `null`:

| Trường hợp | HTTP và `error_code` |
|---|---|
| Key sai, đã tắt hoặc đã xóa | 401 `UNAUTHORIZED` |
| Body thiếu hoặc sai | 400 `INVALID_REQUEST` |
| Token sai, hết hạn, đã thu hồi | 403 `INVALID_TOKEN` |
| Game không tồn tại | 404 `NOT_FOUND` |
| Game đang tắt | 403 `GAME_DISABLED` |
| Bị ban toàn cục hoặc ở game này | 403 `USER_BANNED`, `error_message` kèm lý do |

## Đọc và ghi user_data

Dịch vụ game đọc, ghi `user_data` bằng `user_id` và `SECRET_KEY`, không cần token người chơi.

```http
GET http://<host>:8092/internal/users/{user_id}/data/{game_code}
PUT http://<host>:8092/internal/users/{user_id}/data/{game_code}
Authorization: Bearer <SECRET_KEY>

{"user_data":{"mmr":1510},"version":3}
```

Cả hai trả `data` gồm `user_data` và `version` (chưa có dữ liệu là `{}` và `0`). `PUT` ghi đè toàn bộ và bắt buộc gửi `version` đã đọc, lấy từ `GET` hoặc `user_data_version` của authenticate.

`version` đã cũ (người chơi hoặc dịch vụ khác vừa ghi) thì không ghi gì, trả 409 `DATA_CONFLICT` với `data` là bản hiện tại: gộp thay đổi vào đó rồi ghi lại với `version` mới.

| Trường hợp | HTTP và `error_code` |
|---|---|
| Key sai, đã tắt hoặc đã xóa | 401 `UNAUTHORIZED` |
| `user_id`, người chơi hoặc game không tồn tại | 404 `NOT_FOUND` |
| Game đang tắt | 403 `GAME_DISABLED` |
| Người chơi đã yêu cầu xóa tài khoản | 403 `ACCOUNT_ARCHIVED` |
| Body không phải JSON | 400 `INVALID_REQUEST` |
| `user_data` không phải object, quá giới hạn của game, hoặc thiếu `version` | 400 `VALIDATION_ERROR` |
| `version` đã cũ | 409 `DATA_CONFLICT` |

Người chơi bị ban vẫn đọc và ghi được, ví dụ để lưu kết quả trận kết thúc sau khi bị ban. Mọi key đang bật ghi được mọi game.

## Cấu hình Matchmaking

Trên trang Admin của Account Service, mở **Management → Service keys → Create key** (cần quyền **Can manage service keys and social login**). Key chỉ hiện một lần; chép vào `USER_SERVICE_SECRET` rồi khởi động lại Matchmaking.

```sh
AUTH_MODE=enabled
USER_SERVICE_URL=http://host.docker.internal:8092
USER_SERVICE_SECRET=<key vừa tạo>
```

`host.docker.internal` tới được cổng bind `127.0.0.1` trên Docker Desktop. Trên Linux, đặt `INTERNAL_BIND` là địa chỉ mạng riêng hoặc địa chỉ bridge của Docker, và không mở cổng này ra Internet.

Game Code của game trên Matchmaking phải trùng `code` của game trên trang Admin của Account Service.
