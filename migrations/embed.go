// Package migrations nhúng các file SQL vào binary.
package migrations

import "embed"

// Files chứa mọi migration.
//
//go:embed *.sql
var Files embed.FS
