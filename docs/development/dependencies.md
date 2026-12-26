# Phụ thuộc

Phiên bản được ghim tại thời điểm 2026-12-27. Bảng này phải khớp với `go.mod`, `web/admin/package.json`, `deploy/`.

## Công cụ và image

| Thành phần | Phiên bản | Khai ở |
|---|---|---|
| Go (tối thiểu) | 1.26.0 | `go.mod` |
| Image build Go | `golang:1.26.12-alpine` | `deploy/Dockerfile` |
| Image build web (Node) | `node:24.24.0-alpine` | `deploy/Dockerfile` |
| Image chạy | `gcr.io/distroless/static-debian12:nonroot` | `deploy/Dockerfile` |
| PostgreSQL | `postgres:16.16-alpine` | `deploy/docker-compose.yml` |

Image distroless không có tag theo phiên bản nên vẫn đổi theo bản mới của Debian 12. Các tag khác ghim số phiên bản nhưng không ghim digest.

## Thư viện Go

| Module | Phiên bản |
|---|---|
| `github.com/jackc/pgx/v5` | v5.13.0 |
| `golang.org/x/crypto` | v0.62.0 |

Thư viện gián tiếp và checksum ở `go.mod`, `go.sum`.

## Thư viện web

| Gói | Phiên bản |
|---|---|
| `react`, `react-dom` | 19.3.1 |
| `lucide-react` | 1.96.0 |
| `vite` | 8.4.6 |
| `@vitejs/plugin-react` | 6.4.0 |
| `typescript` | 7.1.2 |
| `@types/react` | 19.3.4 |
| `@types/react-dom` | 19.3.0 |

`package.json` ghi đúng phiên bản (không có `^`); `package-lock.json` khóa cả gói gián tiếp. Cài bằng `npm ci`.

## Nâng cấp

- **Go:** `go get <module>@<phiên bản>`, `go mod tidy`, chạy test.
- **npm:** `npm --prefix web/admin install <gói>@<phiên bản> --save-exact`, rồi `npm --prefix web/admin run build`.
- **Image:** đổi tag trong `deploy/`, build lại. PostgreSQL lên bản vá trong 16 chỉ cần đổi tag; lên major khác phải dump và restore ([sao lưu](../operations/deployment.md#sao-lưu)).

Cập nhật bảng này trong cùng thay đổi.
