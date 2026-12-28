# Register

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`POST /api/v1/auth/register`

Creates a password account and signs it in. Use it on your "Create account" screen.

## Authentication

No authentication. Do not send an `Authorization` header.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `username` | body | string | yes | 3-32 characters of `a-z 0-9 _ .`. Case-insensitive: it is stored lowercase. Surrounding spaces are removed. |
| `password` | body | string | yes | 8-128 characters. |
| `display_name` | body | string | no | Up to 64 characters, no control characters. |
| `email` | body | string | no | Valid address, up to 254 characters. Needed later for password recovery. |

## Request

```http
POST /api/v1/auth/register HTTP/1.1
Host: <public-host>
Content-Type: application/json

{
  "username": "alice",
  "password": "correct-horse-battery",
  "display_name": "Alice",
  "email": "alice@example.com"
}
```

## Response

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
| 400 | `VALIDATION_ERROR` | A value breaks the rules above. `data.field` is `username`, `password`, `display_name` or `email`. | Highlight that field and show `error_message`. |
| 400 | `INVALID_REQUEST` | The body is not a single JSON object, or a field has the wrong JSON type. | Fix the request. This is a client bug. |
| 409 | `USERNAME_TAKEN` | Another account uses this username. | Ask for a different username. |
| 429 | `RATE_LIMITED` | Too many requests from this IP address (default 30 per minute, shared by the sign-in, email and deletion endpoints). | Wait one minute and retry. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 409 Conflict
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "USERNAME_TAKEN",
  "error_message": "username is already taken",
  "data": null
}
```

## Notes

- Store both tokens securely right away (see [Storing tokens](README.md#storing-tokens)).
- Several accounts may register the same email. Only one of them can [verify](verify-email.md) it.

## Related

- [Log in](login.md): `POST /api/v1/auth/login`
- [Request an email verification code](request-email-verification.md): `POST /api/v1/me/email/verification`
- [Refresh tokens](refresh-token.md): `POST /api/v1/auth/refresh`
