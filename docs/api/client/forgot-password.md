# Request a password reset code

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`POST /api/v1/auth/password/forgot`

Emails a 6-digit reset code, together with the username, to a **verified** email of an account that has a password.

## Authentication

No authentication. Do not send an `Authorization` header.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `email` | body | string | yes | The account email. |

## Request

```http
POST /api/v1/auth/password/forgot HTTP/1.1
Host: <public-host>
Content-Type: application/json

{"email": "alice@example.com"}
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
| 400 | `VALIDATION_ERROR` | `email` is not a valid address. | Ask the player to correct it. |
| 400 | `INVALID_REQUEST` | The body is not a single JSON object, or a field has the wrong JSON type. | Fix the request. This is a client bug. |
| 429 | `RATE_LIMITED` | More than 5 requests per hour for this email, or too many requests from this IP. | Wait and retry. |
| 503 | `SERVICE_UNAVAILABLE` | Email is not configured on the server. | Tell the player password recovery is unavailable. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 503 Service Unavailable
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "SERVICE_UNAVAILABLE",
  "error_message": "email is not available right now, try again later",
  "data": null
}
```

## Notes

- **Success does not mean an email was sent.** The answer is the same whether the address exists or not. Show: "If this email is verified, we have sent a code."
- A code lives 10 minutes. A new code replaces the old one, at most once per 60 seconds and 5 per hour.

## Related

- [Reset the password](reset-password.md): `POST /api/v1/auth/password/reset`
- [Verify the email](verify-email.md): `POST /api/v1/me/email/verify`
