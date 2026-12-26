# user_data

[← API cho Game Client](client.md)

Mỗi người chơi có một JSON object riêng cho từng game, tìm theo `game_code`.

| Route | Tác dụng |
|---|---|
| `GET /api/v1/me/data/{game_code}` | Trả `user_data` và `version`; chưa có là `{}` và `0` |
| `PUT /api/v1/me/data/{game_code}` | Ghi đè **toàn bộ**, chưa có thì tạo; trả `user_data` đã lưu và `version` mới |

```http
PUT /api/v1/me/data/chess

{"user_data":{"skin":"gold"},"version":3}
```

- `user_data` là một JSON object, không chứa ký tự `\u0000`. Giới hạn đặt riêng cho từng game (mặc định 512 KB, tối đa 1024 KB), tính trên JSON đã bỏ khoảng trắng; cả body tối đa 2 MB.
- `version` tăng 1 sau mỗi lần ghi và bắt buộc gửi khi ghi: đúng số đã đọc, `0` nếu chưa có dữ liệu.

## Data token

Token ngắn hạn để trao quyền đọc, ghi `user_data` của **một người chơi trong một game** cho bên không có access token hay SECRET_KEY. Ai cầm token đều dùng được, nên chỉ đưa cho bên bạn tin.

| Route | Xác thực | Tác dụng |
|---|---|---|
| `GET /api/v1/me/data/{game_code}?create_data_token=true` | access token | Đọc và tạo token cho chính mình |
| `GET /api/v1/data` | data token | Trả `user_data` và `version` |
| `PUT /api/v1/data` | data token | Ghi đè **toàn bộ**; thành công thì token bị xóa |

```http
GET /api/v1/me/data/chess?create_data_token=true&data_token_expires_in=600
Authorization: Bearer <access_token>
```

```json
{"success":true,"error_code":"","error_message":"","data":{"user_data":{},"version":0,"data_token":"...","data_token_expires_at":"..."}}
```

Không có API tạo token riêng. `create_data_token` mặc định `false`; `data_token_expires_in` tính bằng giây, mặc định 300, từ 1 đến 86400 (24 giờ), bỏ qua khi không tạo token. Token chỉ trả một lần. `GET /api/v1/data` không tạo được token mới.

```http
PUT /api/v1/data
Authorization: Bearer <data_token>

{"user_data":{"skin":"gold"},"version":3}
```

- Đọc không giới hạn số lần cho đến khi token hết hạn hoặc đã ghi.
- Ghi thành công đúng **một lần**. Ghi lỗi (409, 400...) thì token vẫn còn.
- Nếu `PUT` đã lưu nhưng mất phản hồi, gửi lại sẽ nhận 401: kiểm tra bằng token mới hoặc API khác.
- Nhiều token dùng song song được; `version` chống chúng đè lên nhau.
- Token do người chơi tạo mất khi đăng xuất phiên đã tạo nó.
- Người chơi bị ban không tạo, đọc hay ghi được bằng data token.
- Dịch vụ game cũng [lấy được token](../integration/service-api.md#data-token).

Lỗi: 401 `INVALID_TOKEN` (sai, hết hạn hoặc đã ghi), 403 `USER_BANNED`, `ACCOUNT_ARCHIVED`, `GAME_DISABLED`, và các lỗi ghi bên dưới.

## Xung đột

Dịch vụ game cũng ghi được `user_data`, nên `version` của bạn có thể đã cũ. Khi đó server không ghi gì và trả 409 `DATA_CONFLICT` kèm bản hiện tại để gộp thay đổi rồi ghi lại với `version` mới:

```json
{"success":false,"error_code":"DATA_CONFLICT","error_message":"...","data":{"user_data":{"mmr":1510},"version":4}}
```

## Lỗi khác

`NOT_FOUND` (không có game), `GAME_DISABLED`, `USER_BANNED` (ban toàn cục hoặc ở game này), `VALIDATION_ERROR` (không phải object, quá giới hạn, thiếu `version`).

`version` chỉ chống ghi đè bằng bản cũ, không chống gian lận: client ghi được mọi giá trị.
