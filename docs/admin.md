# Admin site

For administrators. Open it at `<ADMIN_URL>`, the address of the Admin port ([Configuration](operations/configuration.md)).

| Task | Read |
|---|---|
| Admin accounts, permissions, audit log | [Accounts and permissions](admin/accounts.md) |
| Find players, ban, sign out, deleted accounts | [Players](admin/players.md) |
| Add games, issue keys to services | [Games and Service keys](admin/games-and-keys.md) |
| Guest and social sign-in, email | [Sign-in and email](admin/login-and-email.md) |

## Menu map

| Page | Visible to |
|---|---|
| **Management:** Players, Archived accounts, Bans, Game data, Games | Approved admins |
| **Management:** Service keys | Permission **Can manage service keys and social login** |
| **Administration:** API URLs, Audit log | Approved admins |
| **Administration:** Social login, Email, Config | Permission **Can manage service keys and social login** |
| **Administration:** Admins | Root only |
| **My account:** Profile, Change password, Sessions | Every admin |

On the Admin site, player profiles and game data are **view only**: no editing and no password reset.

## Admin API error codes

The Admin API uses the same response envelope as the player API. Besides the common codes, only the Admin site receives these:

| HTTP | `error_code` | Meaning |
|---|---|---|
| 401 | `UNAUTHENTICATED` | Not signed in, or the session expired |
| 403 | `FORBIDDEN` | Missing permission |
| 403 | `PENDING_APPROVAL` | The account is waiting for approval |
| 403 | `ACCOUNT_DISABLED` | The account is disabled |
| 403 | `CSRF_HEADER_MISSING` | A data-changing request lacks `X-Requested-With: XMLHttpRequest` |
| 409 | `INVALID_STATUS_TRANSITION` | The action does not fit the current state |
| 409 | `GAME_CODE_TAKEN` | The game code already exists |
