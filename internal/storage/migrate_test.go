package storage

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
	"testing"
	"testing/fstest"
)

// rawDB opens a bare SQLite database, without the app migrations, so the
// migration runner can be tested with in-memory migration files.
func rawDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "raw.db"))
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func userVersion(t *testing.T, db *sql.DB) int64 {
	t.Helper()
	var v int64
	if err := db.QueryRowContext(context.Background(), `PRAGMA user_version`).Scan(&v); err != nil {
		t.Fatalf("PRAGMA user_version: %v", err)
	}
	return v
}

// logRows returns the values in the "log" table the fake migrations write.
func logRows(t *testing.T, db *sql.DB) []int64 {
	t.Helper()
	rows, err := db.QueryContext(context.Background(), `SELECT n FROM log ORDER BY rowid`)
	if err != nil {
		t.Fatalf("select log: %v", err)
	}
	defer rows.Close()
	var out []int64
	for rows.Next() {
		var n int64
		if err := rows.Scan(&n); err != nil {
			t.Fatalf("scan log: %v", err)
		}
		out = append(out, n)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
	return out
}

func schemaObjects(t *testing.T, s *Store) []string {
	t.Helper()
	rows, err := s.db.QueryContext(context.Background(),
		`SELECT type || ':' || name FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' ORDER BY 1`)
	if err != nil {
		t.Fatalf("select sqlite_master: %v", err)
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			t.Fatalf("scan sqlite_master: %v", err)
		}
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("rows: %v", err)
	}
	return out
}

func file(content string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte(content)}
}

func TestMigrate_AppliesSchemaAndSetsUserVersion(t *testing.T) {
	s := openTemp(t)

	want := []string{
		"index:ix_segments_period",
		"index:ix_timers_card",
		"index:ux_segments_one_open",
		"index:ux_timers_one_active",
		"table:app_state",
		"table:cards",
		"table:segments",
		"table:timers",
	}
	if got := schemaObjects(t, s); !slices.Equal(got, want) {
		t.Errorf("schema objects = %v, want %v", got, want)
	}
	if got := userVersion(t, s.db); got != 1 {
		t.Errorf("user_version = %d, want 1", got)
	}
}

func TestMigrate_IsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "apontador.db")

	first, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("first Open: %v", err)
	}
	insertCard(t, first, "PROJ-1")
	objects := schemaObjects(t, first)
	if err := first.Close(); err != nil {
		t.Fatalf("first Close: %v", err)
	}

	s := openAt(t, path)

	if got := schemaObjects(t, s); !slices.Equal(got, objects) {
		t.Errorf("schema objects after reopening = %v, want %v", got, objects)
	}
	if got := userVersion(t, s.db); got != 1 {
		t.Errorf("user_version = %d, want 1", got)
	}
	if got := queryInt(t, s, `SELECT count(*) FROM cards`); got != 1 {
		t.Errorf("cards = %d, want the 1 inserted before reopening", got)
	}
	// Running the migrations again on an up-to-date database is a no-op.
	if err := migrate(context.Background(), s.db); err != nil {
		t.Fatalf("migrate on an up-to-date database: %v", err)
	}
	if got := userVersion(t, s.db); got != 1 {
		t.Errorf("user_version after migrating again = %d, want 1", got)
	}
}

func TestMigrate_AppliesPendingInNumericOrder(t *testing.T) {
	db := rawDB(t)
	// Lexical order would run 10 before 2.
	fsys := fstest.MapFS{
		"10_c.sql":  file(`INSERT INTO log VALUES (10);`),
		"2_b.sql":   file(`INSERT INTO log VALUES (2);`),
		"1_a.sql":   file(`CREATE TABLE log (n INTEGER); INSERT INTO log VALUES (1);`),
		"README.md": file(`not a migration`),
	}

	if err := applyMigrations(context.Background(), db, fsys); err != nil {
		t.Fatalf("applyMigrations: %v", err)
	}

	if got, want := logRows(t, db), []int64{1, 2, 10}; !slices.Equal(got, want) {
		t.Errorf("applied order = %v, want %v", got, want)
	}
	if got := userVersion(t, db); got != 10 {
		t.Errorf("user_version = %d, want 10", got)
	}
}

func TestMigrate_SkipsAppliedMigrations(t *testing.T) {
	db := rawDB(t)
	v1 := fstest.MapFS{
		"0001_a.sql": file(`CREATE TABLE log (n INTEGER); INSERT INTO log VALUES (1);`),
		"0002_b.sql": file(`INSERT INTO log VALUES (2);`),
	}
	if err := applyMigrations(context.Background(), db, v1); err != nil {
		t.Fatalf("first applyMigrations: %v", err)
	}

	v2 := fstest.MapFS{
		"0001_a.sql": v1["0001_a.sql"],
		"0002_b.sql": v1["0002_b.sql"],
		"0003_c.sql": file(`INSERT INTO log VALUES (3);`),
	}
	if err := applyMigrations(context.Background(), db, v2); err != nil {
		t.Fatalf("second applyMigrations: %v", err)
	}

	if got, want := logRows(t, db), []int64{1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("log = %v, want %v (each migration applied once)", got, want)
	}
	if got := userVersion(t, db); got != 3 {
		t.Errorf("user_version = %d, want 3", got)
	}
}

func TestMigrate_FailedMigrationRollsBack(t *testing.T) {
	db := rawDB(t)
	fsys := fstest.MapFS{
		"0001_a.sql": file(`CREATE TABLE log (n INTEGER);`),
		"0002_b.sql": file(`INSERT INTO log VALUES (2); CREATE TABLE half (x INTEGER); INSERT INTO missing VALUES (1);`),
	}

	if err := applyMigrations(context.Background(), db, fsys); err == nil {
		t.Fatalf("applyMigrations succeeded, want the error of migration 0002")
	}

	if got := userVersion(t, db); got != 1 {
		t.Errorf("user_version = %d, want 1 (0002 rolled back)", got)
	}
	if got := logRows(t, db); len(got) != 0 {
		t.Errorf("log = %v, want no rows from the failed migration", got)
	}
	var n int
	if err := db.QueryRowContext(context.Background(), `SELECT count(*) FROM sqlite_master WHERE name = 'half'`).Scan(&n); err != nil || n != 0 {
		t.Errorf("table from the failed migration exists (count %d, err %v), want it rolled back", n, err)
	}
}

func TestMigrate_RejectsInvalidFileNames(t *testing.T) {
	tests := []struct {
		name string
		fsys fstest.MapFS
	}{
		{name: "no numeric prefix", fsys: fstest.MapFS{"initial.sql": file(`SELECT 1;`)}},
		{name: "non-numeric prefix", fsys: fstest.MapFS{"abc_initial.sql": file(`SELECT 1;`)}},
		{name: "version zero", fsys: fstest.MapFS{"0000_initial.sql": file(`SELECT 1;`)}},
		{name: "duplicate version", fsys: fstest.MapFS{"0001_a.sql": file(`SELECT 1;`), "1_b.sql": file(`SELECT 1;`)}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := rawDB(t)

			if err := applyMigrations(context.Background(), db, tt.fsys); err == nil {
				t.Fatalf("applyMigrations succeeded, want an error for %v", tt.name)
			}
			if got := userVersion(t, db); got != 0 {
				t.Errorf("user_version = %d, want 0 (nothing applied)", got)
			}
		})
	}
}

// An older app must not write to a database migrated by a newer one.
func TestMigrate_RejectsDatabaseNewerThanMigrations(t *testing.T) {
	path := filepath.Join(t.TempDir(), "apontador.db")
	s, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	mustExec(t, s, `PRAGMA user_version = 99`)
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	reopened, err := Open(context.Background(), path)

	if !errors.Is(err, ErrSchemaTooNew) {
		if reopened != nil {
			_ = reopened.Close()
		}
		t.Fatalf("Open of a newer database: error = %v, want ErrSchemaTooNew", err)
	}
}
