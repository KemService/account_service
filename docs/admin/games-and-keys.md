# Games và Service keys

## Games

**Management → Games → Add game** (cần quyền ghi):

| Trường | Ghi chú |
|---|---|
| Game code | 1–64 ký tự `a-z A-Z 0-9 . _ -`, trùng với bên Matchmaking. **Không đổi được sau khi tạo** |
| Name | 1–128 ký tự |
| Max user data (KB) | Giới hạn `user_data` mỗi người chơi: 1–1024, mặc định 512 |

Mở một game để đổi tên, giới hạn, hoặc tắt **Players can sign in to this game**. Game tắt thì client và dịch vụ nhận `GAME_DISABLED`. Không có chức năng xóa game.

Hạ giới hạn không cắt dữ liệu đã lưu, chỉ chặn lần ghi sau vượt giới hạn.

## Service keys

Mỗi dịch vụ gọi `/internal` cần một SECRET_KEY. Cần quyền **Can manage service keys and social login**.

- **Create key:** đặt tên và mô tả. Giá trị key **chỉ hiện một lần**; database chỉ lưu băm.
- Tắt (**Key is active**) hoặc xóa có hiệu lực ngay ở request tiếp theo.
- Xoay key không gián đoạn: tạo key mới, đổi bên dịch vụ gọi, rồi tắt key cũ.
- Mọi key đang bật đọc, ghi được mọi game. Nên cấp mỗi dịch vụ một key để thu hồi riêng.
