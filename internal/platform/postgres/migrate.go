package postgres

import (
	"context"
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

// Khóa advisory để hai tiến trình không chạy migration cùng lúc.
const migrationLock = 824019317

// Migrate chạy các file .sql chưa áp dụng, theo thứ tự tên.
func (db *DB) Migrate(ctx context.Context, files fs.FS) error {
	names, err := fs.Glob(files, "*.sql")
	if err != nil {
		return fmt.Errorf("list migrations: %w", err)
	}
	slices.Sort(names)
	return db.InTx(ctx, func(ctx context.Context) error {
		q := db.Q(ctx)
		if _, err := q.Exec(ctx, `SELECT pg_advisory_xact_lock($1)`, migrationLock); err != nil {
			return fmt.Errorf("lock migrations: %w", err)
		}
		if _, err := q.Exec(ctx, `CREATE TABLE IF NOT EXISTS schema_migrations (
			version text PRIMARY KEY, applied_at timestamptz NOT NULL DEFAULT now())`); err != nil {
			return fmt.Errorf("create schema_migrations: %w", err)
		}
		for _, name := range names {
			version := strings.TrimSuffix(name, ".sql")
			var done bool
			if err := q.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM schema_migrations WHERE version=$1)`, version).Scan(&done); err != nil {
				return fmt.Errorf("check migration %s: %w", version, err)
			}
			if done {
				continue
			}
			body, err := fs.ReadFile(files, name)
			if err != nil {
				return fmt.Errorf("read migration %s: %w", version, err)
			}
			// Không tham số nên pgx gửi được nhiều câu lệnh trong một Exec.
			if _, err := q.Exec(ctx, string(body)); err != nil {
				return fmt.Errorf("apply migration %s: %w", version, err)
			}
			if _, err := q.Exec(ctx, `INSERT INTO schema_migrations (version) VALUES ($1)`, version); err != nil {
				return fmt.Errorf("record migration %s: %w", version, err)
			}
		}
		return nil
	})
}
