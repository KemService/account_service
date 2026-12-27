# Refresh tokens

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`POST /api/v1/auth/refresh`

Exchanges a refresh token for a new pair. Call it when a request returns `INVALID_TOKEN`, or shortly before `expires_in` runs out.

## Authentication

No authentication. Do not send an `Authorization` header.

## Parameters

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| `refresh_token` | body | string | yes | The latest refresh token you stored. |

## Request

```http
POST /api/v1/auth/refresh HTTP/1.1
Host: <public-host>
Content-Type: application/json

{"refresh_token": "Qw8rT2yU5iOpAs1dFgHj3kLzXcVbNm4qWeRtYuIoP0a"}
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
    "access_token": "Hk2jL9pQ4rS7tU1vW8xY3zA6bC0dE5fG-nM_oPqRsTu",
    "refresh_token": "Lm5nB8vC1xZ4aS7dF0gH3jK6qW9eR2tY_uIoPaSdFgH",
    "expires_in": 3600
  }
}
```

### Fields of `data`

| Field | Type | Description |
|---|---|---|
| `access_token` | string | Send it as `Authorization: Bearer <access_token>`. |
| `refresh_token` | string | Use it once with [refresh-token](refresh-token.md) to get a new pair. |
| `expires_in` | integer | Lifetime of `access_token` in seconds (default 3600). |

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 400 | `INVALID_REQUEST` | The body is not a single JSON object, or a field has the wrong JSON type. | Fix the request. This is a client bug. |
| 401 | `INVALID_TOKEN` | The refresh token is wrong, expired, already used or revoked. | Delete the stored tokens and show the sign-in screen. |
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

## Notes

- **Both old tokens stop working.** Save the new pair before doing anything else.
- A refresh token works once. Run only one refresh at a time; make other requests wait for it.
- A refresh token lives 30 days by default, counted again from each refresh.

## Related

- [Log out](logout.md): `POST /api/v1/auth/logout`
- [Log in](login.md): `POST /api/v1/auth/login`
