# Môi trường và test

Phiên bản công cụ: [Phụ thuộc](dependencies.md). Chạy dịch vụ: [Cài đặt](../operations/install.md).

## Kiểm tra mã

```powershell
go vet ./...
```

## Test

Test cần một PostgreSQL trống; mỗi test tạo schema riêng rồi xóa. Không đặt `TEST_DATABASE_URL` thì các test dùng database bị bỏ qua, nên `go test` vẫn báo đạt.

```powershell
$env:TEST_DATABASE_URL='postgres://user:password@127.0.0.1:5432/dbname?sslmode=disable'; go test ./...
```

Compose không mở cổng PostgreSQL ra máy chủ, nên chạy một container riêng cho test:

```powershell
docker run --rm -d --name account-test-db -e POSTGRES_PASSWORD=test -p 127.0.0.1:55432:5432 postgres:16.16-alpine
```

```powershell
$env:TEST_DATABASE_URL='postgres://postgres:test@127.0.0.1:55432/postgres?sslmode=disable'; go test ./...
```

```powershell
docker stop account-test-db
```

Gọi ra Google, Facebook, Apple được giả lập qua `config.Config.OutboundHTTP`.

## Trang Admin

Chạy dịch vụ (cổng `8091`), rồi dev server; `/api` được proxy sang `127.0.0.1:8091`, đổi bằng `ADMIN_API_PROXY_TARGET`.

```powershell
npm --prefix web/admin ci
```

```powershell
npm --prefix web/admin run dev
```

Kiểm tra kiểu và build:

```powershell
npm --prefix web/admin run build
```

## Makefile

`build`, `vet`, `test`, `web`, `up`, `down`.
