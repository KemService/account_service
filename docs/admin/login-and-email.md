# Đăng nhập và email

Các trang ở đây cần quyền **Can manage service keys and social login**; thay đổi có hiệu lực ngay.

## Config

**Administration → Config**

- **Allow new guest accounts:** mặc định tắt. Tắt thì khách cũ vẫn đăng nhập được. Khách bị ban tạo được tài khoản khách mới (chỉ có giới hạn tần suất theo IP); tắt nếu bị lạm dụng. Tài khoản khách bỏ hoang không tự xóa.
- **Archive days:** số ngày giữ tài khoản lưu trữ trước khi được xóa hẳn (1–3650). Áp dụng cả cho tài khoản đã lưu trữ.

## Social login

**Administration → Social login.** Server cần gọi ra được Google, Apple, Facebook ([Triển khai](../operations/deployment.md#kết-nối-ra-ngoài)).

| Provider | Cần nhập |
|---|---|
| Google | OAuth client ID của từng nền tảng (Android, iOS, web), tối đa 10 |
| Apple | Bundle ID của app, Services ID nếu đăng nhập trên web; Team ID, Key ID và private key (`.p8`) để thu hồi token khi người chơi xóa tài khoản |
| Facebook | Đúng một App ID; App Secret nếu game gửi access token |

Secret được mã hóa bằng `SECRETS_ENCRYPTION_KEY`: đặt biến này rồi khởi động lại mới lưu được.

### Data deletion URL của Facebook

Lưu App Secret, chép URL ở thẻ Facebook vào mục Data Deletion Request URL của app. URL phải là HTTPS công khai nên cần đặt `PUBLIC_API_URL`. Khi Facebook gửi yêu cầu:

- Còn cách đăng nhập khác: chỉ gỡ liên kết Facebook (tên và email trong hồ sơ giữ nguyên).
- Chỉ có Facebook, hoặc đang bị ban toàn cục: lưu trữ tài khoản.

## Email

**Administration → Email.** Dùng để gửi mã xác minh email và mã đặt lại mật khẩu. Chưa bật thì người chơi không xác minh được email và không lấy lại được mật khẩu.

1. Nhập host, port, kiểu mã hóa (STARTTLS, TLS hoặc None), username, password, địa chỉ và tên người gửi, bấm **Save**.
2. Dùng **Send a test email**.
3. Bật **Send email** và lưu.

- Password được mã hóa bằng `SECRETS_ENCRYPTION_KEY`; đặt biến này trước khi lưu. Đổi host thì phải nhập lại password.
- **None** không mã hóa, chỉ dùng cho relay nội bộ không cần đăng nhập.
