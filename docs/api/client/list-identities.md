# List sign-in methods

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`GET /api/v1/auth/identities`

Tells how this account can sign in. Use it to draw the account settings screen and to decide which confirmation to ask before sensitive actions.

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

This endpoint takes no parameters and no request body.

## Request

```http
GET /api/v1/auth/identities HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
```

## Response

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{
  "success": true,
  "error_code": "",
  "error_message": "",
  "data": {"has_password": true, "providers": ["google"], "is_guest": false}
}
```

### Fields of `data`

| Field | Type | Description |
|---|---|---|
| `has_password` | boolean | The account has a password, so sensitive actions need `current_password`. |
| `providers` | string array | Linked providers: `apple`, `facebook`, `google`. Empty if none. |
| `is_guest` | boolean | The account is still a guest. |

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 401 | `INVALID_TOKEN` | The access token is missing, expired or revoked. | Call [refresh-token](refresh-token.md) once and retry. If it fails again, show the sign-in screen. |
| 403 | `USER_BANNED` | The account is banned. `data` holds `reason` and `expires_at` (`null` = permanent). | Show `error_message` to the player and stop. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 401 Unauthorized
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "INVALID_TOKEN",
  "error_message": "session is invalid or expired",
  "data": null
}
```

## Related

- [Link a social account](link-identity.md): `PUT /api/v1/auth/identities/{provider}`
- [Unlink a social account](unlink-identity.md): `DELETE /api/v1/auth/identities/{provider}`
- [Change or set the password](change-password.md): `POST /api/v1/auth/password`
