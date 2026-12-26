// Package postgres mở kết nối, chạy transaction và migration.
package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Querier là phần chung của pool và transaction.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// DB giữ pool kết nối.
type DB struct {
	Pool *pgxpool.Pool
}

type txKey struct{}

// Open kết nối và ping PostgreSQL.
func Open(ctx context.Context, url string) (*DB, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		// Không kèm err: thông báo của pgx có thể chứa chuỗi kết nối.
		return nil, errors.New("invalid DATABASE_URL")
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db := &DB{Pool: pool}
	if err := db.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return db, nil
}

// Close đóng pool.
func (db *DB) Close() { db.Pool.Close() }

// Ping kiểm tra kết nối.
func (db *DB) Ping(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	return db.Pool.Ping(ctx)
}

// Q trả transaction trong context nếu có, ngược lại là pool.
func (db *DB) Q(ctx context.Context) Querier {
	if tx, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return tx
	}
	return db.Pool
}

// InTx chạy fn trong một transaction; mọi store gọi Q(ctx) đều dùng chung.
func (db *DB) InTx(ctx context.Context, fn func(context.Context) error) error {
	if _, ok := ctx.Value(txKey{}).(pgx.Tx); ok {
		return fn(ctx)
	}
	return pgx.BeginFunc(ctx, db.Pool, func(tx pgx.Tx) error {
		return fn(context.WithValue(ctx, txKey{}, tx))
	})
}

func pgCode(err error) (string, string) {
	var e *pgconn.PgError
	if errors.As(err, &e) {
		return e.Code, e.ConstraintName
	}
	return "", ""
}

// UniqueViolation trả tên ràng buộc unique bị vi phạm.
func UniqueViolation(err error) (string, bool) {
	code, name := pgCode(err)
	return name, code == "23505"
}

// MissingReference cho biết khóa ngoại trỏ tới bản ghi không tồn tại.
func MissingReference(err error) bool {
	code, _ := pgCode(err)
	return code == "23503"
}

// BadData cho biết PostgreSQL không nhận giá trị (lớp lỗi 22: data exception).
func BadData(err error) bool {
	code, _ := pgCode(err)
	return strings.HasPrefix(code, "22")
}

// NoRows cho biết truy vấn không có kết quả.
func NoRows(err error) bool { return errors.Is(err, pgx.ErrNoRows) }

// Contains trả mẫu ILIKE khớp chuỗi con, coi %, _ và \ là ký tự thường.
func Contains(v string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(v) + "%"
}
