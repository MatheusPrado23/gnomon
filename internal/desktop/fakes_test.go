package desktop_test

import (
	"bytes"
	"context"
	"log/slog"
	"sync"
	"time"

	"apontador/internal/domain"
	"apontador/internal/tracker"
)

// Tracker method names, used to record calls and to program failures.
const (
	opStart        = "Start"
	opPause        = "Pause"
	opResume       = "Resume"
	opFinish       = "Finish"
	opActive       = "Active"
	opSummary      = "Summary"
	opDailySummary = "DailySummary"
	opRecentTimers = "RecentTimers"
	opPauseForIdle = "PauseForIdle"
	opHeartbeat    = "Heartbeat"
)

// fakeTracker implements desktop.Tracker. Snapshot commands return snap,
// Summary returns summary over the period it was given, DailySummary returns
// days, RecentTimers returns finished, and any method returns the error
// programmed with failOn. It records every call and its arguments.
type fakeTracker struct {
	snap     tracker.Snapshot
	summary  domain.Summary
	days     []domain.DayTotal
	finished []domain.FinishedTimer
	failures map[string]error

	calls        []string
	rawKeys      []string
	periods      []domain.Period
	dailyPeriods []domain.Period
	dailyLocs    []*time.Location
	limits       []int
	lastActivity []time.Time
	heartbeats   int
}

func newFakeTracker() *fakeTracker {
	return &fakeTracker{failures: map[string]error{}}
}

func (f *fakeTracker) failOn(op string, err error) { f.failures[op] = err }

func (f *fakeTracker) snapshot(op string) (tracker.Snapshot, error) {
	f.calls = append(f.calls, op)
	if err := f.failures[op]; err != nil {
		return tracker.Snapshot{}, err
	}
	return f.snap, nil
}

func (f *fakeTracker) Start(_ context.Context, rawKey string) (tracker.Snapshot, error) {
	f.rawKeys = append(f.rawKeys, rawKey)
	return f.snapshot(opStart)
}

func (f *fakeTracker) Pause(context.Context) (tracker.Snapshot, error) {
	return f.snapshot(opPause)
}

func (f *fakeTracker) Resume(context.Context) (tracker.Snapshot, error) {
	return f.snapshot(opResume)
}

func (f *fakeTracker) Finish(context.Context) (tracker.Snapshot, error) {
	return f.snapshot(opFinish)
}

func (f *fakeTracker) Active(context.Context) (tracker.Snapshot, error) {
	return f.snapshot(opActive)
}

func (f *fakeTracker) Summary(_ context.Context, p domain.Period) (domain.Summary, error) {
	f.calls = append(f.calls, opSummary)
	f.periods = append(f.periods, p)
	if err := f.failures[opSummary]; err != nil {
		return domain.Summary{}, err
	}
	s := f.summary
	s.Period = p // like tracker.Service, the summary covers the period asked
	return s, nil
}

func (f *fakeTracker) DailySummary(_ context.Context, p domain.Period, loc *time.Location) ([]domain.DayTotal, error) {
	f.calls = append(f.calls, opDailySummary)
	f.dailyPeriods = append(f.dailyPeriods, p)
	f.dailyLocs = append(f.dailyLocs, loc)
	if err := f.failures[opDailySummary]; err != nil {
		return nil, err
	}
	return f.days, nil
}

func (f *fakeTracker) RecentTimers(_ context.Context, limit int) ([]domain.FinishedTimer, error) {
	f.calls = append(f.calls, opRecentTimers)
	f.limits = append(f.limits, limit)
	if err := f.failures[opRecentTimers]; err != nil {
		return nil, err
	}
	return f.finished, nil
}

func (f *fakeTracker) PauseForIdle(_ context.Context, lastActivity time.Time) error {
	f.calls = append(f.calls, opPauseForIdle)
	f.lastActivity = append(f.lastActivity, lastActivity)
	return f.failures[opPauseForIdle]
}

func (f *fakeTracker) Heartbeat(context.Context) error {
	f.calls = append(f.calls, opHeartbeat)
	f.heartbeats++
	return f.failures[opHeartbeat]
}

// emitted is one event sent through fakeEmitter.
type emitted struct {
	name string
	data any
}

// fakeEmitter implements desktop.EventEmitter, recording every event.
type fakeEmitter struct {
	events []emitted
}

func (e *fakeEmitter) Emit(name string, data any) {
	e.events = append(e.events, emitted{name: name, data: data})
}

// logBuffer collects the text output of a slog logger. It is safe for
// concurrent use.
type logBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (b *logBuffer) Write(p []byte) (int, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.Write(p)
}

func (b *logBuffer) String() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.buf.String()
}

// newTestLogger returns a logger at debug level that writes text records to
// the returned buffer.
func newTestLogger() (*slog.Logger, *logBuffer) {
	buf := &logBuffer{}
	h := slog.NewTextHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug})
	return slog.New(h), buf
}
