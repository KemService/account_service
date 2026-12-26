# Mở rộng

Dịch vụ được thiết kế để **chạy một instance**.

## Tăng tải trên một instance

- **RAM và CPU:** mật khẩu băm bằng Argon2id, mỗi lần dùng 64 MiB. Số lần băm đồng thời là `max(2, GOMAXPROCS/2)`, request khác xếp hàng. Đăng nhập chậm khi đông thì thêm CPU, và chừa 64 MiB cho mỗi lần băm đồng thời.
- **Database:** pool kết nối theo mặc định của `pgx`. Chạy ngoài Docker có thể thêm `pool_max_conns=<n>` vào `DATABASE_URL`; với Compose phải sửa dòng `DATABASE_URL` trong `deploy/docker-compose.yml`.
- **`user_data`:** mỗi người mỗi game tối đa 1024 KB. Đặt giới hạn nhỏ cho game không cần nhiều (trang **Games**).

## Chạy nhiều instance

Phiên, cấu hình trên trang Admin và dữ liệu đều ở database, nên instance nào phục vụ request cũng được. Migration dùng khóa advisory nên hai instance khởi động cùng lúc không chạy trùng.

Phần còn thiếu: **bộ đếm giới hạn tần suất nằm trong bộ nhớ** (`internal/platform/ratelimit`). Với N instance, mỗi instance đếm riêng nên giới hạn thử mật khẩu, theo IP và gửi mã email lỏng đi tới N lần, và khởi động lại là mất bộ đếm. Trước khi chạy nhiều instance, chuyển bộ đếm sang kho dùng chung (ví dụ Redis hoặc bảng PostgreSQL) với cùng ba phương thức `Hit`, `Count`, `Reset`, rồi nối ở `internal/app/app.go`.

Giới hạn riêng của mã email (hết hạn, số lần nhập sai, khoảng cách 60 giây giữa hai lần gửi) lưu trong database nên vẫn đúng.
