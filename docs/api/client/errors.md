# Game Client API: error codes

[Game Client API](README.md) · [All endpoints](endpoints.md)

Every error uses the same envelope. Branch on `error_code`, never on `error_message`: the message is English text meant for people and may change.

```json
{"success": false, "error_code": "INVALID_TOKEN", "error_message": "session is invalid or expired", "data": null}
```

| `error_code` | HTTP | Meaning | What the client should do | Returned by |
|---|---|---|---|---|
| `VALIDATION_ERROR` | 400 | A field has an invalid value. `data.field` names it. | Highlight the field and show `error_message`. | [register](register.md), [guest-login](guest-login.md), [social-login](social-login.md), [link-identity](link-identity.md), [unlink-identity](unlink-identity.md), [change-password](change-password.md), [forgot-password](forgot-password.md), [reset-password](reset-password.md), [update-profile](update-profile.md), [request-email-verification](request-email-verification.md), [delete-account](delete-account.md), [put-user-data](put-user-data.md) |
| `INVALID_REQUEST` | 400 | The body is not a single JSON object, a field has the wrong type, or the body is too large. | Fix the client code. | [register](register.md), [login](login.md), [guest-login](guest-login.md), [social-login](social-login.md), [refresh-token](refresh-token.md), [link-identity](link-identity.md), [unlink-identity](unlink-identity.md), [change-password](change-password.md), [forgot-password](forgot-password.md), [reset-password](reset-password.md), [update-profile](update-profile.md), [request-email-verification](request-email-verification.md), [verify-email](verify-email.md), [delete-account](delete-account.md), [put-user-data](put-user-data.md) |
| `INVALID_CODE` | 400 | An emailed code is wrong, expired, used, or tried too many times. | Retype it or request a new code. | [reset-password](reset-password.md), [verify-email](verify-email.md) |
| `INVALID_CREDENTIALS` | 401 | Wrong username, password or guest token. | Let the player try again. | [login](login.md), [guest-login](guest-login.md) |
| `INVALID_TOKEN` | 401 | Access or refresh token is missing, expired, used or revoked. | Refresh once; if that fails, sign in again. | [refresh-token](refresh-token.md), [logout](logout.md), [list-sessions](list-sessions.md), [delete-session](delete-session.md), [delete-other-sessions](delete-other-sessions.md), [list-identities](list-identities.md), [link-identity](link-identity.md), [unlink-identity](unlink-identity.md), [change-password](change-password.md), [get-profile](get-profile.md), [update-profile](update-profile.md), [request-email-verification](request-email-verification.md), [verify-email](verify-email.md), [delete-account](delete-account.md), [get-user-data](get-user-data.md), [put-user-data](put-user-data.md) |
| `SOCIAL_TOKEN_INVALID` | 401 | A Google, Facebook or Apple token is invalid or belongs to someone else. | Sign in again with the provider SDK. | [social-login](social-login.md), [link-identity](link-identity.md), [delete-account](delete-account.md) |
| `USER_BANNED` | 403 | Banned globally or from this game. `data` = `{"reason": "...", "expires_at": null}`. | Show `error_message`; do not retry. | [login](login.md), [guest-login](guest-login.md), [social-login](social-login.md), [refresh-token](refresh-token.md), [list-sessions](list-sessions.md), [delete-session](delete-session.md), [delete-other-sessions](delete-other-sessions.md), [list-identities](list-identities.md), [link-identity](link-identity.md), [unlink-identity](unlink-identity.md), [change-password](change-password.md), [get-profile](get-profile.md), [update-profile](update-profile.md), [request-email-verification](request-email-verification.md), [verify-email](verify-email.md), [get-user-data](get-user-data.md), [put-user-data](put-user-data.md) |
| `ACCOUNT_ARCHIVED` | 403 | Deletion was requested. `data` = `{"archived_at": "...", "deletable_at": "..."}`. | Send the player to support. | [login](login.md), [guest-login](guest-login.md), [social-login](social-login.md), [reset-password](reset-password.md) |
| `PROVIDER_DISABLED` | 403 | This sign-in method, guest included, is switched off. | Hide the button. | [guest-login](guest-login.md), [social-login](social-login.md), [link-identity](link-identity.md), [delete-account](delete-account.md) |
| `GAME_DISABLED` | 403 | The game is switched off. | Show a maintenance message. | [get-user-data](get-user-data.md), [put-user-data](put-user-data.md) |
| `NOT_FOUND` | 404 | Unknown game, provider, session or URL. | Check the URL and IDs. | [social-login](social-login.md), [delete-session](delete-session.md), [link-identity](link-identity.md), [unlink-identity](unlink-identity.md), [delete-account](delete-account.md), [get-user-data](get-user-data.md), [put-user-data](put-user-data.md) |
| `USERNAME_TAKEN` | 409 | Username already in use. | Ask for another. | [register](register.md), [change-password](change-password.md) |
| `EMAIL_TAKEN` | 409 | Email already verified by another account. | Ask for another. | [verify-email](verify-email.md) |
| `IDENTITY_IN_USE` | 409 | Social account linked to another player. | Use another social account. | [link-identity](link-identity.md) |
| `PROVIDER_ALREADY_LINKED` | 409 | A different account of this provider is already linked. | Unlink it first. | [link-identity](link-identity.md) |
| `LAST_LOGIN_METHOD` | 409 | Cannot remove the only sign-in method. | Set a password first. | [unlink-identity](unlink-identity.md) |
| `DATA_CONFLICT` | 409 | `user_data` changed since it was read. `data` is the current copy. | Merge and write again. | [put-user-data](put-user-data.md) |
| `RATE_LIMITED` | 429 | Too many attempts. | Wait; never retry in a tight loop. | [register](register.md), [login](login.md), [guest-login](guest-login.md), [social-login](social-login.md), [link-identity](link-identity.md), [unlink-identity](unlink-identity.md), [change-password](change-password.md), [forgot-password](forgot-password.md), [reset-password](reset-password.md), [update-profile](update-profile.md), [request-email-verification](request-email-verification.md), [verify-email](verify-email.md), [delete-account](delete-account.md) |
| `INTERNAL_ERROR` | 500 | Server error. | Retry later; report `X-Request-Id`. | any endpoint |
| `SERVICE_UNAVAILABLE` | 503 | A provider, the mail server or the database is unavailable or not configured. | Retry later. | [social-login](social-login.md), [link-identity](link-identity.md), [forgot-password](forgot-password.md), [request-email-verification](request-email-verification.md), [delete-account](delete-account.md), [health](health.md) |

An unknown URL or method returns 404 `NOT_FOUND` with the same envelope.
