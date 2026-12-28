## Security & Git (mandatory)
- Do not commit `.env`, secrets, passwords, database dumps or build artifacts.
- Configure through environment variables, with samples declared in `.env.example`.
- Never log or return passwords, tokens or SECRET_KEY (returned only once, at creation). The database stores only hashes of tokens and keys.
- SQL always uses parameters; never trust a `user_id` sent by the client.
- Managing SECRET_KEY requires the `can_manage_keys` permission, which does not come with the write permission.
- `/internal` exists only on the service port; never mount it on the public port.

## Code structure
- Split by feature: `internal/<module>/`; infrastructure in `internal/platform/`; only `internal/app/` wires modules together.
- A module owns its tables; to get another module's data, call it through an interface declared on the consumer side. Exception: foreign keys in migrations.
- `platform/` does not import business modules. Do not create `utils`/`common` packages.
- There is no stable release yet (beta versions do not count; the first stable one is `1.1.0`): change the schema by editing `migrations/001_init.sql` directly, without adding files; recreate dev databases, and note the schema change in `CHANGELOG.md`. From `1.1.0` on, do not edit old migrations; add the next numbered file.
- A change to `/internal/users/authenticate` must keep the contract in `docs/api/service/authenticate-user.md`.
- Adding, changing or removing a player API (public port) or service API (`/internal`) requires updating the list on the **API URLs** page (`web/admin/src/pages/ApiUrls.tsx`) in the same change, along with the docs in `docs/api/client/` or `docs/api/service/`: the API's own page, `endpoints.md`, `errors.md`.
- Write all documentation in English.
- Docs are for anyone who runs the service: use placeholders (`<PUBLIC_URL>`, `<ADMIN_URL>`, `<SERVICE_URL>`, `<PUBLIC_PORT>`...), not fixed ports or IP addresses; default values appear only in `docs/operations/configuration.md`.

## Admin site
- The web only displays and calls the API; permissions and business rules live in the API.
- Admins can only view player profiles and game data; they cannot edit them or reset passwords. The only actions on a player: ban/unban, sign out sessions, restore or permanently delete an account the player asked to delete (requires the write permission).
- Light theme, entirely in English, switches instead of checkboxes, collapsible cards, one card per row.

## graphify

This project has a knowledge graph at graphify-out/ with god nodes, community structure, and cross-file relationships.

When the user types `/graphify`, use the installed graphify skill or instructions before doing anything else.

Rules:
- When graphify-out/graph.json exists, use the graph before your first grep, search or source-file read for a codebase question, and put this rule in every subagent prompt that explores code. For a precise structural lookup, run a terse `file:line` command — `graphify def NAME`, `graphify callers NAME` / `graphify callees NAME` (add `--depth 3` for callers of callers), `graphify chain FROM TO`, `graphify importers FILE`, `graphify tests NAME`, or `graphify outline FILE`; `callers` already cross-checks with rg, so do not grep again to confirm. Use `graphify query "<question>"` for a broad question about how a feature spans files. Read raw files only for the lines these commands point to. Use `graphify path "<A>" "<B>"` for relationships and `graphify explain "<concept>"` for focused concepts. When the answer is under a Markdown heading, `graphify section "<heading>"` prints that section's text, so the .md need not be opened. These return a scoped subgraph, usually much smaller than GRAPH_REPORT.md or raw grep output.
- Dirty graphify-out/ files are expected after hooks or incremental updates; dirty graph files are not a reason to skip graphify. Only skip graphify if the task is about stale or incorrect graph output, or the user explicitly says not to use it.
- If graphify-out/wiki/index.md exists, use it for broad navigation instead of raw source browsing.
- Read graphify-out/GRAPH_REPORT.md only for broad architecture review or when query/path/explain do not surface enough context.
- After modifying code, run `graphify update .` to keep the graph current (AST-only, no API cost).
- A committed graphify-out/graph.json is rewritten whole on every build, so a large diff to it in a pull request is expected. Do not flag it as churn or suggest skipping the graph rebuild or its hooks.
