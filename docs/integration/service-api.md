# API cho dịch vụ

Dành cho người làm service phía server (matchmaking, game server, bảng xếp hạng...). Mọi route nằm trên cổng dịch vụ `8092`, không có trên cổng công khai.

| Route | Tác dụng | Chi tiết |
|---|---|---|
| `POST /internal/users/authenticate` | Kiểm tra token người chơi cho một game | [Hợp đồng](matchmaking.md) |
| `GET /internal/users/{user_id}/data/{game_code}` | Đọc `user_data` | [bên dưới](#đọc-và-ghi-user_data) |
| `PUT /internal/users/{user_id}/data/{game_code}` | Ghi `user_data` | [bên dưới](#đọc-và-ghi-user_data) |
| `GET /healthz` | Kiểm tra dịch vụ, không cần key | |

## SECRET_KEY

Gửi `Authorization: Bearer <SECRET_KEY>`. Xin admin tạo key ở **Management → Service keys** ([hướng dẫn](../admin/games-and-keys.md#service-keys)). Giữ key ở server, không nhúng vào game client.

Phản hồi dùng [khung chung](../api/client.md#quy-ước-chung). `game_code` là **Game code** đã khai ở trang **Games**.

## Đọc và ghi user_data

Không cần token người chơi.

```http
GET http://<host>:8092/internal/users/{user_id}/data/{game_code}
Authorization: Bearer <SECRET_KEY>
```

```http
PUT http://<host>:8092/internal/users/{user_id}/data/{game_code}
Authorization: Bearer <SECRET_KEY>

{"user_data":{"mmr":1510},"version":3}
```

Cả hai trả `data` gồm `user_data` và `version` (chưa có dữ liệu là `{}` và `0`). `PUT` ghi đè toàn bộ và bắt buộc gửi `version` đã đọc, lấy từ `GET` hoặc `user_data_version` của authenticate (khi gửi `read_user_data`).

`version` đã cũ (người chơi hoặc dịch vụ khác vừa ghi) thì không ghi gì, trả 409 `DATA_CONFLICT` với `data` là bản hiện tại: gộp thay đổi vào đó rồi ghi lại với `version` mới.

Người chơi bị ban vẫn đọc và ghi được, ví dụ để lưu kết quả trận kết thúc sau khi bị ban. Mọi key đang bật ghi được mọi game.

**Đừng tin nội dung `user_data`:** client của người chơi cũng ghi được và Account Service không kiểm tra. Không dùng nó làm nguồn duy nhất để xếp trận, tính thưởng hay tiền trong game; `version` không chống gian lận.

## Data token

Lấy token để một bên không có SECRET_KEY (ví dụ game client) đọc `user_data` của một người chơi và ghi **một lần**.

```http
GET http://<host>:8092/internal/users/{user_id}/data/{game_code}?create_data_token=true&data_token_expires_in=600
Authorization: Bearer <SECRET_KEY>
```

Ngoài `user_data` và `version`, `data` có thêm `data_token` và `data_token_expires_at`. Thời hạn mặc định 300 giây, tối đa 86400. Cũng lấy được khi [authenticate](matchmaking.md#data-token).

Bên nhận dùng `GET`, `PUT /api/v1/data` trên cổng công khai: xem [data token](../api/game-data.md#data-token). Token do dịch vụ tạo không mất khi người chơi đăng xuất, nhưng người bị ban không lấy hay dùng được (403 `USER_BANNED`).

## Lỗi

| Trường hợp | HTTP và `error_code` |
|---|---|
| Key sai, đã tắt hoặc đã xóa | 401 `UNAUTHORIZED` |
| `user_id`, người chơi hoặc game không tồn tại | 404 `NOT_FOUND` |
| Game đang tắt | 403 `GAME_DISABLED` |
| Người chơi đã yêu cầu xóa tài khoản | 403 `ACCOUNT_ARCHIVED` |
| Body không phải JSON | 400 `INVALID_REQUEST` |
| `user_data` không phải object, quá giới hạn của game, thiếu `version`, hoặc `create_data_token`, `data_token_expires_in` sai | 400 `VALIDATION_ERROR` |
| `version` đã cũ | 409 `DATA_CONFLICT` |

Lỗi của authenticate ở [hợp đồng](matchmaking.md).
