# Update the profile

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`PATCH /api/v1/me`

Changes `display_name` and/or `email`. A field you leave out keeps its value; an empty string clears it. The username cannot be changed.

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `display_name` | body | string | no | Up to 64 characters, no control characters. |
| `email` | body | string | no | Valid address up to 254 characters, or `""`. |
| `current_password` | body | string | conditional | Required to change or clear a **verified** email when the account has a password. |

## Request

**Change the display name**

```http
PATCH /api/v1/me HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
Content-Type: application/json

{"display_name": "Alice the Great"}
```

**Change a verified email**

```http
PATCH /api/v1/me HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
Content-Type: application/json

{"email": "alice@new.example.com", "current_password": "correct-horse-battery"}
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
    "id": "0c4f2a9e-7b3d-4e51-9a86-2f1d5c7b8a30",
    "username": "alice",
    "display_name": "Alice the Great",
    "email": "alice@example.com",
    "created_at": "2026-01-15T09:30:00Z",
    "email_verified": false,
    "is_guest": false
  }
}
```

### Fields of `data`

| Field | Type | Description |
|---|---|---|
| `id` | string (UUID) | Player ID. It never changes. |
| `username` | string | Lowercase login name. |
| `display_name` | string | Name to show in the game. May be empty. |
| `email` | string | Email address. May be empty. |
| `created_at` | string (RFC 3339) | When the account was created. |
| `email_verified` | boolean | `true` once the player has proven ownership of the email. |
| `is_guest` | boolean | `true` while the account can only sign in with a guest token. |

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 400 | `VALIDATION_ERROR` | `data.field` = `display_name`, `email` or `current_password`. | Highlight that field. |
| 400 | `INVALID_REQUEST` | The body is not a single JSON object, or a field has the wrong JSON type. | Fix the request. This is a client bug. |
| 401 | `INVALID_TOKEN` | The access token is missing, expired or revoked. | Call [refresh-token](refresh-token.md) once and retry. If it fails again, show the sign-in screen. |
| 403 | `USER_BANNED` | The account is banned. `data` holds `reason` and `expires_at` (`null` = permanent). | Show `error_message` to the player and stop. |
| 429 | `RATE_LIMITED` | Too many wrong `current_password` attempts (default 5 per 15 minutes). | Wait and retry. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 400 Bad Request
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "VALIDATION_ERROR",
  "error_message": "email must be a valid email address",
  "data": {"field": "email"}
}
```

## Notes

- A new email starts unverified. Changing only letter case keeps the verification.

## Related

- [Get the profile](get-profile.md): `GET /api/v1/me`
- [Request an email verification code](request-email-verification.md): `POST /api/v1/me/email/verification`
