package postgres

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CtxDB struct {
	Master  *pgxpool.Pool
	Replica *pgxpool.Pool
}

type dbtx interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func isSelect(sql string) bool {
	s := strings.TrimSpace(sql)
	return len(s) >= 6 && strings.EqualFold(s[:6], "SELECT")
}

func (c *CtxDB) pick(ctx context.Context, sql string) dbtx {
	if tx, ok := TxFromCtx(ctx); ok {
		return tx
	}
	if isSelect(sql) {
		return c.Replica
	}
	return c.Master
}

func (c *CtxDB) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	return c.pick(ctx, sql).Exec(ctx, sql, args...)
}
func (c *CtxDB) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return c.pick(ctx, sql).Query(ctx, sql, args...)
}
func (c *CtxDB) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return c.pick(ctx, sql).QueryRow(ctx, sql, args...)
}
