# Link a social account

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`PUT /api/v1/auth/identities`

Adds Google, Facebook or Apple sign-in to the signed-in account. A guest who links becomes a normal account.

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `provider` | body | string | yes | `google`, `facebook` or `apple`. |
| `token` | body | string | yes | Provider token, same kind as in [social sign-in](social-login.md). |
| `current_password` | body | string | if the account has a password | Leave it out otherwise. |

## Request

```http
PUT /api/v1/auth/identities HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
Content-Type: application/json

{"provider": "google", "token": "<google_id_token>", "current_password": "correct-horse-battery"}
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
| 400 | `VALIDATION_ERROR` | `current_password` is wrong, or `token` is empty (`data.field` tells which). | Ask again. |
| 400 | `INVALID_REQUEST` | The body is not a single JSON object, a field has the wrong JSON type, or `provider` is missing. | Fix the request. This is a client bug. |
| 401 | `INVALID_TOKEN` | The access token is missing, expired or revoked. | Call [refresh-token](refresh-token.md) once and retry. If it fails again, show the sign-in screen. |
| 403 | `USER_BANNED` | The account is banned. `data` holds `reason` and `expires_at` (`null` = permanent). | Show `error_message` to the player and stop. |
| 404 | `NOT_FOUND` | `provider` is not `google`, `facebook` or `apple`. | Fix the request. |
| 403 | `PROVIDER_DISABLED` | The provider is not enabled on the server. | Hide this sign-in button. |
| 401 | `SOCIAL_TOKEN_INVALID` | The provider token is wrong, expired or issued for another app. | Sign in again with the provider SDK and send the new token. |
| 503 | `SERVICE_UNAVAILABLE` | The provider cannot be reached or is misconfigured on the server. | Retry later. |
| 409 | `IDENTITY_IN_USE` | This social account belongs to another player. The two accounts cannot be merged. | Tell the player to use another social account, or to sign in to the other player account. |
| 409 | `PROVIDER_ALREADY_LINKED` | This player already linked a different account of this provider. | [Unlink](unlink-identity.md) it first. |
| 429 | `RATE_LIMITED` | Too many wrong passwords, or too many requests from this IP. | Wait and retry. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 409 Conflict
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "IDENTITY_IN_USE",
  "error_message": "this account is already linked to another player",
  "data": null
}
```

## Notes

- Linking the social account that is already linked to this player succeeds and changes nothing.
- After a guest links, its `guest_token` stops working.

## Related

- [List sign-in methods](list-identities.md): `GET /api/v1/auth/identities`
- [Unlink a social account](unlink-identity.md): `DELETE /api/v1/auth/identities`
- [Social sign-in](social-login.md): `POST /api/v1/auth/social`
