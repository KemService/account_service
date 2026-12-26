## Bảo mật & Git (bắt buộc)
- Không commit `.env`, secret, mật khẩu, file dump DB hay build artifact.
- Cấu hình qua biến môi trường, khai báo mẫu trong `.env.example`.
- Không ghi log hay trả về mật khẩu, token, SECRET_KEY (chỉ trả một lần lúc tạo). DB chỉ lưu băm của token và key.
- SQL luôn dùng tham số; không tin `user_id` từ client.
- Quản lý SECRET_KEY cần quyền `can_manage_keys`, không đi kèm quyền ghi.
- `/internal` chỉ nằm trên cổng dịch vụ; không gắn vào cổng công khai.

## Cấu trúc mã
- Chia theo tính năng: `internal/<module>/`; hạ tầng ở `internal/platform/`; chỉ `internal/app/` ghép module.
- Module tự quản bảng của mình; cần dữ liệu module khác thì gọi qua interface khai báo ở phía dùng. Ngoại lệ: khóa ngoại trong migration.
- `platform/` không import module nghiệp vụ. Không tạo package `utils`/`common`.
- Dịch vụ chưa phát hành: đổi schema thì sửa thẳng `migrations/001_init.sql`, không thêm file mới, và thêm SQL nâng cấp vào mục "Nâng cấp database cũ" trong `docs/operations.md`. Sau khi phát hành thì không sửa migration cũ; thêm file số tiếp theo.
- Đổi `/internal/users/authenticate` phải giữ hợp đồng trong `docs/integration/matchmaking.md`.
- Thêm, sửa hoặc xóa API cho người chơi (cổng public) hay dịch vụ (`/internal`) thì phải sửa danh sách ở trang **API URLs** (`web/admin/src/pages/ApiUrls.tsx`) trong cùng thay đổi, kèm tài liệu tương ứng (`docs/api/client.md` hoặc `docs/integration/matchmaking.md`).

## Trang Admin
- Web chỉ hiển thị và gọi API; quyền và nghiệp vụ nằm ở API.
- Admin chỉ xem hồ sơ và game data của người chơi; không sửa, không đặt lại mật khẩu. Thao tác duy nhất trên người chơi: ban/gỡ ban, đăng xuất phiên, khôi phục hoặc xóa hẳn tài khoản người chơi đã yêu cầu xóa (cần quyền ghi).
- Theme light, toàn bộ tiếng Anh, switch thay checkbox, card mở/đóng được, mỗi card một dòng.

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
