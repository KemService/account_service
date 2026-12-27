# API cho dịch vụ

Dành cho người làm service phía server (matchmaking, game server, bảng xếp hạng...). Mọi route nằm trên cổng dịch vụ `8092`, không có trên cổng công khai.

| Route | Tác dụng | Chi tiết |
|---|---|---|
| `POST /internal/users/authenticate` | Kiểm tra token người chơi cho một game | [Hợp đồng](matchmaking.md) |
| `GET /internal/users/{user_id}/data/{game_code}` | Đọc `user_data` | [bên dưới](#đọc-và-ghi-user_data) |
| `PUT /internal/users/{user_id}/data/{game_code}` | Ghi `user_data` | [bên dưới](#đọc-và-ghi-user_data) |
| `GET /internal/data/{game_code}?user_ids=` | Đọc `user_data` của nhiều người chơi | [bên dưới](#đọc-và-ghi-nhiều-người-chơi) |
| `PUT /internal/data/{game_code}` | Ghi `user_data` của nhiều người chơi | [bên dưới](#đọc-và-ghi-nhiều-người-chơi) |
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

Cả hai trả `data` gồm `user_data` và `version` (chưa có dữ liệu là `{}` và `0`). `PUT` ghi đè toàn bộ và bắt buộc gửi `version` đã đọc, lấy từ `GET`.

`version` đã cũ (người chơi hoặc dịch vụ khác vừa ghi) thì không ghi gì, trả 409 `DATA_CONFLICT` với `data` là bản hiện tại: gộp thay đổi vào đó rồi ghi lại với `version` mới.

Người chơi bị ban vẫn đọc và ghi được, ví dụ để lưu kết quả trận kết thúc sau khi bị ban. Mọi key đang bật ghi được mọi game.

**Đừng tin nội dung `user_data`:** client của người chơi cũng ghi được và Account Service không kiểm tra. Không dùng nó làm nguồn duy nhất để xếp trận, tính thưởng hay tiền trong game; `version` không chống gian lận.

## Đọc và ghi nhiều người chơi

Nhiều người chơi trong **một game**, tối đa 20 mỗi lần.

```http
GET http://<host>:8092/internal/data/{game_code}?user_ids=<id1>,<id2>
Authorization: Bearer <SECRET_KEY>
```

```http
PUT http://<host>:8092/internal/data/{game_code}
Authorization: Bearer <SECRET_KEY>

{"items":[{"user_id":"<id1>","user_data":{"mmr":1510},"version":3},{"user_id":"<id2>","user_data":{"mmr":1490},"version":6}]}
```

Cả hai trả 200, `data` là một dãy kết quả đúng thứ tự gửi lên, mỗi phần tử gửi lên một kết quả:

```json
{"success":true,"error_code":"","error_message":"","data":[
  {"user_id":"<id1>","error_code":"","error_message":"","data":{"user_data":{"mmr":1510},"version":4}},
  {"user_id":"<id2>","error_code":"DATA_CONFLICT","error_message":"...","data":{"user_data":{"mmr":1500},"version":7}}
]}
```

**Phải kiểm tra `error_code` của từng phần tử:** 200 không có nghĩa mọi phần tử đã thành công. Mỗi người chơi được đọc, ghi độc lập, phần tử lỗi không chặn phần tử khác. Quy tắc `version` và người bị ban giống API một người chơi.

| `error_code` của phần tử | Trường hợp |
|---|---|
| `NOT_FOUND` | Người chơi không tồn tại hoặc `user_id` không phải UUID |
| `ACCOUNT_ARCHIVED` | Người chơi đã yêu cầu xóa tài khoản |
| `DATA_CONFLICT` | `version` đã cũ; `data` là bản hiện tại |
| `VALIDATION_ERROR` | `user_data` hoặc `version` sai; `user_id` lặp lại (chỉ lần đầu được xử lý); phần tử từ thứ 21 trở đi (không đọc, không ghi) |
| `INVALID_REQUEST` | Phần tử sai kiểu |
| `INTERNAL_ERROR` | Lỗi phía server với riêng phần tử đó |

Cả request bị từ chối, không ghi gì, khi: key sai, game không tồn tại hoặc đang tắt, body không phải JSON hoặc lớn hơn 40 MB, không có người chơi nào (400 `INVALID_REQUEST`).

## Lỗi

| Trường hợp | HTTP và `error_code` |
|---|---|
| Key sai, đã tắt hoặc đã xóa | 401 `UNAUTHORIZED` |
| `user_id`, người chơi hoặc game không tồn tại | 404 `NOT_FOUND` |
| Game đang tắt | 403 `GAME_DISABLED` |
| Người chơi đã yêu cầu xóa tài khoản | 403 `ACCOUNT_ARCHIVED` |
| Body không phải JSON | 400 `INVALID_REQUEST` |
| `user_data` không phải object, quá giới hạn của game, thiếu `version` | 400 `VALIDATION_ERROR` |
| `version` đã cũ | 409 `DATA_CONFLICT` |

Lỗi của authenticate ở [hợp đồng](matchmaking.md).
