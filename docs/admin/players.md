# Người chơi

## Tra cứu

- **Management → Players:** lọc theo ID, tên hoặc username, email, trạng thái, khách (**Guests only**), ngày tham gia. Mở một người để xem hồ sơ, cách đăng nhập và phiên.
- **Management → Game data:** xem `user_data` theo người chơi, game, ngày cập nhật.

`user_data` do cả client của người chơi và dịch vụ game ghi, Account Service không kiểm tra nội dung. Đừng coi nó là bằng chứng gian lận hay số dư thật.

## Đăng xuất phiên

Ở tab **Sessions** của người chơi: **Sign out** một thiết bị hoặc **Sign out all devices** (cần quyền ghi). Token khách (`guest_token`) không bị thu hồi.

## Ban

**Management → Bans → Ban player** (cần quyền ghi):

| Trường | Ghi chú |
|---|---|
| Player, Game | Không chọn game là ban toàn cục |
| Reason | Người chơi **đọc được**, 1–500 ký tự |
| Internal note | Chỉ admin thấy, tối đa 2000 ký tự |
| Permanent ban / Duration (hours) | Vĩnh viễn hoặc theo số giờ |

- Ban toàn cục: không đăng nhập, refresh hay dùng API người chơi được (vẫn đăng xuất và yêu cầu xóa tài khoản được). Dịch vụ game nhận `USER_BANNED`.
- Ban theo game: chỉ chặn `user_data` của game đó từ phía client và việc xác thực cho game đó.
- Dịch vụ game vẫn đọc, ghi `user_data` của người bị ban (để lưu kết quả trận).
- Gỡ sớm: mở lệnh ban còn hiệu lực, chọn **Lift ban**. Lịch sử giữ lại với trạng thái `In effect`, `Lifted` hoặc `Expired`.

## Tài khoản người chơi đã yêu cầu xóa

Người chơi yêu cầu xóa trong game thì tài khoản bị **lưu trữ**: không đăng nhập được, còn nguyên dữ liệu, username và email.

- **Khôi phục:** người chơi liên hệ hỗ trợ; sau khi xác minh đúng chủ tài khoản, mở người chơi trong **Management → Archived accounts** và chọn **Restore**.
- **Xóa hẳn:** ở **Archived accounts**, bật **Ready to delete only** (lâu nhất ở đầu), mở từng người, chọn **Delete permanently** và gõ lại username. Chỉ xóa được sau số ngày đặt ở **Config** (mặc định 30). Không hoàn tác được.

Lưu ý:

- Không có tác vụ tự xóa. App Store yêu cầu xóa thật chứ không chỉ khóa, nên kiểm tra danh sách này định kỳ.
- Xóa hẳn mất cả lệnh ban: người bị ban đăng ký lại được bằng cùng tài khoản mạng xã hội.
- Audit log vẫn giữ id người chơi. Dữ liệu theo `user_id` ở Matchmaking hay dịch vụ khác không tự xóa theo.
