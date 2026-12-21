package storage_test

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"time"

	"apontador/internal/clock"
	"apontador/internal/domain"
	"apontador/internal/storage"
	"apontador/internal/tracker"
)

// at returns a second-aligned UTC instant on 2026-12-16.
func at(hour, minute, second int) time.Time {
	return time.Date(2026, time.December, 16, hour, minute, second, 0, time.UTC)
}

// day returns a UTC instant on the given day of December 2026.
func day(d, hour, minute int) time.Time {
	return time.Date(2026, time.December, d, hour, minute, 0, 0, time.UTC)
}

// openStore opens a store in a temporary file and returns it with its path.
func openStore(t *testing.T) (*storage.Store, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "apontador.db")
	s, err := storage.Open(context.Background(), path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() {
		if err := s.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	})
	return s, path
}

// rawDB opens a second connection to the same file, to read raw columns.
func rawDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("sql.Open: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func rawInt(t *testing.T, db *sql.DB, query string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := db.QueryRowContext(context.Background(), query, args...).Scan(&n); err != nil {
		t.Fatalf("query %q %v: %v", query, args, err)
	}
	return n
}

func mustEnsureCard(t *testing.T, s *storage.Store, key domain.CardKey, when time.Time) {
	t.Helper()
	if err := s.EnsureCard(context.Background(), key, when); err != nil {
		t.Fatalf("EnsureCard(%s): %v", key, err)
	}
}

func mustCreate(t *testing.T, s *storage.Store, tm *domain.Timer) {
	t.Helper()
	if err := s.CreateTimer(context.Background(), tm); err != nil {
		t.Fatalf("CreateTimer(%s): %v", tm.CardKey, err)
	}
}

func mustSave(t *testing.T, s *storage.Store, tm *domain.Timer) {
	t.Helper()
	if err := s.SaveTimer(context.Background(), tm); err != nil {
		t.Fatalf("SaveTimer(%d): %v", tm.ID, err)
	}
}

func mustActive(t *testing.T, s *storage.Store) *domain.Timer {
	t.Helper()
	tm, err := s.ActiveTimer(context.Background())
	if err != nil {
		t.Fatalf("ActiveTimer: %v", err)
	}
	return tm
}

// startTimer ensures the card and creates a running timer for it.
func startTimer(t *testing.T, s *storage.Store, key domain.CardKey, when time.Time) *domain.Timer {
	t.Helper()
	mustEnsureCard(t, s, key, when)
	tm := domain.StartTimer(key, when)
	mustCreate(t, s, tm)
	return tm
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func segmentsEqual(a, b domain.Segment) bool {
	return a.ID == b.ID && a.StartedAt.Equal(b.StartedAt) && a.EndedAt.Equal(b.EndedAt) && a.EndReason == b.EndReason
}

func assertTimersEqual(t *testing.T, got, want *domain.Timer) {
	t.Helper()
	if got == nil || want == nil {
		t.Fatalf("timer = %+v, want %+v", got, want)
	}
	equal := got.ID == want.ID &&
		got.CardKey == want.CardKey &&
		got.Status == want.Status &&
		got.StartedAt.Equal(want.StartedAt) &&
		got.FinishedAt.Equal(want.FinishedAt) &&
		len(got.Segments) == len(want.Segments)
	for i := 0; equal && i < len(got.Segments); i++ {
		equal = segmentsEqual(got.Segments[i], want.Segments[i])
	}
	if !equal {
		t.Fatalf("timer mismatch:\ngot:  %+v\nwant: %+v", *got, *want)
	}
}

// rawTimer reads a timer straight from the tables, independently of the
// repository, so finished timers (which ActiveTimer ignores) can be checked.
func rawTimer(t *testing.T, db *sql.DB, id int64) *domain.Timer {
	t.Helper()
	ctx := context.Background()
	var (
		key, status     string
		started         int64
		finished        sql.NullInt64
		fromUnix        = func(n int64) time.Time { return time.Unix(n, 0).UTC() }
		tm              domain.Timer
		segID, segStart int64
		segEnd          sql.NullInt64
		reason          sql.NullString
	)
	err := db.QueryRowContext(ctx, `SELECT card_key, status, started_at, finished_at FROM timers WHERE id = ?`, id).
		Scan(&key, &status, &started, &finished)
	if err != nil {
		t.Fatalf("raw timer %d: %v", id, err)
	}
	tm = domain.Timer{ID: id, CardKey: domain.CardKey(key), Status: domain.TimerStatus(status), StartedAt: fromUnix(started)}
	if finished.Valid {
		tm.FinishedAt = fromUnix(finished.Int64)
	}
	rows, err := db.QueryContext(ctx, `SELECT id, started_at, ended_at, end_reason FROM segments WHERE timer_id = ? ORDER BY started_at, id`, id)
	if err != nil {
		t.Fatalf("raw segments of %d: %v", id, err)
	}
	defer rows.Close()
	for rows.Next() {
		if err := rows.Scan(&segID, &segStart, &segEnd, &reason); err != nil {
			t.Fatalf("scan raw segment: %v", err)
		}
		seg := domain.Segment{ID: segID, StartedAt: fromUnix(segStart), EndReason: domain.EndReason(reason.String)}
		if segEnd.Valid {
			seg.EndedAt = fromUnix(segEnd.Int64)
		}
		tm.Segments = append(tm.Segments, seg)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("raw segments rows: %v", err)
	}
	return &tm
}

func TestStore_ImplementsTrackerRepository(t *testing.T) {
	var _ tracker.Repository = (*storage.Store)(nil)

	s, _ := openStore(t)
	var repo tracker.Repository = s
	if tm, err := repo.ActiveTimer(context.Background()); err != nil || tm != nil {
		t.Fatalf("ActiveTimer through the interface = %v, %v; want nil, nil", tm, err)
	}
}

func TestStore_EnsureCard_IsIdempotent(t *testing.T) {
	s, path := openStore(t)

	mustEnsureCard(t, s, "PROJ-1", at(10, 0, 0))
	mustEnsureCard(t, s, "PROJ-1", at(11, 0, 0))

	db := rawDB(t, path)
	if n := rawInt(t, db, `SELECT count(*) FROM cards WHERE key = 'PROJ-1'`); n != 1 {
		t.Fatalf("cards rows = %d, want 1", n)
	}
	// The second call keeps the original row.
	if got := rawInt(t, db, `SELECT created_at FROM cards WHERE key = 'PROJ-1'`); got != at(10, 0, 0).Unix() {
		t.Fatalf("created_at = %d, want the first call's %d", got, at(10, 0, 0).Unix())
	}
}

func TestStore_CreateTimer_AssignsIDs(t *testing.T) {
	s, _ := openStore(t)
	mustEnsureCard(t, s, "PROJ-1", at(10, 0, 0))

	first := domain.StartTimer("PROJ-1", at(10, 0, 0))
	mustCreate(t, s, first)

	if first.ID <= 0 || first.Segments[0].ID <= 0 {
		t.Fatalf("IDs after CreateTimer: timer %d, segment %d; want both > 0", first.ID, first.Segments[0].ID)
	}

	// A timer created with several segments gets one ID per segment.
	check(t, first.Pause(at(10, 10, 0), domain.EndPause))
	check(t, first.Finish(at(10, 10, 0), domain.EndFinish))
	mustSave(t, s, first)
	second := domain.StartTimer("PROJ-1", at(11, 0, 0))
	check(t, second.Pause(at(11, 5, 0), domain.EndPause))
	check(t, second.Resume(at(11, 10, 0)))
	mustCreate(t, s, second)

	if second.ID <= 0 || second.ID == first.ID {
		t.Fatalf("second timer ID = %d, want > 0 and different from %d", second.ID, first.ID)
	}
	ids := map[int64]bool{first.Segments[0].ID: true}
	for _, seg := range second.Segments {
		if seg.ID <= 0 || ids[seg.ID] {
			t.Fatalf("segment IDs = %+v, want unique and > 0", second.Segments)
		}
		ids[seg.ID] = true
	}
	assertTimersEqual(t, mustActive(t, s), second)
}

// CreateTimer is all or nothing, and does not touch the struct on error.
func TestStore_CreateTimer_IsAtomic(t *testing.T) {
	s, path := openStore(t)
	tm := domain.StartTimer("NOPE-1", at(10, 0, 0)) // card never ensured

	if err := s.CreateTimer(context.Background(), tm); err == nil {
		t.Fatalf("CreateTimer for a missing card succeeded, want a foreign key error")
	}

	if tm.ID != 0 || tm.Segments[0].ID != 0 {
		t.Errorf("IDs after a failed CreateTimer: timer %d, segment %d; want 0", tm.ID, tm.Segments[0].ID)
	}
	db := rawDB(t, path)
	if n := rawInt(t, db, `SELECT count(*) FROM timers`) + rawInt(t, db, `SELECT count(*) FROM segments`); n != 0 {
		t.Errorf("rows after a failed CreateTimer = %d, want 0", n)
	}
}

func TestStore_ActiveTimer_NoneReturnsNil(t *testing.T) {
	s, _ := openStore(t)

	if tm := mustActive(t, s); tm != nil {
		t.Fatalf("ActiveTimer on an empty database = %+v, want nil", tm)
	}

	for _, key := range []domain.CardKey{"PROJ-1", "PROJ-2"} {
		tm := startTimer(t, s, key, at(10, 0, 0))
		check(t, tm.Finish(at(10, 30, 0), domain.EndFinish))
		mustSave(t, s, tm)
	}

	if tm := mustActive(t, s); tm != nil {
		t.Fatalf("ActiveTimer with only finished timers = %+v, want nil", tm)
	}
}

func TestStore_ActiveTimer_LoadsSegmentsInOrder(t *testing.T) {
	s, _ := openStore(t)
	tm := startTimer(t, s, "PROJ-1", at(10, 0, 0))
	steps := []func() error{
		func() error { return tm.Pause(at(10, 10, 0), domain.EndPause) },
		func() error { return tm.Resume(at(10, 20, 0)) },
		func() error { return tm.Pause(at(10, 30, 0), domain.EndIdle) },
		func() error { return tm.Resume(at(10, 40, 0)) },
	}
	for _, step := range steps {
		check(t, step())
		mustSave(t, s, tm)
	}

	got := mustActive(t, s)

	if len(got.Segments) != 3 {
		t.Fatalf("segments = %+v, want 3", got.Segments)
	}
	want := []domain.Segment{
		{StartedAt: at(10, 0, 0), EndedAt: at(10, 10, 0), EndReason: domain.EndPause},
		{StartedAt: at(10, 20, 0), EndedAt: at(10, 30, 0), EndReason: domain.EndIdle},
		{StartedAt: at(10, 40, 0)},
	}
	for i, w := range want {
		w.ID = tm.Segments[i].ID
		if !segmentsEqual(got.Segments[i], w) {
			t.Errorf("segment %d = %+v, want %+v", i, got.Segments[i], w)
		}
	}
	assertTimersEqual(t, got, tm)
	if got.ElapsedSeconds(at(10, 45, 0)) != 1500 {
		t.Errorf("ElapsedSeconds of the loaded timer = %d, want 1500", got.ElapsedSeconds(at(10, 45, 0)))
	}
}

func TestStore_SaveTimer_PersistsPauseResumeFinish(t *testing.T) {
	s, path := openStore(t)
	db := rawDB(t, path)
	tm := startTimer(t, s, "PROJ-1", at(10, 0, 0))
	assertTimersEqual(t, mustActive(t, s), tm)

	check(t, tm.Pause(at(10, 15, 0), domain.EndPause))
	mustSave(t, s, tm)
	assertTimersEqual(t, mustActive(t, s), tm)

	check(t, tm.Resume(at(10, 20, 0)))
	mustSave(t, s, tm)
	if tm.Segments[1].ID <= 0 {
		t.Fatalf("new segment ID after SaveTimer = %d, want > 0", tm.Segments[1].ID)
	}
	assertTimersEqual(t, mustActive(t, s), tm)

	check(t, tm.Finish(at(10, 50, 0), domain.EndFinish))
	mustSave(t, s, tm)
	if active := mustActive(t, s); active != nil {
		t.Fatalf("ActiveTimer after finishing = %+v, want nil", active)
	}
	assertTimersEqual(t, rawTimer(t, db, tm.ID), tm)
}

// RN-06: duration_seconds = ended_at − started_at, in whole seconds.
func TestStore_SaveTimer_StoresDurationInSeconds(t *testing.T) {
	s, path := openStore(t)
	tm := startTimer(t, s, "PROJ-1", at(10, 0, 0))

	check(t, tm.Pause(at(10, 2, 5), domain.EndPause))
	mustSave(t, s, tm)

	got := rawInt(t, rawDB(t, path), `SELECT duration_seconds FROM segments WHERE id = ?`, tm.Segments[0].ID)
	if got != 125 {
		t.Fatalf("duration_seconds = %d, want 125", got)
	}
}

func TestStore_SaveTimer_IsAtomic(t *testing.T) {
	s, path := openStore(t)
	tm := startTimer(t, s, "PROJ-1", at(10, 0, 0))
	check(t, tm.Pause(at(10, 10, 0), domain.EndPause))
	mustSave(t, s, tm)
	before := mustActive(t, s)

	// The domain never produces this; build it by hand: the status change is
	// valid, but the new segment ends before it starts.
	bad := mustActive(t, s)
	bad.Status = domain.StatusFinished
	bad.FinishedAt = at(10, 20, 0)
	bad.Segments = append(bad.Segments, domain.Segment{
		StartedAt: at(10, 15, 0),
		EndedAt:   at(10, 12, 0),
		EndReason: domain.EndFinish,
	})

	if err := s.SaveTimer(context.Background(), bad); err == nil {
		t.Fatalf("SaveTimer with a segment ending before it starts succeeded, want an error")
	}

	assertTimersEqual(t, mustActive(t, s), before)
	if n := rawInt(t, rawDB(t, path), `SELECT count(*) FROM segments`); n != 1 {
		t.Errorf("segments rows = %d, want 1", n)
	}
	if id := bad.Segments[1].ID; id != 0 {
		t.Errorf("new segment ID after a failed SaveTimer = %d, want 0", id)
	}
}

func TestStore_SaveTimer_UnknownTimerReturnsErrNotFound(t *testing.T) {
	s, _ := openStore(t)
	mustEnsureCard(t, s, "PROJ-1", at(10, 0, 0))
	tm := domain.StartTimer("PROJ-1", at(10, 0, 0))
	tm.ID = 42

	err := s.SaveTimer(context.Background(), tm)

	if !errors.Is(err, storage.ErrNotFound) {
		t.Fatalf("SaveTimer of an unknown timer: error = %v, want ErrNotFound", err)
	}
	if tm.Segments[0].ID != 0 {
		t.Errorf("segment ID after a failed SaveTimer = %d, want 0", tm.Segments[0].ID)
	}
}

func TestStore_SegmentsOverlapping_FiltersByPeriodAndIncludesOpen(t *testing.T) {
	s, _ := openStore(t)
	p := domain.Today(at(12, 0, 0), time.UTC) // [16 00:00, 17 00:00)

	finished := func(key domain.CardKey, start, end time.Time) {
		t.Helper()
		tm := startTimer(t, s, key, start)
		check(t, tm.Finish(end, domain.EndFinish))
		mustSave(t, s, tm)
	}
	finished("BEFORE-1", day(15, 9, 0), day(15, 10, 0))
	finished("ATFROM-1", day(15, 22, 0), day(16, 0, 0)) // ends exactly at From
	finished("CROSSA-1", day(15, 23, 0), day(16, 1, 0))
	finished("INSIDE-1", day(16, 9, 0), day(16, 10, 0))
	finished("CROSSB-1", day(16, 23, 0), day(17, 1, 0))
	finished("ATTO-1", day(17, 0, 0), day(17, 2, 0)) // starts exactly at To
	finished("AFTER-1", day(18, 9, 0), day(18, 10, 0))
	startTimer(t, s, "OPEN-1", day(16, 12, 0))

	refs, err := s.SegmentsOverlapping(context.Background(), p)
	if err != nil {
		t.Fatalf("SegmentsOverlapping: %v", err)
	}

	want := []domain.SegmentRef{
		{CardKey: "CROSSA-1", StartedAt: day(15, 23, 0), EndedAt: day(16, 1, 0)},
		{CardKey: "INSIDE-1", StartedAt: day(16, 9, 0), EndedAt: day(16, 10, 0)},
		{CardKey: "OPEN-1", StartedAt: day(16, 12, 0)},
		{CardKey: "CROSSB-1", StartedAt: day(16, 23, 0), EndedAt: day(17, 1, 0)},
	}
	if len(refs) != len(want) {
		t.Fatalf("refs = %+v, want %+v", refs, want)
	}
	for i, w := range want {
		r := refs[i]
		if r.CardKey != w.CardKey || !r.StartedAt.Equal(w.StartedAt) || !r.EndedAt.Equal(w.EndedAt) {
			t.Errorf("ref %d = %+v, want %+v", i, r, w)
		}
	}
}

// finishedTimer stores a timer for key that runs from start until end, when
// it is finished.
func finishedTimer(t *testing.T, s *storage.Store, key domain.CardKey, start, end time.Time) *domain.Timer {
	t.Helper()
	tm := startTimer(t, s, key, start)
	check(t, tm.Finish(end, domain.EndFinish))
	mustSave(t, s, tm)
	return tm
}

func mustFinishedTimers(t *testing.T, s *storage.Store, limit int) []domain.FinishedTimer {
	t.Helper()
	got, err := s.FinishedTimers(context.Background(), limit)
	if err != nil {
		t.Fatalf("FinishedTimers(%d): %v", limit, err)
	}
	if got == nil {
		t.Fatalf("FinishedTimers(%d) = nil, want a non-nil slice", limit)
	}
	return got
}

// recent is the FinishedTimer expected for tm, finished with the given total.
func recent(tm *domain.Timer, seconds int64) domain.FinishedTimer {
	return domain.FinishedTimer{TimerID: tm.ID, CardKey: tm.CardKey, FinishedAt: tm.FinishedAt, Seconds: seconds}
}

func assertFinishedTimers(t *testing.T, got, want []domain.FinishedTimer) {
	t.Helper()
	equal := len(got) == len(want)
	for i := 0; equal && i < len(want); i++ {
		g, w := got[i], want[i]
		equal = g.TimerID == w.TimerID && g.CardKey == w.CardKey && g.FinishedAt.Equal(w.FinishedAt) && g.Seconds == w.Seconds
	}
	if !equal {
		t.Fatalf("FinishedTimers =\n  %+v\nwant\n  %+v", got, want)
	}
	// ADR-0003: instants read from the database are in UTC.
	for _, g := range got {
		if g.FinishedAt.Location() != time.UTC {
			t.Errorf("timer %d: FinishedAt location = %v, want UTC", g.TimerID, g.FinishedAt.Location())
		}
	}
}

func TestStore_FinishedTimers_ReturnsMostRecentFirst(t *testing.T) {
	s, _ := openStore(t)
	brt := time.FixedZone("BRT", -3*60*60)
	// Created out of chronological order, so the IDs do not follow finished_at.
	a := finishedTimer(t, s, "AAA-1", day(16, 9, 0), day(16, 10, 0))
	b := finishedTimer(t, s, "BBB-2", day(15, 9, 0), day(15, 9, 45))
	c := finishedTimer(t, s, "CCC-3", day(16, 14, 0), time.Date(2026, time.December, 16, 12, 20, 0, 0, brt)) // 15:20 UTC

	got := mustFinishedTimers(t, s, 10)

	assertFinishedTimers(t, got, []domain.FinishedTimer{
		recent(c, 4800),
		recent(a, 3600),
		recent(b, 2700),
	})
}

func TestStore_FinishedTimers_TiesOrderedByIDDesc(t *testing.T) {
	s, _ := openStore(t)
	first := finishedTimer(t, s, "AAA-1", day(16, 9, 0), day(16, 10, 0))
	second := finishedTimer(t, s, "BBB-2", day(16, 9, 30), day(16, 10, 0))

	got := mustFinishedTimers(t, s, 10)

	assertFinishedTimers(t, got, []domain.FinishedTimer{recent(second, 1800), recent(first, 3600)})
}

func TestStore_FinishedTimers_SumsSegmentDurations(t *testing.T) {
	s, _ := openStore(t)
	tm := startTimer(t, s, "PROJ-1", day(16, 9, 0))
	check(t, tm.Pause(day(16, 9, 20), domain.EndPause)) // 1200
	mustSave(t, s, tm)
	check(t, tm.Resume(day(16, 9, 30)))
	mustSave(t, s, tm)
	check(t, tm.Finish(day(16, 10, 15), domain.EndFinish)) // 2700
	mustSave(t, s, tm)

	got := mustFinishedTimers(t, s, 10)

	assertFinishedTimers(t, got, []domain.FinishedTimer{recent(tm, 3900)})
}

func TestStore_FinishedTimers_SkipsActiveAndZeroTimers(t *testing.T) {
	s, _ := openStore(t)
	finishedTimer(t, s, "ZERO-1", day(16, 8, 0), day(16, 8, 0)) // one segment of 0 s
	shown := finishedTimer(t, s, "SHOWN-1", day(16, 9, 0), day(16, 9, 10))
	// Paused with 10 min in a closed segment, but not finished.
	active := startTimer(t, s, "ACTIVE-1", day(16, 10, 0))
	check(t, active.Pause(day(16, 10, 10), domain.EndPause))
	mustSave(t, s, active)

	got := mustFinishedTimers(t, s, 10)

	assertFinishedTimers(t, got, []domain.FinishedTimer{recent(shown, 600)})
}

func TestStore_FinishedTimers_RespectsLimit(t *testing.T) {
	s, _ := openStore(t)
	var timers []*domain.Timer // oldest first, 10 min each
	for i := range 5 {
		start := day(16, 9+i, 0)
		timers = append(timers, finishedTimer(t, s, domain.CardKey("PROJ-"+strconv.Itoa(i+1)), start, start.Add(10*time.Minute)))
	}
	newestFirst := func(n int) []domain.FinishedTimer {
		out := []domain.FinishedTimer{}
		for i := len(timers) - 1; i >= 0 && len(out) < n; i-- {
			out = append(out, recent(timers[i], 600))
		}
		return out
	}

	tests := []struct {
		name  string
		limit int
		want  []domain.FinishedTimer
	}{
		{name: "limit below the count keeps the most recent", limit: 3, want: newestFirst(3)},
		{name: "limit of one", limit: 1, want: newestFirst(1)},
		{name: "limit above the count returns all", limit: 50, want: newestFirst(5)},
		{name: "zero limit returns none", limit: 0, want: []domain.FinishedTimer{}},
		{name: "negative limit returns none", limit: -1, want: []domain.FinishedTimer{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := mustFinishedTimers(t, s, tt.limit)

			assertFinishedTimers(t, got, tt.want)
		})
	}
}

// The new read use cases work end to end over the real database.
func TestStore_RecentTimersAndDailySummaryThroughService(t *testing.T) {
	s, _ := openStore(t)
	clk := clock.NewFake(day(15, 23, 30))
	svc := tracker.NewService(s, clk, discardNotifier{})
	ctx := context.Background()

	_, err := svc.Start(ctx, "PROJ-1")
	check(t, err)
	clk.Set(day(16, 0, 30))
	_, err = svc.Start(ctx, "PROJ-2") // RN-03: finishes PROJ-1 after 1 h across midnight
	check(t, err)
	clk.Set(day(16, 0, 40))

	timers, err := svc.RecentTimers(ctx, 10)
	check(t, err)
	if len(timers) != 1 || timers[0].CardKey != "PROJ-1" || timers[0].Seconds != 3600 || !timers[0].FinishedAt.Equal(day(16, 0, 30)) {
		t.Fatalf("RecentTimers = %+v, want only PROJ-1 with 3600 s finished at %v", timers, day(16, 0, 30))
	}

	p, err := domain.DayRange(day(15, 0, 0), day(16, 0, 0), time.UTC)
	check(t, err)
	days, err := svc.DailySummary(ctx, p, time.UTC)
	check(t, err)
	want := []domain.DayTotal{
		{Day: domain.Today(day(16, 12, 0), time.UTC), TotalSeconds: 2400, Cards: []domain.CardTotal{{CardKey: "PROJ-1", Seconds: 1800}, {CardKey: "PROJ-2", Seconds: 600}}},
		{Day: domain.Today(day(15, 12, 0), time.UTC), TotalSeconds: 1800, Cards: []domain.CardTotal{{CardKey: "PROJ-1", Seconds: 1800}}},
	}
	if len(days) != len(want) {
		t.Fatalf("DailySummary = %+v, want %+v", days, want)
	}
	for i, w := range want {
		d := days[i]
		if !d.Day.From.Equal(w.Day.From) || !d.Day.To.Equal(w.Day.To) || d.TotalSeconds != w.TotalSeconds || !slices.Equal(d.Cards, w.Cards) {
			t.Errorf("day %d = %+v, want %+v", i, d, w)
		}
	}
}

func TestStore_Heartbeat_RoundTrip(t *testing.T) {
	s, path := openStore(t)
	ctx := context.Background()

	got, ok, err := s.Heartbeat(ctx)
	if err != nil || ok || !got.IsZero() {
		t.Fatalf("Heartbeat on an empty database = %v, %v, %v; want zero, false, nil", got, ok, err)
	}

	for _, when := range []time.Time{at(10, 0, 30), at(10, 1, 0)} {
		check(t, s.SetHeartbeat(ctx, when))

		got, ok, err := s.Heartbeat(ctx)
		if err != nil || !ok || !got.Equal(when) {
			t.Fatalf("Heartbeat after SetHeartbeat(%v) = %v, %v, %v; want %v, true, nil", when, got, ok, err, when)
		}
	}

	var value string
	if err := rawDB(t, path).QueryRowContext(ctx, `SELECT value FROM app_state WHERE key = 'heartbeat_at'`).Scan(&value); err != nil {
		t.Fatalf("raw heartbeat: %v", err)
	}
	if want := strconv.FormatInt(at(10, 1, 0).Unix(), 10); value != want {
		t.Fatalf("raw heartbeat value = %q, want %q (Unix seconds)", value, want)
	}
}

// ADR-0003: instants are stored as Unix seconds UTC, whatever their zone.
func TestStore_TimesAreStoredAsUTCUnixSeconds(t *testing.T) {
	s, path := openStore(t)
	brt := time.FixedZone("BRT", -3*60*60)
	start := time.Date(2026, time.December, 16, 7, 0, 0, 0, brt) // 10:00 UTC
	pause := time.Date(2026, time.December, 16, 7, 30, 0, 0, brt)

	tm := startTimer(t, s, "PROJ-1", start)
	check(t, tm.Pause(pause, domain.EndPause))
	mustSave(t, s, tm)
	check(t, s.SetHeartbeat(context.Background(), pause))

	db := rawDB(t, path)
	raw := map[string]int64{
		"cards.created_at":    rawInt(t, db, `SELECT created_at FROM cards`),
		"timers.started_at":   rawInt(t, db, `SELECT started_at FROM timers`),
		"segments.started_at": rawInt(t, db, `SELECT started_at FROM segments`),
		"segments.ended_at":   rawInt(t, db, `SELECT ended_at FROM segments`),
		"heartbeat":           rawInt(t, db, `SELECT CAST(value AS INTEGER) FROM app_state WHERE key = 'heartbeat_at'`),
	}
	want := map[string]int64{
		"cards.created_at":    at(10, 0, 0).Unix(),
		"timers.started_at":   at(10, 0, 0).Unix(),
		"segments.started_at": at(10, 0, 0).Unix(),
		"segments.ended_at":   at(10, 30, 0).Unix(),
		"heartbeat":           at(10, 30, 0).Unix(),
	}
	for col, w := range want {
		if raw[col] != w {
			t.Errorf("%s = %d, want %d", col, raw[col], w)
		}
	}

	loaded := mustActive(t, s)
	if !loaded.StartedAt.Equal(start) || !loaded.Segments[0].EndedAt.Equal(pause) {
		t.Errorf("loaded instants = %v / %v, want %v / %v", loaded.StartedAt, loaded.Segments[0].EndedAt, start, pause)
	}
	if loaded.StartedAt.Location() != time.UTC {
		t.Errorf("loaded location = %v, want UTC", loaded.StartedAt.Location())
	}
}

func TestStore_Heartbeat_InvalidStoredValueIsAnError(t *testing.T) {
	s, path := openStore(t)
	if _, err := rawDB(t, path).ExecContext(context.Background(),
		`INSERT INTO app_state (key, value) VALUES ('heartbeat_at', 'yesterday')`); err != nil {
		t.Fatalf("raw insert: %v", err)
	}

	if _, ok, err := s.Heartbeat(context.Background()); err == nil || ok {
		t.Fatalf("Heartbeat with a corrupt value = %v, %v; want false and an error", ok, err)
	}
}

// Every method reports database errors instead of panicking or hiding them.
func TestStore_MethodsFailAfterClose(t *testing.T) {
	s, _ := openStore(t)
	tm := startTimer(t, s, "PROJ-1", at(10, 0, 0))
	check(t, s.Close())
	ctx := context.Background()

	calls := map[string]func() error{
		"EnsureCard": func() error { return s.EnsureCard(ctx, "PROJ-2", at(10, 0, 0)) },
		"ActiveTimer": func() error {
			_, err := s.ActiveTimer(ctx)
			return err
		},
		"CreateTimer": func() error { return s.CreateTimer(ctx, domain.StartTimer("PROJ-1", at(11, 0, 0))) },
		"SaveTimer":   func() error { return s.SaveTimer(ctx, tm) },
		"SegmentsOverlapping": func() error {
			_, err := s.SegmentsOverlapping(ctx, domain.AllTime())
			return err
		},
		"FinishedTimers": func() error {
			_, err := s.FinishedTimers(ctx, 10)
			return err
		},
		"Heartbeat": func() error {
			_, _, err := s.Heartbeat(ctx)
			return err
		},
		"SetHeartbeat": func() error { return s.SetHeartbeat(ctx, at(10, 0, 0)) },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			if err := call(); err == nil {
				t.Fatalf("%s on a closed store succeeded, want an error", name)
			}
		})
	}
}

type discardNotifier struct{}

func (discardNotifier) TimerChanged(tracker.Snapshot) {}
func (discardNotifier) IdlePaused(tracker.IdlePause)  {}

// The tracker use cases work end to end over the real database.
func TestStore_WorksWithTrackerService(t *testing.T) {
	s, _ := openStore(t)
	clk := clock.NewFake(at(10, 0, 0))
	svc := tracker.NewService(s, clk, discardNotifier{})
	ctx := context.Background()

	_, err := svc.Start(ctx, "proj-1")
	check(t, err)
	clk.Set(at(10, 20, 0))
	_, err = svc.Pause(ctx)
	check(t, err)
	clk.Set(at(10, 30, 0))
	_, err = svc.Start(ctx, "PROJ-2") // RN-03: finishes PROJ-1
	check(t, err)
	clk.Set(at(10, 40, 0))

	active, err := svc.Active(ctx)
	check(t, err)
	if active.CardKey != "PROJ-2" || active.Status != domain.StatusRunning || active.ElapsedSeconds != 600 {
		t.Fatalf("Active = %+v, want PROJ-2 running for 600 s", active)
	}
	sum, err := svc.Summary(ctx, domain.Today(clk.Now(), time.UTC))
	check(t, err)
	want := []domain.CardTotal{{CardKey: "PROJ-1", Seconds: 1200}, {CardKey: "PROJ-2", Seconds: 600}}
	if sum.TotalSeconds != 1800 || len(sum.Cards) != 2 || sum.Cards[0] != want[0] || sum.Cards[1] != want[1] {
		t.Fatalf("Summary = %+v, want total 1800 and %+v", sum, want)
	}
}
