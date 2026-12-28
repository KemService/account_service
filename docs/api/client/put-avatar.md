# Upload an avatar

[Game Client API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`PUT /api/v1/me/avatar`

Sets the player's avatar, replacing the current one.

## Authentication

`Authorization: Bearer <access_token>` of the signed-in player.

## Parameters

The request body is the image file itself: raw bytes, not JSON, base64 or a multipart form.

| Name | In | Type | Required | Description |
|---|---|---|---|---|
| (body) | body | binary | yes | A JPEG or PNG file, at most 2 MB and 2048×2048 pixels. |

## Request

```http
PUT /api/v1/me/avatar HTTP/1.1
Host: <public-host>
Authorization: Bearer <access_token>
Content-Type: image/png

<bytes of the image file>
```

## Response

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{"success": true, "error_code": "", "error_message": "", "data": null}
```

`data` is `null`. Call [get-avatar](get-avatar.md) to get the stored image.

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 400 | `VALIDATION_ERROR` | `data.field` = `avatar`: the body is not a JPEG or PNG image, or is too large. | Show `error_message` and let the player choose another picture. |
| 400 | `INVALID_REQUEST` | The body could not be read completely. | Send it again. |
| 401 | `INVALID_TOKEN` | The access token is missing, expired or revoked. | Call [refresh-token](refresh-token.md) once and retry. If it fails again, show the sign-in screen. |
| 403 | `USER_BANNED` | The account is banned. `data` holds `reason` and `expires_at` (`null` = permanent). | Show `error_message` to the player and stop. |
| 429 | `RATE_LIMITED` | More than 20 uploads per hour for this player. Rejected images count too. | Wait and retry. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 400 Bad Request
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "VALIDATION_ERROR",
  "error_message": "avatar must be a JPEG or PNG image",
  "data": {"field": "avatar"}
}
```

## Notes

- The image is always stored as JPEG and shrunk to fit within 256×256 pixels. Proportions are kept and nothing is cropped: 1000×500 becomes 256×128. Smaller images are not enlarged.
- Transparent areas become white.
- Metadata is removed and EXIF orientation is ignored. Rotate photos upright before uploading, or they may appear sideways.
- A rejected upload leaves the current avatar unchanged.

## Related

- [Remove the avatar](delete-avatar.md): `DELETE /api/v1/me/avatar`
- [Get the avatar](get-avatar.md): `GET /api/v1/me/avatar`
