# Deployment

## Who each port is for

| Port setting | For | Expose to |
|---|---|---|
| `PUBLIC_PORT` | Game clients, Facebook | The Internet, through an HTTPS reverse proxy |
| `ADMIN_PORT` | Admins | Local machine, VPN or private network only |
| `INTERNAL_PORT` | Game services | Private network only. Never the Internet |

## HTTPS reverse proxy

The service speaks only HTTP, so put an HTTPS reverse proxy in front of `PUBLIC_PORT`. Example nginx `location` block:

```nginx
location / {
    proxy_pass http://<private-address>:<PUBLIC_PORT>;
    proxy_set_header Host $host;
    proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
    client_max_body_size 2m;
}
```

With this in `.env`, where `<private-address>` is an address only the proxy can reach (the loopback address when both run on the same machine):

```ini
PUBLIC_BIND=<private-address>
TRUST_PROXY_HEADERS=true
PUBLIC_API_URL=https://account.example.com
```

`TRUST_PROXY_HEADERS` takes the last address in `X-Forwarded-For`. If it is on while clients can still reach `PUBLIC_PORT` directly, the per-IP rate limit can be spoofed.

If the Admin site also goes through HTTPS, set `ADMIN_COOKIE_SECURE=true` as well.

## Outbound connections

| To | When |
|---|---|
| `googleapis.com`, `appleid.apple.com`, `facebook.com`, `graph.facebook.com` | Social sign-in is enabled |
| The SMTP server | Email is enabled |

## Secret encryption key

`SECRETS_ENCRYPTION_KEY` encrypts the Facebook App Secret, Apple private key and SMTP password in the database. Keep this key apart from database backups. If it changes or is lost, the secrets must be entered again on the Admin site.

## Backups

All data is in PostgreSQL (volume `postgres_data`). Back up the `.env` file too. Create a dump:

```powershell
docker compose --env-file .env -f deploy/docker-compose.yml exec postgres pg_dump -U account_user -d account -Fc -f /tmp/account.dump
```

```powershell
docker compose --env-file .env -f deploy/docker-compose.yml cp postgres:/tmp/account.dump ./account.dump
```

The dump contains player data: do not commit it. `docker compose down -v` also deletes the database volume.

### Restoring a dump

This replaces everything in the current database. Stop the service, copy the dump in, restore it, then start the service again:

```powershell
docker compose --env-file .env -f deploy/docker-compose.yml stop account
```

```powershell
docker compose --env-file .env -f deploy/docker-compose.yml cp ./account.dump postgres:/tmp/account.dump
```

```powershell
docker compose --env-file .env -f deploy/docker-compose.yml exec postgres pg_restore -U account_user -d account --clean --if-exists --single-transaction /tmp/account.dump
```

```powershell
docker compose --env-file .env -f deploy/docker-compose.yml start account
```

If you changed `POSTGRES_USER` or `POSTGRES_DB`, use your values after `-U` and `-d`. The dump must come from the same version of the service.

## Monitoring

- `GET /healthz` exists on all three ports: 200 when the database is reachable, 503 when not. Compose uses it as the healthcheck (`account -healthcheck`).
- Logs are JSON on stdout:

```powershell
docker compose --env-file .env -f deploy/docker-compose.yml logs -f account
```

- Every response has an `X-Request-Id` header; an `INTERNAL_ERROR` is logged with this `request_id`.
- Admin actions are under **Administration → Audit log**.

## Upgrading

1. Read the [changelog](../../CHANGELOG.md) for the new version.
2. [Back up](#backups).
3. Get the source of the new version:

```powershell
git fetch --tags
```

```powershell
git checkout <version-tag>
```

4. Rebuild and restart with the `up -d --build` command in [Installation](install.md).

**Between beta versions**, a schema change edits the first migration instead of adding one, so an existing database is not updated. When the changelog says the schema changed, recreate the database; its data is lost, and a dump from the older version does not fit the new schema.

There are no down migrations. To go back to an older version, check out its tag and restore the backup made with it.

The service stops gracefully: it waits up to 10 seconds for running requests.
