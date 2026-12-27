# Reset the password

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`POST /api/v1/auth/password/reset`

Sets a new password using the emailed code. Every device is signed out.

## Authentication

No authentication. Do not send an `Authorization` header.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `email` | body | string | yes | The address used in [forgot-password](forgot-password.md). |
| `code` | body | string | yes | 6 digits. |
| `new_password` | body | string | yes | 8-128 characters. |

## Request

```http
POST /api/v1/auth/password/reset HTTP/1.1
Host: <public-host>
Content-Type: application/json

{
  "email": "alice@example.com",
  "code": "482913",
  "new_password": "new-and-longer-password"
}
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
| 400 | `VALIDATION_ERROR` | `new_password` has a bad length. | Ask for a longer or shorter password. |
| 400 | `INVALID_CODE` | The code is wrong, expired, already used, or was tried more than 5 times. Also returned for an unknown email. | Let the player retype it, or request a new code. |
| 400 | `INVALID_REQUEST` | The body is not a single JSON object, or a field has the wrong JSON type. | Fix the request. This is a client bug. |
| 403 | `ACCOUNT_ARCHIVED` | The player asked to delete this account. `data` holds `archived_at` and `deletable_at`. | Tell the player to contact support to restore it. |
| 429 | `RATE_LIMITED` | Too many requests from this IP address (default 30 per minute, shared by the sign-in, email and deletion endpoints). | Wait one minute and retry. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 400 Bad Request
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "INVALID_CODE",
  "error_message": "the code is incorrect or has expired",
  "data": null
}
```

## Notes

- The call does not sign in. Follow it with [login](login.md), using the username shown in the email.

## Related

- [Request a password reset code](forgot-password.md): `POST /api/v1/auth/password/forgot`
- [Log in](login.md): `POST /api/v1/auth/login`
