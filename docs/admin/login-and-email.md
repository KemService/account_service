# Sign-in and email

These pages require the permission **Can manage service keys and social login**; changes take effect at once.

## Config

**Administration → Config**

- **Allow new guest accounts:** off by default. When off, existing guests can still sign in. A banned guest can create a new guest account (only the per-IP rate limit applies); turn it off if this is abused. Abandoned guest accounts are not deleted automatically.
- **Archive days:** how many days an archived account is kept before it can be permanently deleted (1–3650). Also applies to accounts already archived.

## Social login

**Administration → Social login.** The server must be able to reach Google, Apple and Facebook ([Deployment](../operations/deployment.md#outbound-connections)).

| Provider | What to enter |
|---|---|
| Google | The OAuth client ID of each platform (Android, iOS, web), up to 10 |
| Apple | The app's Bundle ID, plus the Services ID for web sign-in; Team ID, Key ID and private key (`.p8`) to revoke tokens when a player deletes the account |
| Facebook | Exactly one App ID; the App Secret if the game sends access tokens |

Secrets are encrypted with `SECRETS_ENCRYPTION_KEY`: set this variable and restart before saving them.

### Facebook data deletion URL

Save the App Secret, then copy the URL on the Facebook card into the app's Data Deletion Request URL. It must be a public HTTPS URL, so set `PUBLIC_API_URL`. When Facebook sends a request:

- The account has another sign-in method: only Facebook is unlinked (profile name and email stay).
- Facebook is the only method, or the player is banned globally: the account is archived.

Two routes on the public port exist only for Facebook; games and services do not call them:

- `POST /api/v1/auth/facebook/data-deletion`: takes a `signed_request` form field. On success it returns `{"url":"...","confirmation_code":"..."}` without the common envelope, as Facebook requires.
- `GET /data-deletion/{code}`: an HTML page showing the status of the request.

## Email

**Administration → Email.** Used to send email verification codes and password reset codes. While it is off, players cannot verify their email or recover a password.

1. Enter host, port, security (STARTTLS, TLS or None), username, password, sender address and name, then click **Save**.
2. Use **Send a test email**.
3. Turn on **Send email** and save.

- The password is encrypted with `SECRETS_ENCRYPTION_KEY`; set this variable before saving. Changing the host requires entering the password again.
- **None** is unencrypted; use it only for an internal relay without authentication.
