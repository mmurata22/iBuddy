// Package testutil provides shared helpers for integration tests. Only
// integration-tagged test files (//go:build integration) import this, but
// the package itself carries no build tag so it's still type-checked by a
// plain `go build ./...`.
package testutil

import (
	"context"
	"database/sql"
	"path/filepath"
	"runtime"
	"testing"

	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	mysqlmigrate "github.com/golang-migrate/migrate/v4/database/mysql"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go/modules/mysql"
)

// NewMySQLContainer starts an ephemeral MySQL container, applies every
// migration in db/migrations against it, and returns a connected *sql.DB.
// The container and connection are torn down automatically via t.Cleanup.
func NewMySQLContainer(t *testing.T) *sql.DB {
	t.Helper()
	ctx := context.Background()

	container, err := mysql.Run(ctx, "mysql:8.0",
		mysql.WithDatabase("ibuddy_test"),
		mysql.WithUsername("ibuddy"),
		mysql.WithPassword("ibuddy"),
	)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = container.Terminate(context.Background())
	})

	connStr, err := container.ConnectionString(ctx, "parseTime=true")
	require.NoError(t, err)

	db, err := sql.Open("mysql", connStr)
	require.NoError(t, err)
	t.Cleanup(func() {
		_ = db.Close()
	})
	require.NoError(t, db.PingContext(ctx))

	driver, err := mysqlmigrate.WithInstance(db, &mysqlmigrate.Config{})
	require.NoError(t, err)

	m, err := migrate.NewWithDatabaseInstance(migrationsSourceURL(), "mysql", driver)
	require.NoError(t, err)
	require.NoError(t, m.Up())

	return db
}

// migrationsSourceURL locates db/migrations relative to this source file
// (not the caller's working directory), so it resolves correctly no matter
// which package's test invokes NewMySQLContainer.
func migrationsSourceURL() string {
	_, thisFile, _, _ := runtime.Caller(0)
	dir := filepath.Join(filepath.Dir(thisFile), "..", "..", "db", "migrations")
	abs, err := filepath.Abs(dir)
	if err != nil {
		abs = dir
	}
	return "file://" + filepath.ToSlash(abs)
}
