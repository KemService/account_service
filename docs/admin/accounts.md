# Tài khoản và quyền

## Vòng đời tài khoản admin

1. Người mới tự đăng ký ở màn hình đăng nhập (username, mật khẩu, tên, email). Tài khoản ở trạng thái `pending`.
2. Root vào **Administration → Admins** và chọn **Approve** hoặc **Reject**. Từ chối là xóa tài khoản.
3. Tài khoản được duyệt có quyền đọc. Root bật thêm quyền bằng các switch.
4. Tắt **Account enabled** để khóa: mọi phiên bị đăng xuất ngay. Bật lại để mở.

Root được tạo lần đầu từ `ADMIN_INIT_*` ([Cài đặt](../operations/install.md)). Chỉ có một root; không khóa hay đổi quyền root được.

## Quyền

| Quyền | Cho phép |
|---|---|
| Đọc (mặc định) | Xem người chơi, ban, game data, game, API URLs, audit log |
| **Can make changes** | Ban/gỡ ban, đăng xuất phiên người chơi, khôi phục hoặc xóa hẳn tài khoản lưu trữ, thêm/sửa game |
| **Can manage service keys and social login** | Service keys, Social login, Email, Config |

Hai quyền sau độc lập: quyền ghi không bao gồm quyền quản lý key. Chỉ root cấp được.

## Tài khoản của bạn

- **Profile:** đổi tên và email.
- **Change password:** đổi xong, mọi trình duyệt khác bị đăng xuất.
- **Sessions:** xem và đăng xuất các trình duyệt đang đăng nhập.

Đăng nhập sai quá nhiều lần bị tạm chặn (mặc định 5 lần trong 15 phút). Root quên mật khẩu thì không có chức năng đặt lại.

## Audit log

**Administration → Audit log** ghi đăng nhập (cả lần sai), thay đổi quyền, ban, thao tác trên người chơi, game, key và cấu hình, kèm người làm, IP và thời điểm. Lọc theo **Action**, **Actor**, **Date**.
