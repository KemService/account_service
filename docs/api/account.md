# Tài khoản

[← API cho Game Client](client.md)

## Hồ sơ

- `GET /api/v1/me`: hồ sơ; `email_verified` cho biết email đã xác minh.
- `PATCH /api/v1/me`: đổi `display_name`, `email`. Trường vắng mặt giữ nguyên, chuỗi rỗng là xóa. Không đổi được username.
- Đổi hoặc xóa email **đã xác minh** phải gửi `current_password` (nếu tài khoản có mật khẩu). Email mới ở trạng thái chưa xác minh.

## Đổi mật khẩu

`POST /api/v1/auth/password` với `current_password`, `new_password`. Đăng xuất mọi thiết bị khác.

- Sai mật khẩu hiện tại trả `VALIDATION_ERROR` với `data.field` là `current_password`.
- Tài khoản chưa có mật khẩu (chỉ mạng xã hội, hoặc khách) để `current_password` rỗng.
- `username` chỉ dành cho [khách đặt mật khẩu lần đầu](authentication.md#đăng-nhập-khách).

## Xác minh email

Mã gồm 6 chữ số, sống 10 phút, dùng một lần; nhập sai 5 lần thì phải xin mã mới. Gửi lại cách nhau ít nhất 60 giây, tối đa 5 mã mỗi giờ.

Người chơi thêm email (`register` hoặc `PATCH /me`), gọi `POST /api/v1/me/email/verification`, rồi gửi mã nhận được qua `POST /api/v1/me/email/verify`.

- Tài khoản có mật khẩu phải gửi `current_password` khi xin mã; tài khoản khác gửi `{}`.
- Nhiều tài khoản có thể khai cùng một email, nhưng chỉ một tài khoản xác minh được; tài khoản sau nhận `EMAIL_TAKEN`.
- Email do Google hoặc Apple xác nhận được đánh dấu đã xác minh khi tạo tài khoản.
- Máy chủ chưa cấu hình gửi mail trả `SERVICE_UNAVAILABLE`.

Game nên nhắc người chơi xác minh email: chưa xác minh thì không lấy lại được mật khẩu.

## Quên mật khẩu

Gọi `POST /api/v1/auth/password/forgot` với `email`, rồi `POST /api/v1/auth/password/reset` với `email`, `code`, `new_password`.

- `forgot` trả thành công dù có thư được gửi hay không: hãy báo người chơi "nếu email đã được xác minh, mã sẽ được gửi". Request vẫn có thể lỗi vì email sai định dạng, gọi quá nhiều hoặc máy chủ chưa cấu hình gửi mail.
- Chỉ gửi khi email đã xác minh và tài khoản có mật khẩu. Thư có kèm username.
- Đặt lại thành công đăng xuất mọi thiết bị; game đăng nhập lại bằng `/auth/login`.

## Xóa tài khoản

`POST /api/v1/me/delete` khóa tài khoản ngay và đăng xuất mọi thiết bị. Dữ liệu được giữ một thời gian để người chơi liên hệ hỗ trợ khôi phục, sau đó admin xóa hẳn. Game nên hiển thị `deletable_at` cho người chơi biết.

| Trường | Khi nào gửi |
|---|---|
| `current_password` | Tài khoản có mật khẩu (`has_password` ở `GET /api/v1/auth/identities`) |
| `provider`, `token` | Tài khoản không có mật khẩu: đăng nhập lại bằng SDK rồi gửi token mới |
| `guest_token` | Tài khoản khách |
| `authorization_code` | Tùy chọn, để thu hồi quyền của app trên Apple ID; gửi kèm `provider` là `apple` và `token` |

`data` trả về:

```json
{"archived_at":"2026-01-01T00:00:00Z","deletable_at":"2026-01-31T00:00:00Z","apple_revoked":true}
```

- Người chơi đã liên kết Apple: cho đăng nhập lại bằng Sign in with Apple ngay trước khi xóa để có `authorization_code` mới. Mã chỉ dùng một lần, sống 5 phút. Chỉ hỗ trợ mã lấy từ app iOS, không hỗ trợ mã lấy qua web có `redirect_uri`.
- Mã sai trả `SOCIAL_TOKEN_INVALID`, Apple đang lỗi trả `SERVICE_UNAVAILABLE`; cả hai trường hợp tài khoản chưa bị khóa. Có thể gọi lại không kèm mã.
- `apple_revoked` là `false` khi không gửi mã hoặc máy chủ chưa cấu hình private key: hướng dẫn người chơi tự gỡ app trong cài đặt Apple ID.
- Người đang bị ban vẫn xóa được. Đăng nhập vào tài khoản đã khóa trả `ACCOUNT_ARCHIVED`.
