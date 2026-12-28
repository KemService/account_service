# Game Client API: endpoints

[Game Client API](README.md) · [Error codes](errors.md)

Base URL: `<PUBLIC_URL>` ([what it is](README.md#before-you-start)). "Token" means `Authorization: Bearer <access_token>`.

## Sign-in

| Method | Path | Auth | Description | Details |
|---|---|---|---|---|
| `POST` | `/api/v1/auth/register` | None | Create a password account | [register](register.md) |
| `POST` | `/api/v1/auth/login` | None | Sign in with username and password | [login](login.md) |
| `POST` | `/api/v1/auth/guest` | None | Create or sign in to a guest account | [guest-login](guest-login.md) |
| `POST` | `/api/v1/auth/social` | None | Sign in with Google, Facebook or Apple | [social-login](social-login.md) |

## Tokens and sessions

| Method | Path | Auth | Description | Details |
|---|---|---|---|---|
| `POST` | `/api/v1/auth/refresh` | None | Get new tokens | [refresh-token](refresh-token.md) |
| `POST` | `/api/v1/auth/logout` | Token | Sign out this device | [logout](logout.md) |
| `GET` | `/api/v1/auth/sessions` | Token | List signed-in devices | [list-sessions](list-sessions.md) |
| `POST` | `/api/v1/auth/sessions/revoke` | Token | Sign out one device | [delete-session](delete-session.md) |
| `DELETE` | `/api/v1/auth/sessions` | Token | Sign out all other devices | [delete-other-sessions](delete-other-sessions.md) |

## Linked accounts

| Method | Path | Auth | Description | Details |
|---|---|---|---|---|
| `GET` | `/api/v1/auth/identities` | Token | List sign-in methods | [list-identities](list-identities.md) |
| `PUT` | `/api/v1/auth/identities` | Token | Link a social account | [link-identity](link-identity.md) |
| `DELETE` | `/api/v1/auth/identities` | Token | Unlink a social account | [unlink-identity](unlink-identity.md) |

## Password

| Method | Path | Auth | Description | Details |
|---|---|---|---|---|
| `POST` | `/api/v1/auth/password` | Token | Change the password, or set the first one | [change-password](change-password.md) |
| `POST` | `/api/v1/auth/password/forgot` | None | Email a password reset code | [forgot-password](forgot-password.md) |
| `POST` | `/api/v1/auth/password/reset` | None | Set a new password with the code | [reset-password](reset-password.md) |

## Profile and email

| Method | Path | Auth | Description | Details |
|---|---|---|---|---|
| `GET` | `/api/v1/me` | Token | Get the profile | [get-profile](get-profile.md) |
| `PATCH` | `/api/v1/me` | Token | Change display name or email | [update-profile](update-profile.md) |
| `GET` | `/api/v1/me/avatar` | Token | Get the avatar as a JPEG file | [get-avatar](get-avatar.md) |
| `PUT` | `/api/v1/me/avatar` | Token | Upload an avatar | [put-avatar](put-avatar.md) |
| `DELETE` | `/api/v1/me/avatar` | Token | Remove the avatar | [delete-avatar](delete-avatar.md) |
| `POST` | `/api/v1/me/email/verification` | Token | Email a verification code | [request-email-verification](request-email-verification.md) |
| `POST` | `/api/v1/me/email/verify` | Token | Verify the email with the code | [verify-email](verify-email.md) |

## Account deletion

| Method | Path | Auth | Description | Details |
|---|---|---|---|---|
| `POST` | `/api/v1/me/delete` | Token | Request account deletion | [delete-account](delete-account.md) |

## Games and bans

| Method | Path | Auth | Description | Details |
|---|---|---|---|---|
| `GET` | `/api/v1/games` | Token | List available games | [list-games](list-games.md) |
| `GET` | `/api/v1/me/games` | Token | List games you have played | [list-played-games](list-played-games.md) |
| `POST` | `/api/v1/me/games/read` | Token | Check whether you have played a game | [get-played-game](get-played-game.md) |
| `GET` | `/api/v1/me/bans` | Token | List your active bans | [list-bans](list-bans.md) |
| `POST` | `/api/v1/me/ban/read` | Token | Check your ban status | [get-ban-status](get-ban-status.md) |

## Game data

| Method | Path | Auth | Description | Details |
|---|---|---|---|---|
| `POST` | `/api/v1/me/data/read` | Token | Read your game data | [get-user-data](get-user-data.md) |
| `PUT` | `/api/v1/me/data` | Token | Replace your game data | [put-user-data](put-user-data.md) |

## Operations

| Method | Path | Auth | Description | Details |
|---|---|---|---|---|
| `GET` | `/healthz` | None | Check that the service is up | [health](health.md) |
