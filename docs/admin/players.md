# Players

## Looking up

- **Management → Players:** filter by ID, name or username, email, status, guests (**Guests only**), join date. Open a player to see the avatar, profile, sign-in methods and sessions. Admins cannot change or remove an avatar.
- **Management → Game data:** view `user_data` by player, game and update date.

`user_data` is written by both the player's client and game services, and the Account Service does not check its content. Do not treat it as proof of cheating or as a real balance.

## Signing out sessions

On the player's **Sessions** tab: **Sign out** one device or **Sign out all devices** (requires the write permission). The guest token (`guest_token`) is not revoked.

## Bans

**Management → Bans → Ban player** (requires the write permission):

| Field | Notes |
|---|---|
| Player, Game | No game selected means a global ban |
| Reason | **Visible to the player**, 1–500 characters |
| Internal note | Visible to admins only, up to 2000 characters |
| Permanent ban / Duration (hours) | Forever, or for a number of hours |

- Global ban: the player cannot sign in, refresh or use the player API (signing out and requesting account deletion still work). Game services receive `USER_BANNED`.
- Game ban: blocks only that game's `user_data` from the client and authentication for that game.
- Game services can still read and write a banned player's `user_data` (to save match results).
- Lifting early: open an active ban and choose **Lift ban**. History is kept with the status `In effect`, `Lifted` or `Expired`.

## Accounts the player asked to delete

When a player requests deletion in the game, the account is **archived**: it cannot sign in, and its data, username and email are kept.

- **Restore:** the player contacts support; after verifying ownership, open the player under **Management → Archived accounts** and choose **Restore**.
- **Delete permanently:** in **Archived accounts**, turn on **Ready to delete only** (oldest first), open each player, choose **Delete permanently** and retype the username. Possible only after the number of days set in **Config** (default 30). This cannot be undone.

Note:

- There is no automatic deletion job. The App Store requires real deletion, not just locking, so check this list regularly.
- Permanent deletion also removes bans: a banned person can register again with the same social account.
- The audit log keeps the player ID. Data stored by `user_id` in other services is not deleted with it.
