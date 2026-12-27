# Verify the email

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`POST /api/v1/me/email/verify`

Confirms the code from [request-email-verification](request-email-verification.md). A verified email can be used to recover the password.

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `code` | body | string | yes | 6 digits. |

## Request

```http
POST /api/v1/me/email/verify HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
Content-Type: application/json

{"code": "482913"}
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
| 400 | `INVALID_CODE` | The code is wrong, expired, already used, tried more than 5 times, or the email changed after it was sent. | Let the player retype it, or request a new code. |
| 400 | `INVALID_REQUEST` | The body is not a single JSON object, or a field has the wrong JSON type. | Fix the request. This is a client bug. |
| 401 | `INVALID_TOKEN` | The access token is missing, expired or revoked. | Call [refresh-token](refresh-token.md) once and retry. If it fails again, show the sign-in screen. |
| 403 | `USER_BANNED` | The account is banned. `data` holds `reason` and `expires_at` (`null` = permanent). | Show `error_message` to the player and stop. |
| 409 | `EMAIL_TAKEN` | Another account already verified this email. | Ask the player to use a different email. |
| 429 | `RATE_LIMITED` | Too many requests from this IP address (default 30 per minute, shared by the sign-in, email and deletion endpoints). | Wait one minute and retry. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 409 Conflict
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "EMAIL_TAKEN",
  "error_message": "email is already in use",
  "data": null
}
```

## Related

- [Request an email verification code](request-email-verification.md): `POST /api/v1/me/email/verification`
- [Get the profile](get-profile.md): `GET /api/v1/me`
- [Request a password reset code](forgot-password.md): `POST /api/v1/auth/password/forgot`
