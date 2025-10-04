package postgres

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func NewPool(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, err
	}

	cfg.MaxConns = 10
	cfg.MinConns = 2
	cfg.HealthCheckPeriod = 30 * time.Second
	cfg.MaxConnLifetime = time.Hour
	cfg.MaxConnIdleTime = 5 * time.Minute

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}

	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, err
	}

	return pool, nil
}

type txKey struct{}

func CtxWithTx(ctx context.Context, tx pgx.Tx) context.Context {
	return context.WithValue(ctx, txKey{}, tx)
}
func TxFromCtx(ctx context.Context) (pgx.Tx, bool) {
	tx, ok := ctx.Value(txKey{}).(pgx.Tx)
	return tx, ok
}

type TxManager struct{ pool *pgxpool.Pool }

func NewTxManager(pool *pgxpool.Pool) *TxManager { return &TxManager{pool: pool} }

func (m *TxManager) withTx(ctx context.Context, opts pgx.TxOptions, fn func(ctx context.Context) error) (err error) {
	if _, ok := TxFromCtx(ctx); ok {
		return fn(ctx)
	}

	tx, err := m.pool.BeginTx(ctx, opts)
	if err != nil {
		return err
	}
	ctx = CtxWithTx(ctx, tx)
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback(ctx)
			panic(p)
		}
		if err != nil {
			_ = tx.Rollback(ctx)
		} else {
			err = tx.Commit(ctx)
		}
	}()
	err = fn(ctx)
	return
}

func (m *TxManager) WithReadCommitted(ctx context.Context, fn func(ctx context.Context) error) error {
	return m.withTx(ctx, pgx.TxOptions{IsoLevel: pgx.ReadCommitted}, fn)
}
func (m *TxManager) WithRepeatableRead(ctx context.Context, fn func(ctx context.Context) error) error {
	return m.withTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead}, fn)
}

type NoopTxManager struct{}

func (NoopTxManager) WithReadCommitted(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}
func (NoopTxManager) WithRepeatableRead(ctx context.Context, fn func(ctx context.Context) error) error {
	return fn(ctx)
}
