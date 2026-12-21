package desktop_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"apontador/internal/clock"
	"apontador/internal/desktop"
	"apontador/internal/domain"
	"apontador/internal/tracker"
)

// brt is a fixed UTC−3 zone, so the tests never depend on the machine's zone.
func brt() *time.Location { return time.FixedZone("BRT", -3*60*60) }

// at returns 2026-12-16 (a Wednesday) h:m:s in BRT.
func at(h, m, s int) time.Time {
	return time.Date(2026, time.December, 16, h, m, s, 0, brt())
}

// day returns 00:00 of the given date in BRT.
func day(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, brt())
}

type fixture struct {
	tracker *fakeTracker
	clock   *clock.Fake
	log     *logBuffer
	svc     *desktop.TimerService
}

// newFixture returns a TimerService over a fake tracker, in BRT, with the
// clock at 10:00 BRT on 2026-12-16.
func newFixture() *fixture {
	logger, logs := newTestLogger()
	f := &fixture{tracker: newFakeTracker(), clock: clock.NewFake(at(10, 0, 0)), log: logs}
	f.svc = desktop.NewTimerService(f.tracker, brt(), f.clock, logger)
	return f
}

// runningSnapshot is a running PROJ-1 timer started at 10:00:00 BRT.
func runningSnapshot() tracker.Snapshot {
	return tracker.Snapshot{
		Active:         true,
		TimerID:        7,
		CardKey:        "PROJ-1",
		Status:         domain.StatusRunning,
		ElapsedSeconds: 90,
		RunningSince:   at(10, 0, 0),
		LastEndReason:  domain.EndPause,
	}
}

func assertCalls(t *testing.T, f *fixture, want ...string) {
	t.Helper()
	if !slices.Equal(f.tracker.calls, want) {
		t.Errorf("tracker calls = %v, want %v", f.tracker.calls, want)
	}
}

func assertPeriod(t *testing.T, got, want domain.Period) {
	t.Helper()
	if !got.From.Equal(want.From) || !got.To.Equal(want.To) {
		t.Errorf("period = [%s, %s), want [%s, %s)", got.From, got.To, want.From, want.To)
	}
}

func assertNoLog(t *testing.T, f *fixture) {
	t.Helper()
	if out := f.log.String(); out != "" {
		t.Errorf("log = %q, want nothing", out)
	}
}

// The service the composition root passes to NewTimerService and
// NewIdleBridge must satisfy Tracker.
func TestTracker_InterfaceIsSatisfiedByService(t *testing.T) {
	var _ desktop.Tracker = (*tracker.Service)(nil)
	var _ desktop.Tracker = newFakeTracker()
}

func TestTimerService_Start_ReturnsActiveTimerDTO(t *testing.T) {
	f := newFixture()
	f.tracker.snap = runningSnapshot()

	got, err := f.svc.Start("proj-1")
	if err != nil {
		t.Fatalf("Start() error = %v", err)
	}
	want := desktop.ActiveTimer{
		Active:         true,
		TimerID:        7,
		CardKey:        "PROJ-1",
		Status:         "running",
		ElapsedSeconds: 90,
		RunningSince:   1_797_426_000, // 2026-12-16 13:00:00 UTC, in seconds
		LastEndReason:  "pause",
	}
	if got != want {
		t.Errorf("Start() = %+v, want %+v", got, want)
	}
	// The raw key goes to the tracker unchanged: it normalizes it (RN-01).
	if !slices.Equal(f.tracker.rawKeys, []string{"proj-1"}) {
		t.Errorf("tracker got keys %q, want [\"proj-1\"]", f.tracker.rawKeys)
	}
	assertCalls(t, f, opStart)
}

func TestTimerService_Start_InvalidKey_ReturnsFriendlyMessage(t *testing.T) {
	f := newFixture()
	_, parseErr := domain.ParseCardKey("123")
	f.tracker.failOn(opStart, fmt.Errorf("start: %w", parseErr)) // as tracker.Service wraps it

	got, err := f.svc.Start("123")
	if err == nil {
		t.Fatal("Start() error = nil, want the invalid key message")
	}
	if err.Error() != msgInvalidCardKey {
		t.Errorf("Start() error = %q, want %q", err, msgInvalidCardKey)
	}
	if got != (desktop.ActiveTimer{}) {
		t.Errorf("Start() = %+v, want the zero ActiveTimer", got)
	}
	assertNoLog(t, f)
}

// Pause, Resume and Finish return the snapshot of the tracker as a DTO; so do
// Start and Active.
func TestTimerService_CommandsReturnActiveTimerDTO(t *testing.T) {
	for _, cmd := range commands() {
		t.Run(cmd.name, func(t *testing.T) {
			f := newFixture()
			f.tracker.snap = runningSnapshot()

			got, err := cmd.run(f.svc)
			if err != nil {
				t.Fatalf("%s() error = %v", cmd.name, err)
			}
			if got.TimerID != 7 || got.CardKey != "PROJ-1" || got.Status != "running" {
				t.Errorf("%s() = %+v, want the running PROJ-1 timer", cmd.name, got)
			}
			assertCalls(t, f, cmd.op)
		})
	}
}

// Finish returns the finished timer: not active, status finished, total time.
func TestTimerService_Finish_ReturnsFinishedTimer(t *testing.T) {
	f := newFixture()
	f.tracker.snap = tracker.Snapshot{
		TimerID:        7,
		CardKey:        "PROJ-1",
		Status:         domain.StatusFinished,
		ElapsedSeconds: 3600,
		LastEndReason:  domain.EndFinish,
	}

	got, err := f.svc.Finish()
	if err != nil {
		t.Fatalf("Finish() error = %v", err)
	}
	want := desktop.ActiveTimer{TimerID: 7, CardKey: "PROJ-1", Status: "finished", ElapsedSeconds: 3600, LastEndReason: "finish"}
	if got != want {
		t.Errorf("Finish() = %+v, want %+v", got, want)
	}
}

type command struct {
	name string
	op   string
	run  func(*desktop.TimerService) (desktop.ActiveTimer, error)
}

func commands() []command {
	return []command{
		{name: "Start", op: opStart, run: func(s *desktop.TimerService) (desktop.ActiveTimer, error) { return s.Start("PROJ-1") }},
		{name: "Pause", op: opPause, run: (*desktop.TimerService).Pause},
		{name: "Resume", op: opResume, run: (*desktop.TimerService).Resume},
		{name: "Finish", op: opFinish, run: (*desktop.TimerService).Finish},
		{name: "Active", op: opActive, run: (*desktop.TimerService).Active},
	}
}

// knownErrors is the table of docs/tarefas/T12, plus errors that are not in
// it and therefore get the generic message.
func knownErrors() []struct {
	name  string
	cause error
	msg   string
} {
	return []struct {
		name  string
		cause error
		msg   string
	}{
		{name: "invalid card key", cause: domain.ErrInvalidCardKey, msg: msgInvalidCardKey},
		{name: "no active timer", cause: tracker.ErrNoActiveTimer, msg: msgNoActiveTimer},
		{name: "already running", cause: tracker.ErrAlreadyRunning, msg: msgAlreadyRunning},
		{name: "not running", cause: domain.ErrNotRunning, msg: msgNotRunning},
		{name: "not paused", cause: domain.ErrNotPaused, msg: msgNotPaused},
		{name: "invalid period", cause: domain.ErrInvalidPeriod, msg: msgInvalidPeriod},
		{name: "already finished", cause: domain.ErrAlreadyFinished, msg: msgUnexpected},
		{name: "time out of order", cause: domain.ErrTimeOutOfOrder, msg: msgUnexpected},
		{name: "storage failure", cause: errors.New("database is locked"), msg: msgUnexpected},
	}
}

func TestTimerService_CommandsMapTrackerErrors(t *testing.T) {
	for _, cmd := range commands() {
		for _, tt := range knownErrors() {
			t.Run(cmd.name+"/"+tt.name, func(t *testing.T) {
				f := newFixture()
				f.tracker.snap = runningSnapshot() // must not leak into the reply
				f.tracker.failOn(cmd.op, fmt.Errorf("%s: %w", strings.ToLower(cmd.name), tt.cause))

				got, err := cmd.run(f.svc)
				if err == nil {
					t.Fatalf("%s() error = nil, want %q", cmd.name, tt.msg)
				}
				if err.Error() != tt.msg {
					t.Errorf("%s() error = %q, want %q", cmd.name, err, tt.msg)
				}
				// Go callers (main, tray) can still tell the errors apart.
				if !errors.Is(err, tt.cause) {
					t.Errorf("%s() error does not wrap %v", cmd.name, tt.cause)
				}
				if got != (desktop.ActiveTimer{}) {
					t.Errorf("%s() = %+v, want the zero ActiveTimer", cmd.name, got)
				}
			})
		}
	}
}

func TestTimerService_Active_RunningSinceIsZeroWhenPaused(t *testing.T) {
	tests := []struct {
		name string
		snap tracker.Snapshot
		want desktop.ActiveTimer
	}{
		{
			name: "paused",
			snap: tracker.Snapshot{Active: true, TimerID: 7, CardKey: "PROJ-1", Status: domain.StatusPaused, ElapsedSeconds: 300, LastEndReason: domain.EndIdle},
			want: desktop.ActiveTimer{Active: true, TimerID: 7, CardKey: "PROJ-1", Status: "paused", ElapsedSeconds: 300, RunningSince: 0, LastEndReason: "idle"},
		},
		{
			// time.Time{}.Unix() is negative: the zero instant must become 0.
			name: "no active timer",
			snap: tracker.Snapshot{},
			want: desktop.ActiveTimer{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()
			f.tracker.snap = tt.snap

			got, err := f.svc.Active()
			if err != nil {
				t.Fatalf("Active() error = %v", err)
			}
			if got != tt.want {
				t.Errorf("Active() = %+v, want %+v", got, tt.want)
			}
		})
	}
}

// RN-13: today, week and month are computed at clk.Now() in loc. The clock is
// at 01:30 UTC on Wednesday 2026-12-16, which is still Tuesday 2026-12-15 in
// BRT, so using UTC (or the machine's zone) would pick the wrong days.
func TestTimerService_Summary_PresetPeriods(t *testing.T) {
	tests := []struct {
		period string
		want   domain.Period
	}{
		{period: "today", want: domain.Period{From: day(2026, time.December, 15), To: day(2026, time.December, 16)}},
		{period: "week", want: domain.Period{From: day(2026, time.December, 14), To: day(2026, time.December, 21)}},
		{period: "month", want: domain.Period{From: day(2026, time.December, 1), To: day(2027, time.January, 1)}},
		{period: "all", want: domain.AllTime()},
	}
	for _, tt := range tests {
		t.Run(tt.period, func(t *testing.T) {
			f := newFixture()
			f.clock.Set(time.Date(2026, time.December, 16, 1, 30, 0, 0, time.UTC))

			got, err := f.svc.Summary(desktop.SummaryRequest{Period: tt.period})
			if err != nil {
				t.Fatalf("Summary(%q) error = %v", tt.period, err)
			}
			if len(f.tracker.periods) != 1 {
				t.Fatalf("tracker.Summary called %d times, want 1", len(f.tracker.periods))
			}
			assertPeriod(t, f.tracker.periods[0], tt.want)
			if got.From != tt.want.From.Unix() || got.To != tt.want.To.Unix() {
				t.Errorf("view from/to = %d/%d, want %d/%d", got.From, got.To, tt.want.From.Unix(), tt.want.To.Unix())
			}
		})
	}
}

// RN-13: a custom range covers whole days, both inclusive, in loc.
func TestTimerService_Summary_CustomRangeIsInclusive(t *testing.T) {
	tests := []struct {
		name     string
		from, to string
		want     domain.Period
	}{
		{name: "three days", from: "2026-12-01", to: "2026-12-03", want: domain.Period{From: day(2026, time.December, 1), To: day(2026, time.December, 4)}},
		{name: "single day", from: "2026-12-16", to: "2026-12-16", want: domain.Period{From: day(2026, time.December, 16), To: day(2026, time.December, 17)}},
		{name: "across the year", from: "2026-12-31", to: "2027-01-01", want: domain.Period{From: day(2026, time.December, 31), To: day(2027, time.January, 2)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()

			got, err := f.svc.Summary(desktop.SummaryRequest{Period: "custom", From: tt.from, To: tt.to})
			if err != nil {
				t.Fatalf("Summary() error = %v", err)
			}
			if len(f.tracker.periods) != 1 {
				t.Fatalf("tracker.Summary called %d times, want 1", len(f.tracker.periods))
			}
			assertPeriod(t, f.tracker.periods[0], tt.want)
			if got.From != tt.want.From.Unix() || got.To != tt.want.To.Unix() {
				t.Errorf("view from/to = %d/%d, want %d/%d", got.From, got.To, tt.want.From.Unix(), tt.want.To.Unix())
			}
		})
	}
}

func TestTimerService_Summary_InvalidRequest_ReturnsFriendlyMessage(t *testing.T) {
	tests := []struct {
		name string
		req  desktop.SummaryRequest
	}{
		{name: "unknown period", req: desktop.SummaryRequest{Period: "year"}},
		{name: "empty period", req: desktop.SummaryRequest{}},
		{name: "malformed from", req: desktop.SummaryRequest{Period: "custom", From: "01/12/2026", To: "2026-12-03"}},
		{name: "malformed to", req: desktop.SummaryRequest{Period: "custom", From: "2026-12-01", To: "2026-13-01"}},
		{name: "impossible date", req: desktop.SummaryRequest{Period: "custom", From: "2026-02-30", To: "2026-03-01"}},
		{name: "custom without dates", req: desktop.SummaryRequest{Period: "custom"}},
		{name: "to before from", req: desktop.SummaryRequest{Period: "custom", From: "2026-12-03", To: "2026-12-01"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()

			got, err := f.svc.Summary(tt.req)
			if err == nil {
				t.Fatalf("Summary(%+v) error = nil, want %q", tt.req, msgInvalidPeriod)
			}
			if err.Error() != msgInvalidPeriod {
				t.Errorf("Summary(%+v) error = %q, want %q", tt.req, err, msgInvalidPeriod)
			}
			if !reflect.DeepEqual(got, desktop.SummaryView{}) {
				t.Errorf("Summary(%+v) = %+v, want the zero SummaryView", tt.req, got)
			}
			assertCalls(t, f) // the tracker is never asked
			assertNoLog(t, f)
		})
	}
}

func TestTimerService_Summary_MapsTotals(t *testing.T) {
	f := newFixture()
	f.tracker.summary = domain.Summary{
		TotalSeconds: 5400,
		Cards: []domain.CardTotal{
			{CardKey: "PROJ-2", Seconds: 3600},
			{CardKey: "PROJ-1", Seconds: 1800},
		},
	}

	got, err := f.svc.Summary(desktop.SummaryRequest{Period: "today"})
	if err != nil {
		t.Fatalf("Summary() error = %v", err)
	}
	want := desktop.SummaryView{
		From:         1_797_390_000, // 2026-12-16 00:00 BRT = 03:00 UTC
		To:           1_797_476_400, // 2026-12-17 00:00 BRT
		TotalSeconds: 5400,
		Cards: []desktop.CardTotal{
			{CardKey: "PROJ-2", Seconds: 3600},
			{CardKey: "PROJ-1", Seconds: 1800},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Summary() = %+v, want %+v", got, want)
	}
}

// The frontend iterates over cards: an empty summary must be [] in JSON, not
// null.
func TestTimerService_Summary_NoCardsIsEmptyArray(t *testing.T) {
	f := newFixture()

	got, err := f.svc.Summary(desktop.SummaryRequest{Period: "all"})
	if err != nil {
		t.Fatalf("Summary() error = %v", err)
	}
	data, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if !strings.Contains(string(data), `"cards":[]`) {
		t.Errorf("JSON = %s, want \"cards\":[]", data)
	}
}

func TestTimerService_Summary_MapsTrackerErrors(t *testing.T) {
	for _, tt := range knownErrors() {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()
			f.tracker.failOn(opSummary, fmt.Errorf("summary: load segments: %w", tt.cause))

			got, err := f.svc.Summary(desktop.SummaryRequest{Period: "today"})
			if err == nil || err.Error() != tt.msg {
				t.Fatalf("Summary() error = %v, want %q", err, tt.msg)
			}
			if !reflect.DeepEqual(got, desktop.SummaryView{}) {
				t.Errorf("Summary() = %+v, want the zero SummaryView", got)
			}
		})
	}
}

// RecentTimers feeds the "Últimos apontamentos" list and DailySummary the
// "Apontamentos por dia" section (docs/arquitetura.md §8).

func TestTimerService_RecentTimers_MapsFinishedTimers(t *testing.T) {
	f := newFixture()
	f.tracker.finished = []domain.FinishedTimer{
		{TimerID: 9, CardKey: "PROJ-2", FinishedAt: at(11, 30, 0), Seconds: 3600},
		{TimerID: 4, CardKey: "PROJ-1", FinishedAt: at(9, 15, 0), Seconds: 1800},
	}

	got, err := f.svc.RecentTimers(10)
	if err != nil {
		t.Fatalf("RecentTimers() error = %v", err)
	}
	want := []desktop.RecentTimer{
		{TimerID: 9, CardKey: "PROJ-2", FinishedAt: 1_797_431_400, Seconds: 3600}, // 2026-12-16 11:30 BRT
		{TimerID: 4, CardKey: "PROJ-1", FinishedAt: 1_797_423_300, Seconds: 1800}, // 2026-12-16 09:15 BRT
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("RecentTimers() = %+v, want %+v", got, want)
	}
	assertCalls(t, f, opRecentTimers)
	assertNoLog(t, f)
}

func TestTimerService_RecentTimers_CapsLimit(t *testing.T) {
	tests := []struct {
		name  string
		limit int
		want  int
	}{
		{name: "below the cap", limit: 3, want: 3},
		{name: "at the cap", limit: 50, want: 50},
		{name: "just above the cap", limit: 51, want: 50},
		{name: "far above the cap", limit: 500, want: 50},
		{name: "zero goes as is", limit: 0, want: 0},
		{name: "negative goes as is", limit: -1, want: -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()

			if _, err := f.svc.RecentTimers(tt.limit); err != nil {
				t.Fatalf("RecentTimers(%d) error = %v", tt.limit, err)
			}
			if !slices.Equal(f.tracker.limits, []int{tt.want}) {
				t.Errorf("tracker limits = %v, want [%d]", f.tracker.limits, tt.want)
			}
		})
	}
}

// The frontend iterates over the list: no timers must be [] in JSON, not null.
func TestTimerService_RecentTimers_NoTimersIsEmptyArray(t *testing.T) {
	f := newFixture() // the tracker returns a nil slice

	got, err := f.svc.RecentTimers(10)
	if err != nil {
		t.Fatalf("RecentTimers() error = %v", err)
	}
	data, err := json.Marshal(got)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	if string(data) != "[]" {
		t.Errorf("JSON = %s, want []", data)
	}
}

func TestTimerService_RecentTimers_MapsTrackerErrors(t *testing.T) {
	for _, tt := range knownErrors() {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()
			f.tracker.finished = []domain.FinishedTimer{{TimerID: 1, CardKey: "PROJ-1", FinishedAt: at(9, 0, 0), Seconds: 60}}
			f.tracker.failOn(opRecentTimers, fmt.Errorf("recent timers: %w", tt.cause))

			got, err := f.svc.RecentTimers(10)
			if err == nil || err.Error() != tt.msg {
				t.Fatalf("RecentTimers() error = %v, want %q", err, tt.msg)
			}
			if got != nil {
				t.Errorf("RecentTimers() = %+v, want nil", got)
			}
			if tt.msg != msgUnexpected {
				assertNoLog(t, f)
				return
			}
			// Unknown errors keep their details in the log only.
			out := f.log.String()
			if !strings.Contains(out, "level=ERROR") || !strings.Contains(out, "recent timers: "+tt.cause.Error()) {
				t.Errorf("log = %q, want an ERROR record with the original error", out)
			}
		})
	}
}

// RN-13: DailySummary resolves the request exactly like Summary and passes
// the service's location to the tracker, which splits the days in it.
func TestTimerService_DailySummary_UsesSamePeriodAsSummary(t *testing.T) {
	tests := []struct {
		name string
		req  desktop.SummaryRequest
	}{
		{name: "today", req: desktop.SummaryRequest{Period: "today"}},
		{name: "week", req: desktop.SummaryRequest{Period: "week"}},
		{name: "month", req: desktop.SummaryRequest{Period: "month"}},
		{name: "all", req: desktop.SummaryRequest{Period: "all"}},
		{name: "custom", req: desktop.SummaryRequest{Period: "custom", From: "2026-12-01", To: "2026-12-03"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tr := newFakeTracker()
			loc := brt()
			// 01:30 UTC on the 16th is still the 15th in BRT.
			clk := clock.NewFake(time.Date(2026, time.December, 16, 1, 30, 0, 0, time.UTC))
			svc := desktop.NewTimerService(tr, loc, clk, nil)

			if _, err := svc.Summary(tt.req); err != nil {
				t.Fatalf("Summary(%+v) error = %v", tt.req, err)
			}
			got, err := svc.DailySummary(tt.req)
			if err != nil {
				t.Fatalf("DailySummary(%+v) error = %v", tt.req, err)
			}

			if len(tr.dailyPeriods) != 1 {
				t.Fatalf("tracker.DailySummary called %d times, want 1", len(tr.dailyPeriods))
			}
			want := tr.periods[0]
			assertPeriod(t, tr.dailyPeriods[0], want)
			if tr.dailyLocs[0] != loc {
				t.Errorf("tracker got location %v, want the service's %v", tr.dailyLocs[0], loc)
			}
			if got.From != want.From.Unix() || got.To != want.To.Unix() {
				t.Errorf("view from/to = %d/%d, want %d/%d", got.From, got.To, want.From.Unix(), want.To.Unix())
			}
		})
	}
}

func TestTimerService_DailySummary_MapsDays(t *testing.T) {
	f := newFixture()
	// The tracker's instants may come in any location: Date is the day in the
	// service's location. At UTC−5 these midnights are still the day before.
	est := time.FixedZone("EST", -5*60*60)
	dec16 := domain.Today(at(12, 0, 0), brt())
	dec15 := domain.Today(at(12, 0, 0).AddDate(0, 0, -1), brt())
	f.tracker.days = []domain.DayTotal{
		{
			Day:          domain.Period{From: dec16.From.In(est), To: dec16.To.In(est)},
			TotalSeconds: 5400,
			Cards:        []domain.CardTotal{{CardKey: "PROJ-2", Seconds: 3600}, {CardKey: "PROJ-1", Seconds: 1800}},
		},
		{
			Day:          domain.Period{From: dec15.From.In(est), To: dec15.To.In(est)},
			TotalSeconds: 600,
			Cards:        []domain.CardTotal{{CardKey: "PROJ-1", Seconds: 600}},
		},
	}

	got, err := f.svc.DailySummary(desktop.SummaryRequest{Period: "week"})
	if err != nil {
		t.Fatalf("DailySummary() error = %v", err)
	}
	want := desktop.DailySummaryView{
		From: day(2026, time.December, 14).Unix(), // Monday
		To:   day(2026, time.December, 21).Unix(),
		Days: []desktop.DayTotal{
			{Date: "2026-12-16", TotalSeconds: 5400, Cards: []desktop.CardTotal{{CardKey: "PROJ-2", Seconds: 3600}, {CardKey: "PROJ-1", Seconds: 1800}}},
			{Date: "2026-12-15", TotalSeconds: 600, Cards: []desktop.CardTotal{{CardKey: "PROJ-1", Seconds: 600}}},
		},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("DailySummary() = %+v, want %+v", got, want)
	}
	assertNoLog(t, f)
}

func TestTimerService_DailySummary_InvalidRequest_ReturnsFriendlyMessage(t *testing.T) {
	tests := []struct {
		name string
		req  desktop.SummaryRequest
	}{
		{name: "unknown period", req: desktop.SummaryRequest{Period: "year"}},
		{name: "empty period", req: desktop.SummaryRequest{}},
		{name: "malformed from", req: desktop.SummaryRequest{Period: "custom", From: "01/12/2026", To: "2026-12-03"}},
		{name: "malformed to", req: desktop.SummaryRequest{Period: "custom", From: "2026-12-01", To: "2026-13-01"}},
		{name: "impossible date", req: desktop.SummaryRequest{Period: "custom", From: "2026-02-30", To: "2026-03-01"}},
		{name: "custom without dates", req: desktop.SummaryRequest{Period: "custom"}},
		{name: "to before from", req: desktop.SummaryRequest{Period: "custom", From: "2026-12-03", To: "2026-12-01"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()

			got, err := f.svc.DailySummary(tt.req)
			if err == nil || err.Error() != msgInvalidPeriod {
				t.Fatalf("DailySummary(%+v) error = %v, want %q", tt.req, err, msgInvalidPeriod)
			}
			if !reflect.DeepEqual(got, desktop.DailySummaryView{}) {
				t.Errorf("DailySummary(%+v) = %+v, want the zero DailySummaryView", tt.req, got)
			}
			assertCalls(t, f) // the tracker is never asked
			assertNoLog(t, f)
		})
	}
}

// The frontend iterates over days and cards: both must be [] in JSON, never
// null.
func TestTimerService_DailySummary_NoDaysIsEmptyArray(t *testing.T) {
	tests := []struct {
		name string
		days []domain.DayTotal
		want string
	}{
		{name: "no days", days: nil, want: `"days":[]`},
		{name: "day with nil cards", days: []domain.DayTotal{{Day: domain.Today(at(12, 0, 0), brt())}}, want: `"cards":[]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()
			f.tracker.days = tt.days

			got, err := f.svc.DailySummary(desktop.SummaryRequest{Period: "all"})
			if err != nil {
				t.Fatalf("DailySummary() error = %v", err)
			}
			data, err := json.Marshal(got)
			if err != nil {
				t.Fatalf("json.Marshal() error = %v", err)
			}
			if !strings.Contains(string(data), tt.want) {
				t.Errorf("JSON = %s, want %s", data, tt.want)
			}
		})
	}
}

func TestTimerService_DailySummary_MapsTrackerErrors(t *testing.T) {
	for _, tt := range knownErrors() {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()
			f.tracker.failOn(opDailySummary, fmt.Errorf("daily summary: load segments: %w", tt.cause))

			got, err := f.svc.DailySummary(desktop.SummaryRequest{Period: "today"})
			if err == nil || err.Error() != tt.msg {
				t.Fatalf("DailySummary() error = %v, want %q", err, tt.msg)
			}
			if !reflect.DeepEqual(got, desktop.DailySummaryView{}) {
				t.Errorf("DailySummary() = %+v, want the zero DailySummaryView", got)
			}
		})
	}
}

// The new DTOs are part of the contract with the frontend too.
func TestDTO_RecentAndDailyJSONFieldNames(t *testing.T) {
	tests := []struct {
		name string
		dto  any
		want []string
	}{
		{name: "RecentTimer", dto: desktop.RecentTimer{}, want: []string{"cardKey", "finishedAt", "seconds", "timerId"}},
		{name: "DayTotal", dto: desktop.DayTotal{}, want: []string{"cards", "date", "totalSeconds"}},
		{name: "DailySummaryView", dto: desktop.DailySummaryView{}, want: []string{"days", "from", "to"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := jsonKeys(t, tt.dto); !slices.Equal(got, tt.want) {
				t.Errorf("%s JSON keys = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}

// jsonKeys returns the sorted keys of the JSON object v marshals to.
func jsonKeys(t *testing.T, v any) []string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("json.Marshal(%T) error = %v", v, err)
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(data, &obj); err != nil {
		t.Fatalf("json.Unmarshal(%s) error = %v", data, err)
	}
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// The names are the contract with the frontend (docs/arquitetura.md §8).
func TestDTO_JSONFieldNames(t *testing.T) {
	tests := []struct {
		name string
		dto  any
		want []string
	}{
		{name: "ActiveTimer", dto: desktop.ActiveTimer{}, want: []string{"active", "cardKey", "elapsedSeconds", "lastEndReason", "runningSince", "status", "timerId"}},
		{name: "SummaryRequest", dto: desktop.SummaryRequest{}, want: []string{"from", "period", "to"}},
		{name: "CardTotal", dto: desktop.CardTotal{}, want: []string{"cardKey", "seconds"}},
		{name: "SummaryView", dto: desktop.SummaryView{}, want: []string{"cards", "from", "to", "totalSeconds"}},
		{name: "IdlePausedEvent", dto: desktop.IdlePausedEvent{}, want: []string{"cardKey", "idleSeconds", "pausedAt"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Zero values too: no field may be dropped by omitempty.
			if got := jsonKeys(t, tt.dto); !slices.Equal(got, tt.want) {
				t.Errorf("%s JSON keys = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}

// The frontend sends SummaryRequest as JSON.
func TestDTO_SummaryRequestFromJSON(t *testing.T) {
	var got desktop.SummaryRequest
	if err := json.Unmarshal([]byte(`{"period":"custom","from":"2026-12-01","to":"2026-12-03"}`), &got); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	want := desktop.SummaryRequest{Period: "custom", From: "2026-12-01", To: "2026-12-03"}
	if got != want {
		t.Errorf("SummaryRequest = %+v, want %+v", got, want)
	}
}

// A nil location or logger is a wiring mistake; the service falls back to
// time.Local and to a discarding logger instead of panicking.
func TestNewTimerService_NilLocationAndLoggerUseDefaults(t *testing.T) {
	tr := newFakeTracker()
	clk := clock.NewFake(at(10, 0, 0))
	svc := desktop.NewTimerService(tr, nil, clk, nil)

	if _, err := svc.Summary(desktop.SummaryRequest{Period: "today"}); err != nil {
		t.Fatalf("Summary() error = %v", err)
	}
	assertPeriod(t, tr.periods[0], domain.Today(clk.Now(), time.Local))

	tr.failOn(opPause, errors.New("database is locked"))
	if _, err := svc.Pause(); err == nil || err.Error() != msgUnexpected {
		t.Errorf("Pause() error = %v, want %q", err, msgUnexpected)
	}
}
