# Games and Service keys

## Games

**Management → Games → Add game** (requires the write permission):

| Field | Notes |
|---|---|
| Game code | 1–64 characters of `a-z A-Z 0-9 . _ -`; saved in lowercase. Clients and services send it; upper and lower case match the same game. **Cannot be changed after creation** |
| Name | 1–128 characters |
| Max user data (KB) | Limit of `user_data` per player: 1–1024, default 512 |

Open a game to change its name or limit, or to turn off **Players can sign in to this game**. When a game is off, clients and services receive `GAME_DISABLED`. Games cannot be deleted.

Lowering the limit does not cut stored data; it only rejects later writes that exceed it.

## Service keys

Every service that calls `/internal` needs a SECRET_KEY. Requires the permission **Can manage service keys and social login**.

- **Create key:** give it a name and description. The key value is **shown only once**; the database stores only a hash.
- Turning a key off (**Key is active**) or deleting it takes effect on the next request.
- Rotate without downtime: create a new key, switch the calling service, then turn off the old key.
- Every active key can read and write every game. Give each service its own key so you can revoke them separately.
