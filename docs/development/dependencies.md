# Dependencies

Versions pinned for `1.0.0-beta`, as of 2026-12-29. These tables must match `go.mod`, `web/admin/package.json` and `deploy/`.

## Tools and images

| Component | Version | Declared in |
|---|---|---|
| Go (minimum) | 1.26.12 | `go.mod` |
| Go build image | `golang:1.26.12-alpine` | `deploy/Dockerfile` |
| Web build image (Node) | `node:24.24.0-alpine` | `deploy/Dockerfile` |
| Runtime image | `gcr.io/distroless/static-debian12:nonroot` | `deploy/Dockerfile` |
| PostgreSQL | `postgres:16.16-alpine` | `deploy/docker-compose.yml` |

The distroless image has no version tags, so it still changes with new Debian 12 releases. The other tags pin a version number but not a digest.

## Go libraries

| Module | Version |
|---|---|
| `github.com/jackc/pgx/v5` | v5.13.0 |
| `golang.org/x/crypto` | v0.62.0 |
| `golang.org/x/image` | v0.49.0 |

Indirect libraries and checksums are in `go.mod` and `go.sum`.

## Web libraries

| Package | Version |
|---|---|
| `react`, `react-dom` | 19.3.1 |
| `lucide-react` | 1.96.0 |
| `vite` | 8.4.6 |
| `@vitejs/plugin-react` | 6.4.0 |
| `typescript` | 7.1.2 |
| `@types/react` | 19.3.4 |
| `@types/react-dom` | 19.3.0 |

`package.json` states exact versions (no `^`); `package-lock.json` also locks indirect packages. Install with `npm ci`.

## Upgrading

- **Go:** `go get <module>@<version>`, `go mod tidy`, run the tests.
- **npm:** `npm --prefix web/admin install <package>@<version> --save-exact`, then `npm --prefix web/admin run build`.
- **Images:** change the tag in `deploy/` and rebuild. A PostgreSQL patch release within 16 only needs a new tag; a new major version needs a dump and restore ([backups](../operations/deployment.md#backups)).

Update these tables in the same change.
