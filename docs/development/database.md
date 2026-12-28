# Database

PostgreSQL. The schema is in `migrations/001_init.sql`, embedded in the binary.

## Tables by module

| Module | Tables |
|---|---|
| `player` | `players`, `player_avatars`, `player_game_data` |
| `auth` | `player_credentials`, `player_sessions`, `email_codes`, `data_deletions` |
| `social` | `social_providers` |
| `mailer` | `smtp_settings` |
| `game` | `games` |
| `ban` | `bans` |
| `admin` | `admin_users`, `admin_sessions` |
| `servicekey` | `service_keys` |
| `settings` | `app_settings` |
| `audit` | `audit_logs` |

Deleting a `players` row cascades to that player's avatar, sign-in methods, sessions, email codes, `user_data` and bans.

## Migrations

At startup (when `DB_MIGRATE_ON_START=true`), unapplied `.sql` files run in name order inside one transaction holding an advisory lock, and are recorded in `schema_migrations`.

- **Before the first stable release (`1.1.0`), including every beta:** change the schema by editing `001_init.sql` directly, without adding files. A file recorded as applied does not run again, so the database must be recreated. Say so in `CHANGELOG.md`.
- **From `1.1.0` on:** do not edit old migrations; add the next numbered file.
