# Scaling

The service is designed to **run as a single instance**.

## More load on one instance

- **RAM and CPU:** passwords are hashed with Argon2id, using 64 MiB each time. The number of concurrent hashes is `max(2, GOMAXPROCS/2)`; other requests queue. If sign-in is slow under load, add CPU, and allow 64 MiB for each concurrent hash.
- **Database:** the connection pool uses the `pgx` defaults. Outside Docker you can add `pool_max_conns=<n>` to `DATABASE_URL`; with Compose, edit the `DATABASE_URL` line in `deploy/docker-compose.yml`.
- **`user_data`:** up to 1024 KB per player per game. Set a small limit for games that do not need more (**Games** page).
- **Avatars:** stored in the database as JPEG, at most 256×256 pixels, usually tens of kilobytes each. They add to the database and backup size. Each instance processes at most two uploads at a time; others queue.

## Running several instances

Sessions, Admin site configuration and data are all in the database, so any instance can serve a request. Migrations use an advisory lock, so two instances starting at once do not run them twice.

What is missing: **rate limit counters are kept in memory** (`internal/platform/ratelimit`). With N instances each counts separately, so the password attempt, per-IP, email code and avatar upload limits become up to N times looser, and a restart clears the counters. Before running several instances, move the counters to shared storage (for example Redis or a PostgreSQL table) with the same three methods `Hit`, `Count`, `Reset`, and wire it in `internal/app/app.go`.

The email code's own limits (expiry, wrong attempts, the 60-second gap between sends) are stored in the database, so they stay correct.
