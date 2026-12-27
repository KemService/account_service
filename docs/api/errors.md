# Mã lỗi

[← API cho Game Client](client.md)

## API người chơi

| HTTP | `error_code` | Ý nghĩa |
|---|---|---|
| 400 | `VALIDATION_ERROR` | `data.field` là trường sai |
| 400 | `INVALID_REQUEST` | Body không phải JSON object |
| 400 | `INVALID_CODE` | Mã email sai, hết hạn, đã dùng hoặc nhập sai quá 5 lần |
| 401 | `INVALID_CREDENTIALS` | Sai username, mật khẩu hoặc `guest_token` |
| 401 | `INVALID_TOKEN` | Token hết hạn hoặc đã thu hồi: thử refresh, rồi đăng nhập lại. |
| 401 | `SOCIAL_TOKEN_INVALID` | Token Google, Facebook, Apple sai, hết hạn hoặc không thuộc tài khoản này: đăng nhập lại bằng SDK |
| 403 | `USER_BANNED` | Bị ban. `data` là `{"reason":"...","expires_at":null}`; `null` là vĩnh viễn |
| 403 | `ACCOUNT_ARCHIVED` | Tài khoản đã yêu cầu xóa. `data` là `{"archived_at":"...","deletable_at":"..."}`: liên hệ hỗ trợ để khôi phục |
| 403 | `PROVIDER_DISABLED` | Cách đăng nhập này (kể cả khách) chưa bật |
| 403 | `GAME_DISABLED` | Game đang tắt |
| 404 | `NOT_FOUND` | Không có game với `game_code` này, hoặc đường dẫn, tài nguyên không tồn tại |
| 409 | `USERNAME_TAKEN`, `EMAIL_TAKEN` | Đã có người dùng |
| 409 | `IDENTITY_IN_USE` | Tài khoản mạng xã hội đã gắn với người chơi khác |
| 409 | `PROVIDER_ALREADY_LINKED` | Đã liên kết một tài khoản của provider này |
| 409 | `LAST_LOGIN_METHOD` | Không thể hủy cách đăng nhập cuối cùng |
| 409 | `DATA_CONFLICT` | `version` của `user_data` đã cũ; `data` là bản hiện tại |
| 429 | `RATE_LIMITED` | Thử quá nhiều lần: chờ rồi thử lại |
| 500 | `INTERNAL_ERROR` | Lỗi máy chủ. Gửi header `X-Request-Id` cho người vận hành |
| 503 | `SERVICE_UNAVAILABLE` | Provider hoặc máy chủ mail đang lỗi hay chưa cấu hình, hoặc database chưa sẵn sàng |

## API nội bộ

`UNAUTHORIZED` (401) là SECRET_KEY sai; xem [API cho dịch vụ](../integration/service-api.md#lỗi). `BATCH_LIMIT_EXCEEDED` chỉ có ở từng phần tử của [API nhiều phần tử](../integration/service-api.md#api-nhiều-phần-tử): gửi lại phần tử đó ở lần sau.

## API Admin

Chỉ trang Admin gặp:

| HTTP | `error_code` | Ý nghĩa |
|---|---|---|
| 401 | `UNAUTHENTICATED` | Chưa đăng nhập hoặc phiên hết hạn |
| 403 | `FORBIDDEN` | Thiếu quyền |
| 403 | `PENDING_APPROVAL` | Tài khoản chờ duyệt |
| 403 | `ACCOUNT_DISABLED` | Tài khoản bị khóa |
| 403 | `CSRF_HEADER_MISSING` | Request thay đổi dữ liệu thiếu `X-Requested-With: XMLHttpRequest` |
| 409 | `INVALID_STATUS_TRANSITION` | Thao tác không hợp với trạng thái hiện tại |
| 409 | `GAME_CODE_TAKEN` | Game code đã tồn tại |
