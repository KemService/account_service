# API nội bộ và tích hợp Matchmaking

Account Service đóng vai `user_service` trong tài liệu của Game Matchmaking Server. Tổng quan cho dịch vụ khác: [API cho dịch vụ](service-api.md).

```http
POST http://<host>:8092/internal/users/authenticate
Authorization: Bearer <SECRET_KEY>
Content-Type: application/json

{"access_token":"<token người chơi>","game_code":"chess","read_user_data":true}
```

```json
{"success":true,"error_code":"","error_message":"","data":{"user_id":"<uuid>","user_data":{"mmr":1500},"user_data_version":3}}
```

Khi thành công, `error_code` và `error_message` là chuỗi rỗng.

`read_user_data` không bắt buộc, mặc định `false`: khi đó `data` chỉ có `{"user_id":"<uuid>"}`. Dịch vụ cần `user_data`, gồm cả Matchmaking, phải gửi `true`.

Kiểm tra theo thứ tự; khi lỗi `data` là `null`:

| Trường hợp | HTTP và `error_code` |
|---|---|
| Key sai, đã tắt hoặc đã xóa | 401 `UNAUTHORIZED` |
| Body thiếu hoặc sai | 400 `INVALID_REQUEST` |
| Token sai, hết hạn, đã thu hồi | 403 `INVALID_TOKEN` |
| Game không tồn tại | 404 `NOT_FOUND` |
| Game đang tắt | 403 `GAME_DISABLED` |
| Bị ban toàn cục hoặc ở game này | 403 `USER_BANNED`, `error_message` kèm lý do |

## Data token

Hai trường **không bắt buộc** để lấy luôn [data token](../api/game-data.md#data-token), chỉ có hiệu lực khi `read_user_data` là `true`.

```json
{"access_token":"<token người chơi>","game_code":"chess","read_user_data":true,"create_data_token":true,"data_token_expires_in":600}
```

- `create_data_token`: mặc định `false`.
- `data_token_expires_in`: giây, mặc định 300, từ 1 đến 86400; bỏ qua (cả khi sai) nếu không tạo token. Ngoài khoảng này trả 400 `INVALID_REQUEST`.
- Khi tạo, `data` có thêm `data_token` và `data_token_expires_at`. Token tính là do dịch vụ tạo.

## Đọc và ghi user_data

Matchmaking và dịch vụ khác ghi `user_data` bằng cùng SECRET_KEY, dùng `user_data_version` ở trên làm `version`: xem [API cho dịch vụ](service-api.md#đọc-và-ghi-user_data).

## Cấu hình Matchmaking

Trên trang Admin của Account Service, mở **Management → Service keys → Create key** (cần quyền **Can manage service keys and social login**). Key chỉ hiện một lần; chép vào `USER_SERVICE_SECRET` rồi khởi động lại Matchmaking.

```sh
AUTH_MODE=enabled
USER_SERVICE_URL=http://host.docker.internal:8092
USER_SERVICE_SECRET=<key vừa tạo>
```

`host.docker.internal` tới được cổng bind `127.0.0.1` trên Docker Desktop. Trên Linux, đặt `INTERNAL_BIND` là địa chỉ mạng riêng hoặc địa chỉ bridge của Docker, và không mở cổng này ra Internet.

Game Code của game trên Matchmaking phải trùng `code` của game trên trang Admin của Account Service.
