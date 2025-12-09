package postgres

import (
	"context"
	"math/rand"
	"route256/loms/internal/infra/metrics"
	"time"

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
type metodyKey struct{}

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

func WithMethod(ctx context.Context, method string) context.Context {
	return context.WithValue(ctx, metodyKey{}, method)
}

func methodFromCtx(ctx context.Context) string {
	if v, ok := ctx.Value(metodyKey{}).(string); ok {
		return v
	}
	return "unknown"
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

func (c *CtxDB) Exec(ctx context.Context, sql string, args ...any) (ct pgconn.CommandTag, err error) {
	metrics.PostgresRequestIncrement(methodFromCtx(ctx))
	defer func(now time.Time) {
		var status string
		if err == nil {
			status = metrics.DBStatusOk
		} else {
			status = metrics.DBStatusError
		}
		metrics.PostgresRequestDuration(methodFromCtx(ctx), status, time.Since(now))
	}(time.Now())

	return c.pick(ctx).Exec(ctx, sql, args...)
}
func (c *CtxDB) Query(ctx context.Context, sql string, args ...any) (r pgx.Rows, err error) {
	metrics.PostgresRequestIncrement(methodFromCtx(ctx))
	defer func(now time.Time) {
		var status string
		if err == nil {
			status = metrics.DBStatusOk
		} else {
			status = metrics.DBStatusError
		}
		metrics.PostgresRequestDuration(methodFromCtx(ctx), status, time.Since(now))
	}(time.Now())

	return c.pick(ctx).Query(ctx, sql, args...)
}
func (c *CtxDB) QueryRow(ctx context.Context, sql string, args ...any) (r pgx.Row) {
	metrics.PostgresRequestIncrement(methodFromCtx(ctx))
	defer func(now time.Time) {
		metrics.PostgresRequestDuration(methodFromCtx(ctx), metrics.DBStatusOk, time.Since(now))
	}(time.Now())

	return c.pick(ctx).QueryRow(ctx, sql, args...)
}
