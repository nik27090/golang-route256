package postgres

import (
	"context"
	"math/rand"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Role int

const (
	RoleWrite Role = iota
	RoleRead
)

type roleKey struct{}

func WithRead(ctx context.Context) context.Context {
	return context.WithValue(ctx, roleKey{}, RoleRead)
}
func WithWrite(ctx context.Context) context.Context {
	return context.WithValue(ctx, roleKey{}, RoleWrite)
}

func roleFromCtx(ctx context.Context) Role {
	if v, ok := ctx.Value(roleKey{}).(Role); ok {
		return v
	}
	return RoleWrite
}

type CtxDB struct {
	Master  *pgxpool.Pool
	Replica *pgxpool.Pool
}

type dbtx interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

func (c *CtxDB) shouldGoMaster() bool {
	return rand.Intn(10) == 0 // #nosec G404
}

func (c *CtxDB) pick(ctx context.Context) dbtx {
	if tx, ok := TxFromCtx(ctx); ok {
		return tx
	}
	switch roleFromCtx(ctx) {
	case RoleRead:
		if c.Replica != nil {
			if c.shouldGoMaster() {
				return c.Master
			}
			return c.Replica
		}
		return c.Master
	default:
		return c.Master
	}
}

func (c *CtxDB) Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error) {
	return c.pick(ctx).Exec(ctx, sql, args...)
}
func (c *CtxDB) Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error) {
	return c.pick(ctx).Query(ctx, sql, args...)
}
func (c *CtxDB) QueryRow(ctx context.Context, sql string, args ...any) pgx.Row {
	return c.pick(ctx).QueryRow(ctx, sql, args...)
}
