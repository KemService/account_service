# Trang Admin

Dành cho người quản trị. Mở tại `http://127.0.0.1:8091` (cổng Admin). Giao diện tiếng Anh.

| Việc | Đọc |
|---|---|
| Tài khoản admin, quyền, nhật ký | [Tài khoản và quyền](admin/accounts.md) |
| Tra người chơi, ban, đăng xuất, tài khoản đã xóa | [Người chơi](admin/players.md) |
| Thêm game, cấp key cho dịch vụ | [Games và Service keys](admin/games-and-keys.md) |
| Đăng nhập khách, mạng xã hội, email | [Đăng nhập và email](admin/login-and-email.md) |

## Bản đồ menu

| Trang | Ai thấy |
|---|---|
| **Management:** Players, Archived accounts, Bans, Game data, Games | Admin đã duyệt |
| **Management:** Service keys | Quyền **Can manage service keys and social login** |
| **Administration:** API URLs, Audit log | Admin đã duyệt |
| **Administration:** Social login, Email, Config | Quyền **Can manage service keys and social login** |
| **Administration:** Admins | Chỉ root |
| **My account:** Profile, Change password, Sessions | Mọi admin |

Trang Admin chỉ cho **xem** hồ sơ và game data của người chơi: không sửa, không đặt lại mật khẩu.
