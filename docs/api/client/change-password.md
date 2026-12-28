# Change or set the password

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`POST /api/v1/auth/password`

Changes the password, or sets the first one for a guest or social-only account. All other devices are signed out.

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `new_password` | body | string | yes | 8-128 characters. |
| `current_password` | body | string | if the account has a password | Leave it out for guest and social-only accounts. |
| `username` | body | string | no | **Guests only**, on this call: the login name to use from now on. 3-32 characters of `a-z 0-9 _ .`. |

## Request

**Change the password**

```http
POST /api/v1/auth/password HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
Content-Type: application/json

{"current_password": "correct-horse-battery", "new_password": "new-and-longer-password"}
```

**Guest sets a first password and picks a username**

```http
POST /api/v1/auth/password HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
Content-Type: application/json

{"new_password": "new-and-longer-password", "username": "alice"}
```

## Response

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{"success": true, "error_code": "", "error_message": "", "data": null}
```

`data` is `null`.

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 400 | `VALIDATION_ERROR` | `data.field` = `new_password` (bad length), `current_password` (wrong) or `username` (bad format, or sent by a non-guest). | Highlight that field. |
| 400 | `INVALID_REQUEST` | The body is not a single JSON object, or a field has the wrong JSON type. | Fix the request. This is a client bug. |
| 401 | `INVALID_TOKEN` | The access token is missing, expired or revoked. | Call [refresh-token](refresh-token.md) once and retry. If it fails again, show the sign-in screen. |
| 403 | `USER_BANNED` | The account is banned. `data` holds `reason` and `expires_at` (`null` = permanent). | Show `error_message` to the player and stop. |
| 409 | `USERNAME_TAKEN` | The requested username is taken. Nothing was changed. | Ask for another one. |
| 429 | `RATE_LIMITED` | Too many wrong `current_password` attempts (default 5 per 15 minutes). | Wait and retry. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 400 Bad Request
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "VALIDATION_ERROR",
  "error_message": "current password is incorrect",
  "data": {"field": "current_password"}
}
```

## Notes

- The current session stays valid.
- After this call a guest signs in with [login](login.md) and the `guest_token` stops working.

## Related

- [Log in](login.md): `POST /api/v1/auth/login`
- [Request a password reset code](forgot-password.md): `POST /api/v1/auth/password/forgot`
- [List sign-in methods](list-identities.md): `GET /api/v1/auth/identities`
