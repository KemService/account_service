# Delete the account

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`POST /api/v1/me/delete`

Locks the account at once and signs out every device. The data is kept for a while so support can restore it, then an administrator deletes it permanently. Banned players can call it too.

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `current_password` | body | string | account with a password | The current password. |
| `provider` | body | string | account without a password | A linked provider: `google`, `facebook` or `apple`. |
| `token` | body | string | with `provider` | A **fresh** token from that provider's SDK. |
| `guest_token` | body | string | guest account | The stored guest token. |
| `authorization_code` | body | string | no | Fresh Sign in with Apple code, to revoke the app on the Apple ID. Requires `provider` = `apple` and `token`. |

## Request

**Account with a password**

```http
POST /api/v1/me/delete HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
Content-Type: application/json

{"current_password": "correct-horse-battery"}
```

**Social-only account**

```http
POST /api/v1/me/delete HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
Content-Type: application/json

{"provider": "google", "token": "<google_id_token>"}
```

**Guest account**

```http
POST /api/v1/me/delete HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
Content-Type: application/json

{"guest_token": "Zx7cV2bN9mQ4wE6rT1yU8iO3pA5sD0fGhJkL_-aBcDe"}
```

**Apple, revoking the Apple ID authorization**

```http
POST /api/v1/me/delete HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
Content-Type: application/json

{
  "provider": "apple",
  "token": "<apple_identity_token>",
  "authorization_code": "<apple_authorization_code>"
}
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
    "archived_at": "2026-01-20T10:00:00Z",
    "deletable_at": "2026-02-19T10:00:00Z",
    "apple_revoked": false
  }
}
```

### Fields of `data`

| Field | Type | Description |
|---|---|---|
| `archived_at` | string (RFC 3339) | When the account was locked. |
| `deletable_at` | string (RFC 3339) | Earliest permanent deletion. Show it to the player. |
| `apple_revoked` | boolean | The Apple authorization was revoked. When `false` for an Apple user, ask them to remove the app in their Apple ID settings. |

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 400 | `VALIDATION_ERROR` | A required confirmation is missing or wrong. `data.field` = `current_password`, `provider`, `token`, `guest_token` or `authorization_code`. | Ask for that confirmation again. |
| 400 | `INVALID_REQUEST` | The body is not a single JSON object, or a field has the wrong JSON type. | Fix the request. This is a client bug. |
| 401 | `INVALID_TOKEN` | The access token is missing, expired or revoked. | Call [refresh-token](refresh-token.md) once and retry. If it fails again, show the sign-in screen. |
| 401 | `SOCIAL_TOKEN_INVALID` | The token or authorization code is invalid, or belongs to another account. | Sign in again with the SDK. |
| 403 | `PROVIDER_DISABLED` | The provider is not enabled on the server. | Use another confirmation. |
| 404 | `NOT_FOUND` | `provider` is not a known provider. | Fix the request. |
| 429 | `RATE_LIMITED` | Too many wrong passwords, or too many requests from this IP. | Wait and retry. |
| 503 | `SERVICE_UNAVAILABLE` | The provider cannot be reached. The account was **not** locked. | Retry, or repeat without `authorization_code`. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 400 Bad Request
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "VALIDATION_ERROR",
  "error_message": "guest_token is incorrect",
  "data": {"field": "guest_token"}
}
```

## Notes

- The body is required.
- An account with a password confirms with the password, even if a provider is also linked. To revoke Apple it additionally sends `provider`, `token` and `authorization_code`.
- An Apple authorization code is single-use and lives 5 minutes. Only codes from the iOS app are supported, not web codes that use a `redirect_uri`.
- Delete the stored tokens after success. Signing in again returns `ACCOUNT_ARCHIVED`.

## Related

- [List sign-in methods](list-identities.md): `GET /api/v1/auth/identities`
- [Social sign-in](social-login.md): `POST /api/v1/auth/social/{provider}`
