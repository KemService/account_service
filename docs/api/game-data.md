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

## Xung đột

Dịch vụ game cũng ghi được `user_data`, nên `version` của bạn có thể đã cũ. Khi đó server không ghi gì và trả 409 `DATA_CONFLICT` kèm bản hiện tại để gộp thay đổi rồi ghi lại với `version` mới:

```json
{"success":false,"error_code":"DATA_CONFLICT","error_message":"...","data":{"user_data":{"mmr":1510},"version":4}}
```

## Lỗi khác

`NOT_FOUND` (không có game), `GAME_DISABLED`, `USER_BANNED` (ban toàn cục hoặc ở game này), `VALIDATION_ERROR` (không phải object, quá giới hạn, thiếu `version`).

`version` chỉ chống ghi đè bằng bản cũ, không chống gian lận: client ghi được mọi giá trị.
