// Package storage persists cards, timers and segments in a local SQLite
// database (ADR-0002) and implements tracker.Repository.
package storage

import (
	"context"
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite" // registers the "sqlite" driver
)

// pragmaQuery is applied by the driver to every new connection, so the
// pragmas hold even if database/sql replaces the connection. busy_timeout
// comes first so the switch to WAL already waits on locks.
const pragmaQuery = "_pragma=busy_timeout(5000)" +
	"&_pragma=foreign_keys(1)" +
	"&_pragma=journal_mode(WAL)" +
	"&_pragma=synchronous(NORMAL)"

// Store is the SQLite-backed repository.
type Store struct {
	db *sql.DB
}

// Open opens (creating if needed) the database at path, including its parent
// directory, configures it and applies pending migrations. On error,
// everything opened is closed.
func Open(ctx context.Context, path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, fmt.Errorf("open store: create directory: %w", err)
	}
	db, err := sql.Open("sqlite", dsn(path))
	if err != nil {
		return nil, fmt.Errorf("open store: %w", err)
	}
	// One process, one connection: no contention between connections.
	db.SetMaxOpenConns(1)

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("open store %s: %w", path, err)
	}
	if err := migrate(ctx, db); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("open store %s: %w", path, err)
	}
	return &Store{db: db}, nil
}

// Close closes the database.
func (s *Store) Close() error {
	return s.db.Close()
}

// dsn builds the driver DSN: a plain file path (not a "file:" URI, which
// would need escaping for Windows paths) followed by the pragmas.
func dsn(path string) string {
	return path + "?" + pragmaQuery
}
