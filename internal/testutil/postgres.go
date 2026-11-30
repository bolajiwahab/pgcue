// Package testutil provides test fixtures, I/O doubles, and PostgreSQL setup.
package testutil

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

const postgresTimeout = 5 * time.Second

// PostgresDSN returns the required test database connection string.
// With -short, tests that need PostgreSQL are skipped.
func PostgresDSN(t *testing.T) string {
	t.Helper()
	if testing.Short() {
		t.Skip("requires PostgreSQL; run without -short")
	}
	dsn := os.Getenv("PGCUE_TEST_DSN")
	if dsn == "" {
		t.Fatal("PGCUE_TEST_DSN is required; run make test-integration to provision PostgreSQL")
	}
	return dsn
}

// ConnectPostgres opens a separate connection and closes it when the test finishes.
func ConnectPostgres(t *testing.T) *pgx.Conn {
	t.Helper()
	return connectPostgres(t, PostgresDSN(t))
}

// CreatePostgresDatabase opens an isolated database and drops it after its connections close.
func CreatePostgresDatabase(t *testing.T) *pgx.Conn {
	t.Helper()
	setup := ConnectPostgres(t)
	dsn, err := url.Parse(PostgresDSN(t))
	if err != nil {
		t.Fatalf("parse PostgreSQL test URI: %v", err)
	}
	name := "pgcue_test_" + rand.Text()
	identifier := pgx.Identifier{name}.Sanitize()
	ctx, cancel := context.WithTimeout(t.Context(), postgresTimeout)
	defer cancel()
	if _, err := setup.Exec(ctx, "CREATE DATABASE "+identifier); err != nil {
		t.Fatalf("create PostgreSQL test database: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), postgresTimeout)
		defer cancel()
		if _, err := setup.Exec(ctx, "DROP DATABASE "+identifier+" WITH (FORCE)"); err != nil {
			t.Errorf("drop PostgreSQL test database: %v", err)
		}
	})
	dsn.Path, dsn.RawPath = "/"+name, ""
	return connectPostgres(t, dsn.String())
}

func connectPostgres(t *testing.T, dsn string) *pgx.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), postgresTimeout)
	defer cancel()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatalf("connect to PostgreSQL using PGCUE_TEST_DSN: %v", err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), postgresTimeout)
		defer cancel()
		if err := conn.Close(ctx); err != nil {
			t.Errorf("close PostgreSQL test connection: %v", err)
		}
	})
	return conn
}
