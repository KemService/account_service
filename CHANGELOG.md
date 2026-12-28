# Changelog

Versions: `1.0.0-beta`, then `1.0.1-beta`, `1.0.2-beta` and so on. The first stable version is `1.1.0`; there is no stable `1.0.x`. Git tags add a `v` in front.

During the beta, the API and the database schema may change in any version. Each entry says whether the database must be recreated.

## 1.0.0-beta (2026-12-29)

First public version, released as source code only. Not for production use.

### Features

- **Sign-in:** username and password, Google, Facebook, Apple and guest accounts; linking several sign-in methods to one account; session list and sign-out of other devices.
- **Email:** address verification and password reset with a code sent over SMTP.
- **Players:** profile, avatar, account deletion with a restore period, and versioned per-game data.
- **Bans:** global or per game, temporary or permanent.
- **Service API** (`/internal`): verify player tokens, check player status, and read and write player data, one player or up to 20 at a time, with a `SECRET_KEY` per service.
- **Admin site:** players, bans, games, service keys, sign-in and email settings, admin permissions and an audit log.

### Known limits

- Runs as a single instance: rate limit counters are kept in memory. See [Scaling](docs/operations/scaling.md).
- Deleted accounts are archived, and an admin must remove them permanently; there is no automatic job. See [Players](docs/admin/players.md).

### Database

A database created from the source before this version must be recreated.
