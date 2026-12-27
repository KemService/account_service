# Setup and testing

Tool versions: [Dependencies](dependencies.md). Running the service: [Installation](../operations/install.md).

## Code checks

```powershell
go vet ./...
```

## Tests

Tests need an empty PostgreSQL database; each test creates its own schema and drops it. Without `TEST_DATABASE_URL`, tests that use the database are skipped, so `go test` still reports success.

```powershell
$env:TEST_DATABASE_URL='postgres://<db-user>:<db-password>@<db-host>:<db-port>/<db-name>?sslmode=disable'; go test ./...
```

Compose does not publish the PostgreSQL port to the host, so run a separate container for tests:

```powershell
docker run --rm -d --name account-test-db -e POSTGRES_PASSWORD=test -p <private-address>:<db-port>:5432 postgres:16.16-alpine
```

```powershell
$env:TEST_DATABASE_URL='postgres://postgres:test@<db-host>:<db-port>/postgres?sslmode=disable'; go test ./...
```

```powershell
docker stop account-test-db
```

Calls to Google, Facebook and Apple are faked through `config.Config.OutboundHTTP`.

## Admin site

Run the service, then the dev server. `/api` is proxied to the Admin port on this machine; set `ADMIN_API_PROXY_TARGET` to `<ADMIN_URL>` if yours differs.

```powershell
npm --prefix web/admin ci
```

```powershell
npm --prefix web/admin run dev
```

Type check and build:

```powershell
npm --prefix web/admin run build
```

## Makefile

`build`, `vet`, `test`, `web`, `up`, `down`.
