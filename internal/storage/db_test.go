package storage

// These tests live in the internal package (not storage_test) because the
// schema tests must write raw rows that bypass the repository, to prove the
// database itself rejects what the domain would never produce. Keeping them
// internal avoids exporting a DB() escape hatch to production code.

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// t0 is an arbitrary Unix timestamp (seconds) used as a base in raw rows.
const t0 = int64(1_797_400_800)

const (
	errUnique     = "UNIQUE constraint failed"
	errCheck      = "CHECK constraint failed"
	errForeignKey = "FOREIGN KEY constraint failed"
)

// openTemp opens a fresh store in a temporary directory, closed at cleanup.
func openTemp(t *testing.T) *Store {
	t.Helper()
	return openAt(t, filepath.Join(t.TempDir(), "apontador.db"))
}

func openAt(t *testing.T, path string) *Store {
	t.Helper()
	s, err := Open(context.Background(), path)
	if err != nil {
		t.Fatalf("Open(%q): %v", path, err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return s
}

func execSQL(t *testing.T, s *Store, query string, args ...any) error {
	t.Helper()
	_, err := s.db.ExecContext(context.Background(), query, args...)
	return err
}

func mustExec(t *testing.T, s *Store, query string, args ...any) sql.Result {
	t.Helper()
	res, err := s.db.ExecContext(context.Background(), query, args...)
	if err != nil {
		t.Fatalf("exec %q %v: %v", query, args, err)
	}
	return res
}

func queryInt(t *testing.T, s *Store, query string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := s.db.QueryRowContext(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	return n
}

func queryString(t *testing.T, s *Store, query string) string {
	t.Helper()
	var v string
	if err := s.db.QueryRowContext(context.Background(), query).Scan(&v); err != nil {
		t.Fatalf("query %q: %v", query, err)
	}
	return v
}

// assertFails checks that err is the constraint violation want.
func assertFails(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("statement succeeded, want %q", want)
	}
	if !strings.Contains(err.Error(), want) {
		t.Fatalf("error = %v, want %q", err, want)
	}
}

func assertOK(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("statement failed: %v", err)
	}
}

func insertCard(t *testing.T, s *Store, key string) {
	t.Helper()
	mustExec(t, s, `INSERT INTO cards (key, created_at) VALUES (?, ?)`, key, t0)
}

// insertTimer inserts a timer; finishedAt nil means NULL.
func insertTimer(s *Store, card, status string, finishedAt any) (int64, error) {
	res, err := s.db.ExecContext(context.Background(),
		`INSERT INTO timers (card_key, status, started_at, finished_at) VALUES (?, ?, ?, ?)`,
		card, status, t0, finishedAt)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func mustInsertTimer(t *testing.T, s *Store, card, status string, finishedAt any) int64 {
	t.Helper()
	id, err := insertTimer(s, card, status, finishedAt)
	if err != nil {
		t.Fatalf("insert timer %s %s: %v", card, status, err)
	}
	return id
}

// insertSegment inserts a segment; nil values mean NULL.
func insertSegment(s *Store, timerID int64, startedAt, endedAt, duration, reason any) error {
	_, err := s.db.ExecContext(context.Background(),
		`INSERT INTO segments (timer_id, started_at, ended_at, duration_seconds, end_reason) VALUES (?, ?, ?, ?, ?)`,
		timerID, startedAt, endedAt, duration, reason)
	return err
}

func TestOpen_CreatesDatabaseFileAndParentDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "AppData", "Apontador")
	path := filepath.Join(dir, "apontador.db")

	openAt(t, path)

	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		t.Fatalf("parent dir %q: %v, want a directory", dir, err)
	}
	if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
		t.Fatalf("database file %q: %v, want a regular file", path, err)
	}
}

func TestOpen_EnablesForeignKeysAndWAL(t *testing.T) {
	s := openTemp(t)

	if got := queryInt(t, s, `PRAGMA foreign_keys`); got != 1 {
		t.Errorf("foreign_keys = %d, want 1", got)
	}
	if got := queryString(t, s, `PRAGMA journal_mode`); got != "wal" {
		t.Errorf("journal_mode = %q, want wal", got)
	}
	if got := queryInt(t, s, `PRAGMA busy_timeout`); got != 5000 {
		t.Errorf("busy_timeout = %d, want 5000", got)
	}
	if got := queryInt(t, s, `PRAGMA synchronous`); got != 1 {
		t.Errorf("synchronous = %d, want 1 (NORMAL)", got)
	}
	if got := s.db.Stats().MaxOpenConnections; got != 1 {
		t.Errorf("MaxOpenConnections = %d, want 1", got)
	}
}

func TestOpen_FailsOnInvalidPath(t *testing.T) {
	notADir := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(notADir, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	garbage := filepath.Join(t.TempDir(), "garbage.db")
	if err := os.WriteFile(garbage, []byte(strings.Repeat("not a database ", 100)), 0o600); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		path string
	}{
		{name: "parent is a file", path: filepath.Join(notADir, "apontador.db")},
		{name: "path is a directory", path: t.TempDir()},
		{name: "file is not a database", path: garbage},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, err := Open(context.Background(), tt.path)
			if err == nil {
				_ = s.Close()
				t.Fatalf("Open(%q) succeeded, want an error", tt.path)
			}
			if s != nil {
				t.Fatalf("Open(%q) returned a store with the error", tt.path)
			}
		})
	}
}

// RN-02: at most one running or paused timer in the whole database.
func TestSchema_AllowsOnlyOneActiveTimer(t *testing.T) {
	s := openTemp(t)
	insertCard(t, s, "PROJ-1")
	insertCard(t, s, "PROJ-2")

	first := mustInsertTimer(t, s, "PROJ-1", "running", nil)

	_, err := insertTimer(s, "PROJ-2", "running", nil)
	assertFails(t, err, errUnique)
	_, err = insertTimer(s, "PROJ-2", "paused", nil)
	assertFails(t, err, errUnique)

	// Finished timers are not limited.
	mustInsertTimer(t, s, "PROJ-1", "finished", t0+60)
	mustInsertTimer(t, s, "PROJ-2", "finished", t0+120)

	// Once the active one is finished, a new one may start.
	mustExec(t, s, `UPDATE timers SET status = 'finished', finished_at = ? WHERE id = ?`, t0+180, first)
	mustInsertTimer(t, s, "PROJ-2", "paused", nil)

	if got := queryInt(t, s, `SELECT count(*) FROM timers WHERE status <> 'finished'`); got != 1 {
		t.Fatalf("active timers = %d, want 1", got)
	}
}

func TestSchema_AllowsOnlyOneOpenSegmentPerTimer(t *testing.T) {
	s := openTemp(t)
	insertCard(t, s, "PROJ-1")
	active := mustInsertTimer(t, s, "PROJ-1", "running", nil)
	other := mustInsertTimer(t, s, "PROJ-1", "finished", t0+600)

	assertOK(t, insertSegment(s, active, t0+100, nil, nil, nil))
	assertFails(t, insertSegment(s, active, t0+200, nil, nil, nil), errUnique)

	// Closed segments, and an open one in another timer, are fine.
	assertOK(t, insertSegment(s, active, t0, t0+50, 50, "pause"))
	assertOK(t, insertSegment(s, other, t0, nil, nil, nil))
}

// RN-06: a segment never ends before it starts; 0 s segments are valid.
func TestSchema_RejectsSegmentEndingBeforeStart(t *testing.T) {
	s := openTemp(t)
	insertCard(t, s, "PROJ-1")
	timer := mustInsertTimer(t, s, "PROJ-1", "paused", nil)

	assertFails(t, insertSegment(s, timer, t0, t0-10, -10, "pause"), errCheck)
	assertOK(t, insertSegment(s, timer, t0, t0, 0, "pause"))
}

func TestSchema_RejectsInconsistentDuration(t *testing.T) {
	s := openTemp(t)
	insertCard(t, s, "PROJ-1")
	timer := mustInsertTimer(t, s, "PROJ-1", "paused", nil)

	tests := []struct {
		name     string
		endedAt  any
		duration any
		reason   any
	}{
		{name: "duration differs from ended minus started", endedAt: t0 + 90, duration: 60, reason: "pause"},
		{name: "ended without duration", endedAt: t0 + 90, duration: nil, reason: "pause"},
		{name: "duration without ended", endedAt: nil, duration: 90, reason: nil},
		{name: "ended without reason", endedAt: t0 + 90, duration: 90, reason: nil},
		{name: "reason while open", endedAt: nil, duration: nil, reason: "pause"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertFails(t, insertSegment(s, timer, t0, tt.endedAt, tt.duration, tt.reason), errCheck)
		})
	}

	assertOK(t, insertSegment(s, timer, t0, t0+90, 90, "pause"))
}

func TestSchema_RejectsUnknownStatusAndReason(t *testing.T) {
	s := openTemp(t)
	insertCard(t, s, "PROJ-1")

	t.Run("timer status", func(t *testing.T) {
		_, err := insertTimer(s, "PROJ-1", "foo", nil)
		assertFails(t, err, errCheck)
	})
	t.Run("finished without finished_at", func(t *testing.T) {
		_, err := insertTimer(s, "PROJ-1", "finished", nil)
		assertFails(t, err, errCheck)
	})
	t.Run("running with finished_at", func(t *testing.T) {
		_, err := insertTimer(s, "PROJ-1", "running", t0+60)
		assertFails(t, err, errCheck)
	})

	timer := mustInsertTimer(t, s, "PROJ-1", "finished", t0+600)
	t.Run("segment end_reason", func(t *testing.T) {
		assertFails(t, insertSegment(s, timer, t0, t0+10, 10, "bar"), errCheck)
	})
	for i, reason := range []string{"pause", "idle", "finish", "switch", "recovery", "shutdown"} {
		t.Run("accepts "+reason, func(t *testing.T) {
			start := t0 + int64(i)*100
			assertOK(t, insertSegment(s, timer, start, start+10, 10, reason))
		})
	}
}

func TestSchema_EnforcesForeignKeys(t *testing.T) {
	s := openTemp(t)

	_, err := insertTimer(s, "NOPE-1", "running", nil)
	assertFails(t, err, errForeignKey)

	assertFails(t, insertSegment(s, 999, t0, nil, nil, nil), errForeignKey)

	// Deleting a timer deletes its segments.
	insertCard(t, s, "PROJ-1")
	timer := mustInsertTimer(t, s, "PROJ-1", "finished", t0+60)
	assertOK(t, insertSegment(s, timer, t0, t0+60, 60, "finish"))
	mustExec(t, s, `DELETE FROM timers WHERE id = ?`, timer)
	if got := queryInt(t, s, `SELECT count(*) FROM segments WHERE timer_id = ?`, timer); got != 0 {
		t.Fatalf("segments left after deleting their timer = %d, want 0", got)
	}
}
