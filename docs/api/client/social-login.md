# Social sign-in

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`POST /api/v1/auth/social`

Signs in with a Google, Facebook or Apple token obtained by the provider's SDK. The first time, an account is created.

## Authentication

No authentication. Do not send an `Authorization` header.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `provider` | body | string | yes | `google`, `facebook` or `apple`. |
| `token` | body | string | yes | Google: **ID token**. Apple: **identity token**. Facebook: **access token**, or the **authentication token** (JWT) of iOS Limited Login. |
| `display_name` | body | string | no | Up to 64 characters. Used only for a new account; falls back to the name in the token. Apple tokens carry no name, so send it. |

## Request

**Google**

```http
POST /api/v1/auth/social HTTP/1.1
Host: <public-host>
Content-Type: application/json

{"provider": "google", "token": "<google_id_token>"}
```

**Apple**

```http
POST /api/v1/auth/social HTTP/1.1
Host: <public-host>
Content-Type: application/json

{"provider": "apple", "token": "<apple_identity_token>", "display_name": "Alice"}
```

**Facebook**

```http
POST /api/v1/auth/social HTTP/1.1
Host: <public-host>
Content-Type: application/json

{"provider": "facebook", "token": "<facebook_access_or_authentication_token>"}
```

## Response

**New account**

```http
HTTP/1.1 201 Created
Content-Type: application/json; charset=utf-8

{
  "success": true,
  "error_code": "",
  "error_message": "",
  "data": {
    "player": {
      "id": "0c4f2a9e-7b3d-4e51-9a86-2f1d5c7b8a30",
      "username": "user_4b8e1d0c9a2f7e35",
      "display_name": "Alice",
      "email": "alice@example.com",
      "created_at": "2026-01-15T09:30:00Z",
      "email_verified": true,
      "is_guest": false
    },
    "access_token": "n3Yk1b0Qe2sT8vXcJ4mZpL7rD9aWfGhU6iOqKySxEtA",
    "refresh_token": "Qw8rT2yU5iOpAs1dFgHj3kLzXcVbNm4qWeRtYuIoP0a",
    "expires_in": 3600,
    "created": true
  }
}
```

**Existing account**

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{
  "success": true,
  "error_code": "",
  "error_message": "",
  "data": {
    "player": {
      "id": "0c4f2a9e-7b3d-4e51-9a86-2f1d5c7b8a30",
      "username": "user_4b8e1d0c9a2f7e35",
      "display_name": "Alice",
      "email": "alice@example.com",
      "created_at": "2026-01-15T09:30:00Z",
      "email_verified": true,
      "is_guest": false
    },
    "access_token": "n3Yk1b0Qe2sT8vXcJ4mZpL7rD9aWfGhU6iOqKySxEtA",
    "refresh_token": "Qw8rT2yU5iOpAs1dFgHj3kLzXcVbNm4qWeRtYuIoP0a",
    "expires_in": 3600,
    "created": false
  }
}
```

### Fields of `data`

| Field | Type | Description |
|---|---|---|
| `player.id` | string (UUID) | Player ID. It never changes. |
| `player.username` | string | Lowercase login name. |
| `player.display_name` | string | Name to show in the game. May be empty. |
| `player.email` | string | Email address. May be empty. |
| `player.created_at` | string (RFC 3339) | When the account was created. |
| `player.email_verified` | boolean | `true` once the player has proven ownership of the email. |
| `player.is_guest` | boolean | `true` while the account can only sign in with a guest token. |
| `access_token` | string | Send it as `Authorization: Bearer <access_token>`. |
| `refresh_token` | string | Use it once with [refresh-token](refresh-token.md) to get a new pair. |
| `expires_in` | integer | Lifetime of `access_token` in seconds (default 3600). |
| `created` | boolean | `true` if this call created the account. |

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 400 | `VALIDATION_ERROR` | `token` is empty or `display_name` is invalid. | Fix the request. |
| 400 | `INVALID_REQUEST` | The body is not a single JSON object, a field has the wrong JSON type, or `provider` is missing. | Fix the request. This is a client bug. |
| 404 | `NOT_FOUND` | `provider` is not `google`, `facebook` or `apple`. | Fix the request. |
| 403 | `PROVIDER_DISABLED` | The provider is not enabled on the server. | Hide this sign-in button. |
| 401 | `SOCIAL_TOKEN_INVALID` | The provider token is wrong, expired or issued for another app. | Sign in again with the provider SDK and send the new token. |
| 503 | `SERVICE_UNAVAILABLE` | The provider cannot be reached or is misconfigured on the server. | Retry later. |
| 403 | `USER_BANNED` | The account is banned. `data` holds `reason` and `expires_at` (`null` = permanent). | Show `error_message` to the player and stop. |
| 403 | `ACCOUNT_ARCHIVED` | The player asked to delete this account. `data` holds `archived_at` and `deletable_at`. | Tell the player to contact support to restore it. |
| 429 | `RATE_LIMITED` | Too many requests from this IP address (default 30 per minute, shared by the sign-in, email and deletion endpoints). | Wait one minute and retry. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 401 Unauthorized
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "SOCIAL_TOKEN_INVALID",
  "error_message": "the sign-in token is invalid or expired",
  "data": null
}
```

## Notes

- Accounts are never merged by email. A player who already has an account must sign in to it and then [link](link-identity.md) the provider.
- If another account already verified the same email, the new account is created with an empty email.
- The Facebook access token works only if the operator saved the App Secret; otherwise `PROVIDER_DISABLED`.

## Related

- [Link a social account](link-identity.md): `PUT /api/v1/auth/identities`
- [List sign-in methods](list-identities.md): `GET /api/v1/auth/identities`
