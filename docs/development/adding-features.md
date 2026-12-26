# Thêm tính năng

## Thêm route

1. Viết nghiệp vụ trong service của module, trả `*fault.Error` cho lỗi của người dùng.
2. Gắn route trong hàm `Register…` của module (mẫu `"GET /api/v1/..."`). SQL luôn dùng tham số; lấy id người dùng từ `httpx.ActorFrom`, không từ request.
3. Bọc đúng lớp bảo vệ:

| Đối tượng | Lớp bảo vệ |
|---|---|
| Người chơi | `auth.Service.Guard` (token hợp lệ, không bị ban). `session` khi người bị ban vẫn được gọi |
| Admin | `guard.Read`, `guard.Write`, `guard.ManageKeys` |
| Dịch vụ game | `servicekey.Service.Guard` |

4. Đọc body bằng `httpx.Decode`, trả bằng `httpx.OK`, `httpx.Created`, `httpx.Error`.
5. Thao tác của admin thì gọi `audit.Record`.
6. Thêm test trong `test/`.

Route người chơi hoặc `/internal`: sửa **cùng lúc** danh sách ở `web/admin/src/pages/ApiUrls.tsx` và tài liệu ([client](../api/client.md) hoặc [dịch vụ](../integration/service-api.md)). `/internal` chỉ gắn vào mux nội bộ.

## Thêm module

1. Tạo `internal/<module>/`, có `NewService` và hàm `Register…`.
2. Khai báo interface cho thứ cần từ module khác ngay trong module này.
3. Nối trong `Build` ở `internal/app/app.go`.

Không tạo package `utils` hay `common`.

## Thêm mã lỗi

Thêm hằng trong `internal/platform/fault/codes.go` và ghi vào [bảng mã lỗi](../api/errors.md). Đổi giá trị mã đã có là phá hợp đồng API.

## Đổi authenticate

`/internal/users/authenticate` phải giữ [hợp đồng với Matchmaking](../integration/matchmaking.md).

## Trang Admin

Web chỉ hiển thị và gọi API; quyền và nghiệp vụ nằm ở API. Giao diện theme light, tiếng Anh, switch thay checkbox, card mở/đóng được, mỗi card một dòng. Trang mới khai trong `web/admin/src/main.tsx`.
