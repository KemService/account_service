# Game Client API

For developers of a game client. It covers player sign-in, profile, account deletion and per-game player data.

| Read | For |
|---|---|
| This page | Conventions and how to integrate, step by step |
| [Endpoints](endpoints.md) | Every endpoint, one line each, with a link to its page |
| [Error codes](errors.md) | Every `error_code`, what it means and what to do |

Backend services use a different API: see the [Service API](../service/README.md). A game client must never call it or hold a service key.

## Before you start

Ask the operator of the Account Service for:

- **Base URL**, written `<PUBLIC_URL>` in these docs, for example the operator's HTTPS address. `<public-host>` in the request examples is the host (and port) part of it. Operators see the value on the Admin **API URLs** page.
- **Game code** of your game, used to read and write player data. Signed-in players can also [list the games](list-games.md).
- **Enabled sign-in methods** (guest, Google, Facebook, Apple) and the client IDs registered for them.
- For browser games: your origin added to `CORS_ALLOWED_ORIGINS`.

Replace every `<...>` placeholder with your own value. Check the address with [`GET <PUBLIC_URL>/healthz`](health.md).

## Conventions

### Requests

- The body is one JSON object in UTF-8. Send `Content-Type: application/json`.
- Maximum body size is 64 KB, except [saving game data](put-user-data.md): 2 MB.
- Unknown fields are ignored.
- Signed-in endpoints take `Authorization: Bearer <access_token>`.
- Send a descriptive `User-Agent`; players see it in their [device list](list-sessions.md).

### Responses

Every endpoint answers with the same envelope, and all four fields are always present:

```json
{"success": true, "error_code": "", "error_message": "", "data": {}}
```

| Field | Success | Error |
|---|---|---|
| `success` | `true` | `false` |
| `error_code` | `""` | A stable [error code](errors.md). Branch on this. |
| `error_message` | `""` | English sentence that can be shown to the player. It may change. |
| `data` | The result, or `null` | Extra detail for a few codes, otherwise `null` |

Times are RFC 3339 strings. IDs are UUIDs. Each response has an `X-Request-Id` header; log it so the operator can find the request (browser code cannot read it across origins).

## Integration guide

### 1. Sign the player in

```mermaid
flowchart TD
    A[Game starts] --> B{Stored refresh_token?}
    B -- yes --> C[POST /auth/refresh]
    C -- ok --> P[Play]
    C -- INVALID_TOKEN --> D
    B -- no --> D{How does the player sign in?}
    D -- "Create account" --> E[POST /auth/register]
    D -- "Username and password" --> F[POST /auth/login]
    D -- "Google / Facebook / Apple" --> G[POST /auth/social]
    D -- "Play as guest" --> H[POST /auth/guest]
    E --> S[Store tokens]
    F --> S
    G --> S
    H --> S
    S --> P
```

Endpoints: [register](register.md), [login](login.md), [social sign-in](social-login.md), [guest sign-in](guest-login.md). All four return `player`, `access_token`, `refresh_token` and `expires_in`.

A guest who returns on the same device can also sign in with the stored `guest_token` when the refresh token has expired.

### 2. Keep the session alive

`access_token` lives 60 minutes and `refresh_token` 30 days by default. The operator can change both, so read `expires_in` instead of assuming.

```mermaid
sequenceDiagram
    participant G as Game
    participant S as Account Service
    G->>S: Request with access_token
    S-->>G: 401 INVALID_TOKEN
    G->>S: POST /api/v1/auth/refresh
    S-->>G: new access_token and refresh_token
    Note over G: store both before continuing
    G->>S: Repeat the request
```

Rules:

1. A [refresh](refresh-token.md) replaces **both** tokens. The old ones stop working.
2. Run only one refresh at a time. Parallel requests that got `INVALID_TOKEN` wait for it and then use the new token.
3. If the refresh fails with `INVALID_TOKEN`, delete the stored tokens and show the sign-in screen.
4. On a network error during refresh, try once more; if the server already rotated the token you will get `INVALID_TOKEN` and the player signs in again.

### 3. Load and save player data

```mermaid
sequenceDiagram
    participant G as Game
    participant S as Account Service
    G->>S: POST /api/v1/me/data/read
    S-->>G: user_data, version 3
    Note over G: player plays
    G->>S: PUT with user_data and version 3
    alt nothing changed in between
        S-->>G: 200, version 4
    else a service or another device wrote first
        S-->>G: 409 DATA_CONFLICT, current user_data, version 4
        G->>S: PUT merged user_data, version 4
        S-->>G: 200, version 5
    end
```

- [Read](get-user-data.md) after signing in and again after a match, because game services can change the data.
- [Write](put-user-data.md) sends the whole object, not just the changed keys.
- On `DATA_CONFLICT`, merge your change into the returned data. Do not simply resend your old copy.

### 4. Account features

#### Upgrading a guest account

`player.is_guest` is `true`. The player keeps the same ID and data by either:

- [setting a password](change-password.md) (optionally choosing a `username`), or
- [linking a social account](link-identity.md). If it returns `IDENTITY_IN_USE`, that social account already has its own player; the two cannot be merged.

Afterwards the `guest_token` no longer works.

#### Email verification

A player without a verified email cannot recover a lost password, so remind them.

1. [Add the email](update-profile.md), or send it at [registration](register.md).
2. [Request a code](request-email-verification.md).
3. [Submit the code](verify-email.md).

#### Forgotten password

[Request a reset code](forgot-password.md), then [set a new password](reset-password.md), then [log in](login.md).

#### Settings screen

[List sign-in methods](list-identities.md) to know whether to ask for the current password, which providers can be unlinked and whether the account is a guest. Offer [device management](list-sessions.md) and [logout](logout.md).

#### Games and bans

[List the games](list-games.md), show which ones the player [has played](list-played-games.md), and check [bans](list-bans.md) before offering a game.

#### Account deletion

App stores require it. Call [delete account](delete-account.md) with the confirmation that matches the account type, show `deletable_at`, then delete the stored tokens.

## Handling errors

| `error_code` | Handle globally by |
|---|---|
| `INVALID_TOKEN` | Refreshing once, then signing out |
| `USER_BANNED` | Showing `error_message` and leaving the online features. [Ban status](get-ban-status.md) still answers |
| `RATE_LIMITED` | Waiting before the player may retry |
| `INTERNAL_ERROR`, `SERVICE_UNAVAILABLE`, network failure | Offering a retry, with a growing delay |

Everything else belongs to the screen that made the call. The full list is in [error codes](errors.md).

Rate limits count per IP address, per username or per player, so automated tests that sign in repeatedly will hit `RATE_LIMITED`.

## Storing tokens

- Keep `access_token`, `refresh_token` and `guest_token` in the Keychain (iOS), Keystore (Android) or the closest secure storage of your platform.
- Never write tokens or passwords to logs or analytics.
- Treat `guest_token` like a password: whoever holds it owns the account.
