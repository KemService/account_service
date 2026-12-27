# Unlink a social account

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`DELETE /api/v1/auth/identities`

Removes a social sign-in method. The last remaining method cannot be removed.

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `provider` | body | string | yes | `google`, `facebook` or `apple`. |
| `current_password` | body | string | if the account has a password | Leave it out if the account has no password. |

## Request

```http
DELETE /api/v1/auth/identities HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
Content-Type: application/json

{"provider": "google", "current_password": "correct-horse-battery"}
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
| 400 | `VALIDATION_ERROR` | `current_password` is wrong (`data.field` = `current_password`). | Ask the player to type the password again. |
| 400 | `INVALID_REQUEST` | The body is not a single JSON object, a field has the wrong JSON type, or `provider` is missing. | Fix the request. This is a client bug. |
| 401 | `INVALID_TOKEN` | The access token is missing, expired or revoked. | Call [refresh-token](refresh-token.md) once and retry. If it fails again, show the sign-in screen. |
| 403 | `USER_BANNED` | The account is banned. `data` holds `reason` and `expires_at` (`null` = permanent). | Show `error_message` to the player and stop. |
| 404 | `NOT_FOUND` | Unknown provider, or that provider is not linked. | Reload [list-identities](list-identities.md). |
| 409 | `LAST_LOGIN_METHOD` | It is the only way to sign in. | Ask the player to [set a password](change-password.md) first. |
| 429 | `RATE_LIMITED` | Too many wrong `current_password` attempts (default 5 per 15 minutes). | Wait and retry. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 409 Conflict
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "LAST_LOGIN_METHOD",
  "error_message": "you cannot remove your only sign-in method",
  "data": null
}
```

## Related

- [List sign-in methods](list-identities.md): `GET /api/v1/auth/identities`
- [Link a social account](link-identity.md): `PUT /api/v1/auth/identities`
- [Change or set the password](change-password.md): `POST /api/v1/auth/password`
