# Accounts and permissions

## Admin account life cycle

1. A new person registers on the sign-in screen (username, password, name, email). The account is `pending`.
2. Root opens **Administration → Admins** and chooses **Approve** or **Reject**. Rejecting deletes the account.
3. An approved account has read access. Root turns on more permissions with the switches.
4. Turn off **Account enabled** to lock it: all its sessions are signed out at once. Turn it on again to unlock.

Root is created the first time from `ADMIN_INIT_*` ([Installation](../operations/install.md)). There is only one root; it cannot be disabled and its permissions cannot be changed.

## Permissions

| Permission | Allows |
|---|---|
| Read (default) | View players, bans, game data, games, API URLs, audit log |
| **Can make changes** | Ban/unban, sign out player sessions, restore or permanently delete archived accounts, add/edit games |
| **Can manage service keys and social login** | Service keys, Social login, Email, Config |

The last two are independent: the write permission does not include key management. Only root can grant them.

## Your own account

- **Profile:** change your name and email.
- **Change password:** afterwards, every other browser is signed out.
- **Sessions:** view and sign out the browsers that are signed in.

Too many failed sign-ins are temporarily blocked (by default 5 in 15 minutes). There is no way to reset a forgotten root password.

## Audit log

**Administration → Audit log** records sign-ins (failed ones too), permission changes, bans, actions on players, games, keys and configuration, with who did it, the IP address and the time. Filter by **Action**, **Actor**, **Date**.
