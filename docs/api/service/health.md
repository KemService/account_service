# Health check

[Service API](README.md) · [All endpoints](endpoints.md) · [Error codes](errors.md)

`GET /healthz`

Tells whether the service is ready. Use it for readiness probes.

## Authentication

No authentication.

## Parameters

This endpoint takes no parameters and no request body.

## Request

```http
GET /healthz HTTP/1.1
Host: <service-host>
```

## Response

```http
HTTP/1.1 200 OK
Content-Type: application/json; charset=utf-8

{"success": true, "error_code": "", "error_message": "", "data": {"status": "ok"}}
```

### Fields of `data`

| Field | Type | Description |
|---|---|---|
| `status` | string | Always `ok`. |

## Errors

| HTTP | `error_code` | When | What to do |
|---|---|---|---|
| 503 | `SERVICE_UNAVAILABLE` | The database is not ready. | Retry with a growing delay. |
| 500 | `INTERNAL_ERROR` | Unexpected server error. | Retry later. Report the `X-Request-Id` response header to the operator. |

Example:

```http
HTTP/1.1 503 Service Unavailable
Content-Type: application/json; charset=utf-8

{
  "success": false,
  "error_code": "SERVICE_UNAVAILABLE",
  "error_message": "database is not ready",
  "data": null
}
```
