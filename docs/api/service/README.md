# Service API

For developers of backend services (game servers, lobbies, leaderboards and the like) that need to know who a player is and to read or write the player's data.

| Read | For |
|---|---|
| This page | Conventions and how to integrate, step by step |
| [Endpoints](endpoints.md) | Every endpoint, one line each, with a link to its page |
| [Error codes](errors.md) | Every `error_code`, what it means and what to do |

Game clients use a different API: see the [Game Client API](../client/README.md).

## Before you start

1. **Base URL**, written `<SERVICE_URL>` in these docs; `<service-host>` in the request examples is the host (and port) part of it. Operators see the value on the Admin **API URLs** page. It uses its own port, separate from the players' port, and `/internal` routes do not exist on the public one. By default only the machine running the Account Service can reach it. If your service runs elsewhere, ask the operator to bind the port to a private network address; never expose it to the Internet.
2. **SECRET_KEY.** An administrator creates it under **Management → Service keys → Create key** on the Admin site. It needs the permission **Can manage service keys and social login**.
3. **Game code**, as declared on the Admin **Games** page.

Replace every `<...>` placeholder with your own value. If your service runs in a container on the same machine, `<SERVICE_URL>` must use a name or address that reaches the host from inside the container; on Linux, set `INTERNAL_BIND` to a private or Docker bridge address.

## SECRET_KEY

Send it on every `/internal` request:

```http
Authorization: Bearer <SECRET_KEY>
```

- The value is shown **once**, when the key is created. The Account Service stores only a hash.
- Keep it in server configuration or a secret store. Never put it in a game client, a repository or a log.
- Every active key may read and write every game, so use one key per service and revoke them separately.
- Disabling or deleting a key takes effect on the next request. To rotate without downtime: create a new key, switch the service, then disable the old one.

## Conventions

- The body is one JSON object in UTF-8. Unknown fields are ignored.
- Maximum body size is 64 KB; [saving one player's data](put-user-data.md) allows 2 MB and [saving several](put-user-data-batch.md) 40 MB.
- Every response uses the same envelope with four fields that are always present:

```json
{"success": true, "error_code": "", "error_message": "", "data": {}}
```

- Each response has an `X-Request-Id` header. Log it; the operator can find the request with it.
- The server closes a request that takes more than 15 seconds to send or 30 seconds to answer.

## Integration guide

### 1. Authenticate the player

The game client signs in with the Game Client API and hands its `access_token` to your service when it connects. Your service never sees a password.

```mermaid
sequenceDiagram
    participant C as Game client
    participant S as Your service
    participant A as Account Service
    C->>S: connect with access_token
    S->>A: POST /internal/users/authenticate
    alt valid
        A-->>S: user_id, session_id
        S-->>C: connected
    else INVALID_TOKEN, USER_BANNED, GAME_DISABLED
        A-->>S: 403
        S-->>C: rejected
    end
```

- [One player](authenticate-user.md) or [up to 20 at once](authenticate-users-batch.md).
- `game_code` is optional. Without it only the token and global bans are checked.
- Send `"read_user_data": true` with a `game_code` to get the player's data in the same call.
- Use `user_id` as the player key in your own storage.
- Do not log the player's token.
- On long connections, keep `user_id` and `session_id` and check them from time to time, so that a new ban or logout takes effect: [one player](check-player-status.md) or [up to 20 at once](check-players-status-batch.md).

### 2. Read and write player data

Each player has one JSON object per game, shared with that player's game client.

```mermaid
sequenceDiagram
    participant S as Your service
    participant A as Account Service
    S->>A: GET /internal/users/{user_id}/data/{game_code}
    A-->>S: user_data, version 3
    S->>A: PUT with new user_data and version 3
    alt nothing changed in between
        A-->>S: 200, version 4
    else the client or another service wrote first
        A-->>S: 409 DATA_CONFLICT, current user_data, version 4
        S->>A: PUT merged user_data, version 4
        A-->>S: 200, version 5
    end
```

- A write replaces the **whole** object. Start from what you read and keep the keys you do not own.
- `version` is required. On `DATA_CONFLICT`, apply your change to the returned data and retry; limit the number of retries.
- Banned players can still be read and written. Accounts waiting for deletion return `ACCOUNT_ARCHIVED`.
- Single: [read](get-user-data.md), [write](put-user-data.md). Several: [read](get-user-data-batch.md), [write](put-user-data-batch.md).

**Do not trust `user_data`.** The player's client can write any value into it, and `version` only prevents overwriting newer data. Never make it the sole source for skill ratings, rewards or in-game currency.

## Batch endpoints

The four batch operations (authenticate, check status, read data, write data) share these rules:

1. The request returns HTTP 200 with `data` as an array: one result per element sent, in the same order.
2. Each result has `success`, `error_code`, `error_message` and `data`. **Check `success` on every element**; a failed element does not stop the others.
3. At most **20** elements are processed. Element 21 and later get `BATCH_LIMIT_EXCEEDED` and must be sent again in a later request.
4. A request that is refused as a whole (bad key, unknown game, malformed body) returns a non-2xx status and does nothing.

## Handling errors

| Situation | Reaction |
|---|---|
| 401 `UNAUTHORIZED` | Your key is wrong. Alert the operator; do not retry. |
| 403 for a player (`INVALID_TOKEN`, `USER_BANNED`, `ACCOUNT_ARCHIVED`) | Reject that player only. |
| 409 `DATA_CONFLICT` | Merge and retry. |
| 500, 503, timeout or network failure | Retry with a growing delay. After a timed-out write, read first: it may have succeeded. |

The full list is in [error codes](errors.md).

## Account deletion

When a player is permanently deleted, the Account Service does not notify other services. If you store data by `user_id`, clean it up on your side, for example when a player returns `NOT_FOUND`.
