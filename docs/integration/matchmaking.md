# API nội bộ và tích hợp Matchmaking

Account Service đóng vai `user_service` trong tài liệu của Game Matchmaking Server.

```http
POST http://<host>:8092/internal/users/authenticate
Authorization: Bearer <SERVICE_SECRET>
Content-Type: application/json

{"access_token":"<token người chơi>","game_code":"chess"}
```

```json
{"success":true,"code":"OK","message":"OK","data":{"user_id":"<uuid>","user_data":{"mmr":1500}}}
```

Kiểm tra theo thứ tự; khi lỗi `data` là `null`:

| Trường hợp | HTTP và `code` |
|---|---|
| Sai secret | 401 `UNAUTHORIZED` |
| Body thiếu hoặc sai | 400 `INVALID_REQUEST` |
| Token sai, hết hạn, đã thu hồi | 403 `INVALID_TOKEN` |
| Game không tồn tại hoặc đang tắt | 400 `INVALID_REQUEST` |
| Bị ban toàn cục hoặc ở game này | 403 `USER_BANNED`, `message` kèm lý do |

## Cấu hình Matchmaking

```sh
AUTH_MODE=enabled
USER_SERVICE_URL=http://host.docker.internal:8092
USER_SERVICE_SECRET=<cùng giá trị SERVICE_SECRET>
```

`host.docker.internal` tới được cổng bind `127.0.0.1` trên Docker Desktop. Trên Linux, đặt `INTERNAL_BIND` là địa chỉ mạng riêng hoặc địa chỉ bridge của Docker, và không mở cổng này ra Internet.

Game Code của game trên Matchmaking phải trùng `code` của game trên trang Admin của Account Service.
