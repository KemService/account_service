# Log in

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`POST /api/v1/auth/login`

Signs in with username and password and opens a new session for this device.

## Authentication

No authentication. Do not send an `Authorization` header.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `username` | body | string | yes | Case-insensitive. |
| `password` | body | string | yes | The account password. |

## Request

```http
POST /api/v1/auth/login HTTP/1.1
Host: <public-host>
Content-Type: application/json

{"username": "alice", "password": "correct-horse-battery"}
```

## Response

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{
  "success": true,
  "error_code": "",
  "error_message": "",
  "data": {
    "player": {
      "id": "0c4f2a9e-7b3d-4e51-9a86-2f1d5c7b8a30",
      "username": "alice",
      "display_name": "Alice",
      "email": "alice@example.com",
      "created_at": "2026-01-15T09:30:00Z",
      "email_verified": false,
      "is_guest": false
    },
    "access_token": "n3Yk1b0Qe2sT8vXcJ4mZpL7rD9aWfGhU6iOqKySxEtA",
    "refresh_token": "Qw8rT2yU5iOpAs1dFgHj3kLzXcVbNm4qWeRtYuIoP0a",
    "expires_in": 3600
  }
}
```

### Fields of `data`

| Field | Type | Description |
|---|---|---|
| `player.id` | string (UUID) | Player ID. It never changes. |
| `player.username` | string | Lowercase login name. |
| `player.display_name` | string | Name to show in the game. May be empty. |
| `player.email` | string | Email address. May be empty. |
| `player.created_at` | string (RFC 3339) | When the account was created. |
| `player.email_verified` | boolean | `true` once the player has proven ownership of the email. |
| `player.is_guest` | boolean | `true` while the account can only sign in with a guest token. |
| `access_token` | string | Send it as `Authorization: Bearer <access_token>`. |
| `refresh_token` | string | Use it once with [refresh-token](refresh-token.md) to get a new pair. |
| `expires_in` | integer | Lifetime of `access_token` in seconds (default 3600). |

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 400 | `INVALID_REQUEST` | The body is not a single JSON object, or a field has the wrong JSON type. | Fix the request. This is a client bug. |
| 401 | `INVALID_CREDENTIALS` | Wrong username or password, or a field is missing. | Let the player try again. |
| 403 | `USER_BANNED` | The account is banned. `data` holds `reason` and `expires_at` (`null` = permanent). | Show `error_message` to the player and stop. |
| 403 | `ACCOUNT_ARCHIVED` | The player asked to delete this account. `data` holds `archived_at` and `deletable_at`. | Tell the player to contact support to restore it. |
| 429 | `RATE_LIMITED` | Too many attempts for this username from this IP (default 5 per 15 minutes), or too many requests from this IP (default 30 per minute). | Stop retrying automatically and ask the player to wait. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 401 Unauthorized
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "INVALID_CREDENTIALS",
  "error_message": "invalid username or password",
  "data": null
}
```

## Notes

- `USER_BANNED` is returned only when the password is correct, so a ban is never revealed to a stranger.
- Email addresses cannot be used to log in.

## Related

- [Register](register.md): `POST /api/v1/auth/register`
- [Request a password reset code](forgot-password.md): `POST /api/v1/auth/password/forgot`
- [Log out](logout.md): `POST /api/v1/auth/logout`
