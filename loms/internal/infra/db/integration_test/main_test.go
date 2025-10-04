//go:build integration

package integration_db_test

import (
	"database/sql"
	"log"
	"os"
	prodmig "route256/loms/migrations"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

var (
	testDSN string
)

func TestMain(m *testing.M) {
	testDSN = os.Getenv("TEST_DATABASE_DSN")
	if testDSN == "" {
		testDSN = "postgres://loms-user:loms-password@localhost:5432/loms_db?sslmode=disable"
	}

	db, err := sql.Open("pgx", testDSN)
	if err != nil {
		log.Fatalf("sql.Open: %v", err)
	}
	defer db.Close()

	goose.SetBaseFS(prodmig.EmbedMigrations()) // см. ниже примечание
	if err := goose.SetDialect("postgres"); err != nil {
		log.Fatalf("goose.SetDialect: %v", err)
	}
	if err := goose.Up(db, "sql"); err != nil {
		log.Fatalf("goose.Up (prod migrations): %v", err)
	}

	code := m.Run()

	goose.SetBaseFS(prodmig.EmbedMigrations())
	_ = goose.DownTo(db, "sql", 0)

	os.Exit(code)
}
