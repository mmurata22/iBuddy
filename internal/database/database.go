package database

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// Open creates a pooled connection to a MySQL-compatible database (TiDB) and
// verifies it's reachable before returning.
func Open(databaseURL string) (*sql.DB, error) {
	// go-sql-driver/mysql's native DSN has no "mysql://" scheme; strip it if present
	// so the same DATABASE_URL also works as-is with golang-migrate, which expects one.
	dsn := strings.TrimPrefix(databaseURL, "mysql://")

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("open db: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping db: %w", err)
	}

	return db, nil
}
