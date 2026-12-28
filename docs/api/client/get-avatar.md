# Get the avatar

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`GET /api/v1/me/avatar`

Returns the avatar of the signed-in player as a JPEG file.

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

This endpoint takes no parameters and no request body.

## Request

```http
GET /api/v1/me/avatar HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
```

## Response

```http
HTTP/1.1 200 OK
Content-Type: image/jpeg

<bytes of the JPEG file>
```

A successful response is the image itself, **not** the usual JSON envelope. Errors still use the envelope, so check the HTTP status before reading the body.

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 401 | `INVALID_TOKEN` | The access token is missing, expired or revoked. | Call [refresh-token](refresh-token.md) once and retry. If it fails again, show the sign-in screen. |
| 403 | `USER_BANNED` | The account is banned. `data` holds `reason` and `expires_at` (`null` = permanent). | Show `error_message` to the player and stop. |
| 404 | `NOT_FOUND` | The player has no avatar. | Show a default picture. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 404 Not Found
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "NOT_FOUND",
  "error_message": "avatar not found",
  "data": null
}
```

## Notes

- The image is at most 256×256 pixels and keeps the proportions of the uploaded picture, so it may not be square.
- Keep the image in memory and call this endpoint again only after the avatar changes.

## Related

- [Upload an avatar](put-avatar.md): `PUT /api/v1/me/avatar`
- [Remove the avatar](delete-avatar.md): `DELETE /api/v1/me/avatar`
- [Get the profile](get-profile.md): `GET /api/v1/me`
