package idle_test

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"testing"
	"time"

	"apontador/internal/clock"
	"apontador/internal/idle"
)

const poll = 5 * time.Second

// start is the instant of the first tick in every scenario.
func start() time.Time {
	return time.Date(2026, time.December, 16, 10, 0, 0, 0, time.UTC)
}

// fakeDetector reports a programmable idle duration or error. It is safe for
// concurrent use because Run calls it from its own goroutine. Every call
// signals on called (without blocking), so Run tests can wait for a Tick.
type fakeDetector struct {
	mu     sync.Mutex
	idle   time.Duration
	err    error
	calls  int
	called chan struct{}
}

func newFakeDetector() *fakeDetector {
	return &fakeDetector{called: make(chan struct{}, 1)}
}

func (d *fakeDetector) IdleDuration() (time.Duration, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.calls++
	select {
	case d.called <- struct{}{}:
	default:
	}
	return d.idle, d.err
}

// set makes the detector report idleFor without error.
func (d *fakeDetector) set(idleFor time.Duration) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.idle, d.err = idleFor, nil
}

// fail makes the detector return err together with idleFor, which the monitor
// must ignore.
func (d *fakeDetector) fail(idleFor time.Duration, err error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.idle, d.err = idleFor, err
}

func (d *fakeDetector) callCount() int {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.calls
}

type eventKind string

const (
	idleEvent      eventKind = "OnIdle"
	heartbeatEvent eventKind = "OnHeartbeat"
)

type event struct {
	kind eventKind
	at   time.Time
}

func (e event) String() string {
	return fmt.Sprintf("%s(%s)", e.kind, e.at.Format(time.TimeOnly))
}

// fakeHandler records every callback in order. It is safe for concurrent use.
type fakeHandler struct {
	mu     sync.Mutex
	events []event
}

func (h *fakeHandler) OnIdle(lastActivity time.Time) { h.record(idleEvent, lastActivity) }
func (h *fakeHandler) OnHeartbeat(now time.Time)     { h.record(heartbeatEvent, now) }

func (h *fakeHandler) record(kind eventKind, at time.Time) {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.events = append(h.events, event{kind: kind, at: at})
}

func (h *fakeHandler) all() []event {
	h.mu.Lock()
	defer h.mu.Unlock()
	return slices.Clone(h.events)
}

// of returns the instants passed to the callbacks of one kind, in order.
func (h *fakeHandler) of(kind eventKind) []time.Time {
	var out []time.Time
	for _, e := range h.all() {
		if e.kind == kind {
			out = append(out, e.at)
		}
	}
	return out
}

type fixture struct {
	detector *fakeDetector
	clock    *clock.Fake
	handler  *fakeHandler
	monitor  *idle.Monitor
}

func newFixture(cfg idle.Config) *fixture {
	f := &fixture{
		detector: newFakeDetector(),
		clock:    clock.NewFake(start()),
		handler:  &fakeHandler{},
	}
	f.monitor = idle.NewMonitor(f.detector, f.clock, f.handler, cfg)
	return f
}

// tick advances the clock by elapsed, makes the detector report idleFor and
// runs one Tick. It returns the instant of the tick.
func (f *fixture) tick(elapsed, idleFor time.Duration) time.Time {
	f.clock.Advance(elapsed)
	f.detector.set(idleFor)
	f.monitor.Tick()
	return f.clock.Now()
}

// failingTick is tick with a detector that fails (and reports a long idle
// duration that must be ignored).
func (f *fixture) failingTick(elapsed time.Duration) time.Time {
	f.clock.Advance(elapsed)
	f.detector.fail(time.Hour, errors.New("GetLastInputInfo failed"))
	f.monitor.Tick()
	return f.clock.Now()
}

func assertTimes(t *testing.T, what string, got, want []time.Time) {
	t.Helper()
	if !slices.EqualFunc(got, want, time.Time.Equal) {
		t.Fatalf("%s calls = %v, want %v", what, got, want)
	}
}

func assertEvents(t *testing.T, got, want []event) {
	t.Helper()
	same := func(a, b event) bool { return a.kind == b.kind && a.at.Equal(b.at) }
	if !slices.EqualFunc(got, want, same) {
		t.Fatalf("events = %v, want %v", got, want)
	}
}

// waitFor fails the test if ch does not deliver (or close) within a second.
func waitFor(t *testing.T, ch <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(time.Second):
		t.Fatalf("timed out after 1s waiting for %s", what)
	}
}

// startRun runs m.Run in its own goroutine. done is closed when Run returns.
func startRun(m *idle.Monitor) (cancel context.CancelFunc, done <-chan struct{}) {
	ctx, cancel := context.WithCancel(context.Background())
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		m.Run(ctx)
	}()
	return cancel, finished
}

func TestDefaultConfig_UsesFiveMinuteThreshold(t *testing.T) {
	want := idle.Config{
		Threshold:         5 * time.Minute,
		PollInterval:      5 * time.Second,
		SuspendGap:        60 * time.Second,
		HeartbeatInterval: 30 * time.Second,
	}
	if got := idle.DefaultConfig(); got != want {
		t.Errorf("DefaultConfig() = %+v, want %+v", got, want)
	}
}

// RN-07: one OnIdle per idle period, at the last input (now − idle).
func TestMonitor_ReportsIdleOnceWhenThresholdReached(t *testing.T) {
	tests := []struct {
		name         string
		idles        []time.Duration // one tick every 5 s
		lastActivity time.Time
	}{
		{
			name:         "already idle on the first tick",
			idles:        []time.Duration{5*time.Minute + 10*time.Second, 5*time.Minute + 15*time.Second, 5*time.Minute + 20*time.Second, 5*time.Minute + 25*time.Second},
			lastActivity: start().Add(-(5*time.Minute + 10*time.Second)),
		},
		{
			name:         "crosses the threshold on a later tick",
			idles:        []time.Duration{4*time.Minute + 50*time.Second, 4*time.Minute + 55*time.Second, 5 * time.Minute, 5*time.Minute + 5*time.Second, 5*time.Minute + 10*time.Second},
			lastActivity: start().Add(-(4*time.Minute + 50*time.Second)),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(idle.DefaultConfig())
			for i, d := range tt.idles {
				elapsed := poll
				if i == 0 {
					elapsed = 0
				}
				f.tick(elapsed, d)
			}
			assertTimes(t, "OnIdle", f.handler.of(idleEvent), []time.Time{tt.lastActivity})
		})
	}
}

func TestMonitor_ReportsAtExactThreshold(t *testing.T) {
	f := newFixture(idle.DefaultConfig())
	now := f.tick(0, 5*time.Minute)
	assertTimes(t, "OnIdle", f.handler.of(idleEvent), []time.Time{now.Add(-5 * time.Minute)})
}

func TestMonitor_DoesNotReportBelowThreshold(t *testing.T) {
	tests := []struct {
		name    string
		idleFor time.Duration
	}{
		{name: "active", idleFor: 0},
		{name: "4m59s", idleFor: 4*time.Minute + 59*time.Second},
		{name: "one millisecond short", idleFor: 5*time.Minute - time.Millisecond},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(idle.DefaultConfig())
			f.tick(0, tt.idleFor)
			f.tick(poll, tt.idleFor)
			f.tick(poll, tt.idleFor)
			assertTimes(t, "OnIdle", f.handler.of(idleEvent), nil)
		})
	}
}

// Idle, active, idle: two idle periods, two OnIdle.
func TestMonitor_ReportsAgainAfterActivityResumes(t *testing.T) {
	f := newFixture(idle.DefaultConfig())
	first := f.tick(0, 5*time.Minute+10*time.Second)
	f.tick(poll, 5*time.Minute+15*time.Second) // same idle period
	f.tick(poll, 2*time.Second)                // the user is back
	f.tick(poll, 7*time.Second)
	second := f.tick(poll, 5*time.Minute)
	f.tick(poll, 5*time.Minute+5*time.Second) // same idle period

	assertTimes(t, "OnIdle", f.handler.of(idleEvent), []time.Time{
		first.Add(-(5*time.Minute + 10*time.Second)),
		second.Add(-5 * time.Minute),
	})
}

// RN-09: a gap longer than SuspendGap between ticks means the machine was
// suspended; the idle period starts at the last tick.
func TestMonitor_DetectsSuspensionByClockGap(t *testing.T) {
	f := newFixture(idle.DefaultConfig())
	before := f.tick(0, 0)
	f.tick(2*time.Hour, 0)
	f.tick(poll, 0)

	assertTimes(t, "OnIdle", f.handler.of(idleEvent), []time.Time{before})
}

func TestMonitor_SuspensionGapBoundary(t *testing.T) {
	tests := []struct {
		name    string
		gap     time.Duration
		reports bool
	}{
		{name: "exactly SuspendGap", gap: 60 * time.Second, reports: false},
		{name: "just over SuspendGap", gap: 60*time.Second + time.Millisecond, reports: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(idle.DefaultConfig())
			before := f.tick(0, 0)
			f.tick(tt.gap, 0)

			var want []time.Time
			if tt.reports {
				want = []time.Time{before}
			}
			assertTimes(t, "OnIdle", f.handler.of(idleEvent), want)
		})
	}
}

// A suspension inside an idle period that was already reported is the same
// period: no second OnIdle. After the user comes back, a new suspension is a
// new period.
func TestMonitor_SuspensionAfterReportedIdleIsNotReportedAgain(t *testing.T) {
	f := newFixture(idle.DefaultConfig())
	first := f.tick(0, 5*time.Minute+10*time.Second)
	f.tick(2*time.Hour, 2*time.Hour+5*time.Minute+10*time.Second)
	f.tick(poll, time.Second) // the user is back
	before := f.tick(poll, 6*time.Second)
	f.tick(2*time.Hour, 0)

	assertTimes(t, "OnIdle", f.handler.of(idleEvent), []time.Time{
		first.Add(-(5*time.Minute + 10*time.Second)),
		before,
	})
}

// After a suspension the detector may also report a long idle time; both
// describe the same idle period, reported once at the last tick.
func TestMonitor_SuspensionWithLongIdleIsReportedOnce(t *testing.T) {
	f := newFixture(idle.DefaultConfig())
	before := f.tick(0, 0)
	f.tick(2*time.Hour, 2*time.Hour)
	f.tick(poll, 2*time.Hour+poll)

	assertTimes(t, "OnIdle", f.handler.of(idleEvent), []time.Time{before})
}

// RN-10: heartbeat on the first tick and then every HeartbeatInterval.
func TestMonitor_SendsHeartbeatAtInterval(t *testing.T) {
	f := newFixture(idle.DefaultConfig())
	first := f.tick(0, 0)
	for range 5 { // 5 s … 25 s
		f.tick(poll, 0)
	}
	assertTimes(t, "OnHeartbeat", f.handler.of(heartbeatEvent), []time.Time{first})

	at30s := f.tick(poll, 0)
	assertTimes(t, "OnHeartbeat", f.handler.of(heartbeatEvent), []time.Time{first, at30s})
}

// The interval counts from the last heartbeat sent, not from a fixed grid.
func TestMonitor_HeartbeatIntervalCountsFromLastSent(t *testing.T) {
	f := newFixture(idle.DefaultConfig())
	first := f.tick(0, 0)
	f.tick(29*time.Second, 0)
	second := f.tick(2*time.Second, 0) // 31 s
	f.tick(29*time.Second, 0)          // 60 s: only 29 s since the last one
	third := f.tick(time.Second, 0)    // 61 s

	assertTimes(t, "OnHeartbeat", f.handler.of(heartbeatEvent), []time.Time{first, second, third})
}

func TestMonitor_DetectorErrorSkipsIdleButKeepsHeartbeat(t *testing.T) {
	f := newFixture(idle.DefaultConfig())
	first := f.failingTick(0)
	f.failingTick(poll)
	second := f.failingTick(25 * time.Second)

	assertTimes(t, "OnIdle", f.handler.of(idleEvent), nil)
	assertTimes(t, "OnHeartbeat", f.handler.of(heartbeatEvent), []time.Time{first, second})
}

// A detector error says nothing about the user: it neither reports nor ends
// the current idle period.
func TestMonitor_DetectorErrorKeepsIdlePeriodReported(t *testing.T) {
	f := newFixture(idle.DefaultConfig())
	first := f.tick(0, 5*time.Minute+10*time.Second)
	f.failingTick(poll)
	f.tick(poll, 5*time.Minute+20*time.Second)

	assertTimes(t, "OnIdle", f.handler.of(idleEvent), []time.Time{first.Add(-(5*time.Minute + 10*time.Second))})
}

// Tick order: suspension, inactivity, heartbeat.
func TestMonitor_ReportsIdleBeforeHeartbeat(t *testing.T) {
	f := newFixture(idle.DefaultConfig())
	first := f.tick(0, 5*time.Minute)
	f.tick(poll, time.Second)
	before := f.tick(poll, 0)
	after := f.tick(2*time.Hour, 0)

	assertEvents(t, f.handler.all(), []event{
		{idleEvent, first.Add(-5 * time.Minute)},
		{heartbeatEvent, first},
		{idleEvent, before},
		{heartbeatEvent, after},
	})
}

// A Config with zero or negative fields behaves like DefaultConfig, so an
// incomplete configuration never disables detection nor makes Run panic.
func TestNewMonitor_NonPositiveConfigFallsBackToDefaults(t *testing.T) {
	tests := []struct {
		name string
		cfg  idle.Config
	}{
		{name: "default", cfg: idle.DefaultConfig()},
		{name: "zero value", cfg: idle.Config{}},
		{name: "negative", cfg: idle.Config{Threshold: -1, PollInterval: -1, SuspendGap: -1, HeartbeatInterval: -1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture(tt.cfg)
			t0 := f.tick(0, 0)
			f.tick(25*time.Second, 4*time.Minute+59*time.Second) // below threshold and heartbeat interval
			f.tick(5*time.Second, 5*time.Minute)                 // 30 s: threshold and heartbeat
			f.tick(5*time.Second, time.Second)                   // 35 s: the user is back
			f.tick(60*time.Second, 0)                            // 95 s: a 60 s gap is not a suspension
			f.tick(61*time.Second, 0)                            // 156 s: a 61 s gap is

			assertEvents(t, f.handler.all(), []event{
				{heartbeatEvent, t0},
				{idleEvent, t0.Add(30*time.Second - 5*time.Minute)},
				{heartbeatEvent, t0.Add(30 * time.Second)},
				{heartbeatEvent, t0.Add(95 * time.Second)},
				{idleEvent, t0.Add(95 * time.Second)},
				{heartbeatEvent, t0.Add(156 * time.Second)},
			})
		})
	}
}

func TestMonitor_Run_StopsWhenContextCancelled(t *testing.T) {
	cfg := idle.DefaultConfig()
	cfg.PollInterval = time.Millisecond
	f := newFixture(cfg)

	cancel, done := startRun(f.monitor)
	defer cancel()
	waitFor(t, f.detector.called, "Run to call Tick")
	cancel()
	waitFor(t, done, "Run to return after cancel()")

	if got := f.handler.of(heartbeatEvent); len(got) == 0 {
		t.Error("Run returned without a Tick sending the first heartbeat")
	}
}

func TestMonitor_Run_TicksEveryPollInterval(t *testing.T) {
	cfg := idle.DefaultConfig()
	cfg.PollInterval = time.Millisecond
	f := newFixture(cfg)

	cancel, done := startRun(f.monitor)
	defer cancel()
	for i := range 3 {
		waitFor(t, f.detector.called, fmt.Sprintf("Tick #%d", i+1))
	}
	cancel()
	waitFor(t, done, "Run to return after cancel()")

	if got := f.detector.callCount(); got < 3 {
		t.Errorf("detector called %d times, want at least 3", got)
	}
}

// The first Tick happens as soon as Run starts, so the heartbeat is written
// right after the app opens instead of one PollInterval later.
func TestMonitor_Run_TicksImmediately(t *testing.T) {
	cfg := idle.DefaultConfig()
	cfg.PollInterval = time.Hour
	f := newFixture(cfg)

	cancel, done := startRun(f.monitor)
	defer cancel()
	waitFor(t, f.detector.called, "the first Tick")
	cancel()
	waitFor(t, done, "Run to return after cancel()")
}

// time.NewTicker panics on a non-positive interval; Run must use the default.
func TestMonitor_Run_ZeroPollIntervalUsesDefault(t *testing.T) {
	f := newFixture(idle.Config{})

	cancel, done := startRun(f.monitor)
	defer cancel()
	waitFor(t, f.detector.called, "the first Tick")
	cancel()
	waitFor(t, done, "Run to return after cancel()")
}

func TestMonitor_Run_ContextAlreadyCancelledDoesNotTick(t *testing.T) {
	f := newFixture(idle.DefaultConfig())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	done := make(chan struct{})
	go func() {
		defer close(done)
		f.monitor.Run(ctx)
	}()
	waitFor(t, done, "Run to return")

	if got := f.detector.callCount(); got != 0 {
		t.Errorf("detector called %d times, want 0", got)
	}
	if got := f.handler.all(); len(got) != 0 {
		t.Errorf("handler events = %v, want none", got)
	}
}
