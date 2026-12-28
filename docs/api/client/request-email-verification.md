# Request an email verification code

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`POST /api/v1/me/email/verification`

Emails a 6-digit code to the address in the profile.

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `current_password` | body | string | if the account has a password | Accounts without a password send `{}`. |

## Request

**Account with a password**

```http
POST /api/v1/me/email/verification HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
Content-Type: application/json

{"current_password": "correct-horse-battery"}
```

**Account without a password**

```http
POST /api/v1/me/email/verification HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
Content-Type: application/json

{}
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
| 400 | `VALIDATION_ERROR` | The profile has no email (`data.field` = `email`), or the password is wrong (`current_password`). | [Add an email](update-profile.md) first, or ask for the password again. |
| 400 | `INVALID_REQUEST` | The body is not a single JSON object, or a field has the wrong JSON type. | Fix the request. This is a client bug. |
| 401 | `INVALID_TOKEN` | The access token is missing, expired or revoked. | Call [refresh-token](refresh-token.md) once and retry. If it fails again, show the sign-in screen. |
| 403 | `USER_BANNED` | The account is banned. `data` holds `reason` and `expires_at` (`null` = permanent). | Show `error_message` to the player and stop. |
| 429 | `RATE_LIMITED` | Less than 60 seconds since the last code, more than 5 codes per hour, too many wrong passwords, or too many requests from this IP. | Disable the "Resend" button for 60 seconds. |
| 503 | `SERVICE_UNAVAILABLE` | Email is not configured, or sending failed. | Retry later. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 429 Too Many Requests
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "RATE_LIMITED",
  "error_message": "too many attempts, try again later",
  "data": null
}
```

## Notes

- The body is required even when empty.
- If the email is already verified the call succeeds and sends nothing.

## Related

- [Verify the email](verify-email.md): `POST /api/v1/me/email/verify`
- [Update the profile](update-profile.md): `PATCH /api/v1/me`
