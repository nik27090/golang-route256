//go:build integration

package integration_db_test

import (
	"context"
	"testing"

	dbinfra "route256/loms/internal/infra/db"
	dbgen "route256/loms/internal/infra/db/gen"

	"github.com/jackc/pgx/v5/pgxpool"
)

func newPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	p, err := dbinfra.NewPool(context.Background(), testDSN)
	if err != nil {
		t.Fatalf("NewPool: %v", err)
	}
	t.Cleanup(func() { p.Close() })
	return p
}

func q(t *testing.T) *dbgen.Queries {
	return dbgen.New(newPool(t))
}
