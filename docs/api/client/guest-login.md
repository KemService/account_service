# Guest sign-in

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`POST /api/v1/auth/guest`

Lets a player start without creating an account. The first call creates a guest account and returns a secret `guest_token`; later calls send that token to sign back in.

## Authentication

No authentication. Do not send an `Authorization` header.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `guest_token` | body | string | no | Omit it to create a new guest. Send the stored token to sign in again. |
| `display_name` | body | string | no | Up to 64 characters. Used only when a new account is created. |

## Request

**First launch: create a guest (the body is optional)**

```http
POST /api/v1/auth/guest HTTP/1.1
Host: <public-host>
Content-Type: application/json

{"display_name": "Player One"}
```

**Later launches: sign in again**

```http
POST /api/v1/auth/guest HTTP/1.1
Host: <public-host>
Content-Type: application/json

{"guest_token": "Zx7cV2bN9mQ4wE6rT1yU8iO3pA5sD0fGhJkL_-aBcDe"}
```

## Response

**New account**

```http
HTTP/1.1 201 Created
Content-Type: application/json; charset=utf-8

{
  "success": true,
  "error_code": "",
  "error_message": "",
  "data": {
    "player": {
      "id": "0c4f2a9e-7b3d-4e51-9a86-2f1d5c7b8a30",
      "username": "user_9f2c4a1b7e8d3f60",
      "display_name": "Player One",
      "email": "",
      "created_at": "2026-01-15T09:30:00Z",
      "email_verified": false,
      "is_guest": true
    },
    "access_token": "n3Yk1b0Qe2sT8vXcJ4mZpL7rD9aWfGhU6iOqKySxEtA",
    "refresh_token": "Qw8rT2yU5iOpAs1dFgHj3kLzXcVbNm4qWeRtYuIoP0a",
    "expires_in": 3600,
    "guest_token": "Zx7cV2bN9mQ4wE6rT1yU8iO3pA5sD0fGhJkL_-aBcDe",
    "created": true
  }
}
```

**Existing account**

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
      "username": "user_9f2c4a1b7e8d3f60",
      "display_name": "Player One",
      "email": "",
      "created_at": "2026-01-15T09:30:00Z",
      "email_verified": false,
      "is_guest": true
    },
    "access_token": "n3Yk1b0Qe2sT8vXcJ4mZpL7rD9aWfGhU6iOqKySxEtA",
    "refresh_token": "Qw8rT2yU5iOpAs1dFgHj3kLzXcVbNm4qWeRtYuIoP0a",
    "expires_in": 3600,
    "created": false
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
| `guest_token` | string | Only present when `created` is `true`. **Returned once; it cannot be retrieved again.** |
| `created` | boolean | `true` if this call created the account. |

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 400 | `VALIDATION_ERROR` | `display_name` is invalid. | Fix the name. |
| 400 | `INVALID_REQUEST` | The body is not a single JSON object, or a field has the wrong JSON type. | Fix the request. This is a client bug. |
| 401 | `INVALID_CREDENTIALS` | The `guest_token` is wrong, or the account is no longer a guest. | If the player upgraded the account, sign in with the new method. Otherwise discard the token. |
| 403 | `PROVIDER_DISABLED` | Guest sign-in is switched off, so no new guest can be created. Existing guests can still sign in. | Offer another sign-in method. |
| 403 | `USER_BANNED` | The account is banned. `data` holds `reason` and `expires_at` (`null` = permanent). | Show `error_message` to the player and stop. |
| 403 | `ACCOUNT_ARCHIVED` | The player asked to delete this account. `data` holds `archived_at` and `deletable_at`. | Tell the player to contact support to restore it. |
| 429 | `RATE_LIMITED` | Too many requests from this IP address (default 30 per minute, shared by the sign-in, email and deletion endpoints). | Wait one minute and retry. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 403 Forbidden
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "PROVIDER_DISABLED",
  "error_message": "guest sign-in is not enabled",
  "data": null
}
```

## Notes

- Save `guest_token` in secure storage immediately. It never expires, and signing out does not revoke it.
- Losing the token (for example by uninstalling the game) loses the account. Encourage players to [upgrade](README.md#upgrading-a-guest-account).
- Do not call this without `guest_token` when you already have one: that creates a second account.

## Related

- [Change or set the password](change-password.md): `POST /api/v1/auth/password`
- [Link a social account](link-identity.md): `PUT /api/v1/auth/identities/{provider}`
