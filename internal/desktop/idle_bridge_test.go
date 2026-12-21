package desktop_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"apontador/internal/desktop"
	"apontador/internal/idle"
)

// The composition root passes the bridge to idle.NewMonitor. Importing idle
// here (test code only) checks that at compile time; production code in
// desktop does not import idle.
var _ idle.Handler = (*desktop.IdleBridge)(nil)

func TestIdleBridge_ForwardsToTracker(t *testing.T) {
	tr := newFakeTracker()
	logger, logs := newTestLogger()
	b := desktop.NewIdleBridge(tr, logger)

	b.OnIdle(at(9, 55, 0))
	b.OnHeartbeat(at(10, 0, 0))

	if want := []string{opPauseForIdle, opHeartbeat}; !slices.Equal(tr.calls, want) {
		t.Errorf("tracker calls = %v, want %v", tr.calls, want)
	}
	if want := []time.Time{at(9, 55, 0)}; !slices.EqualFunc(tr.lastActivity, want, time.Time.Equal) {
		t.Errorf("PauseForIdle got %v, want %v", tr.lastActivity, want)
	}
	if out := logs.String(); out != "" {
		t.Errorf("log = %q, want nothing", out)
	}
}

// The monitor goroutine has no one to return an error to: the bridge logs it
// and goes on.
func TestIdleBridge_LogsTrackerErrors(t *testing.T) {
	tr := newFakeTracker()
	tr.failOn(opPauseForIdle, errors.New("pause for idle: save timer: disk full"))
	tr.failOn(opHeartbeat, errors.New("heartbeat: database is locked"))
	logger, logs := newTestLogger()
	b := desktop.NewIdleBridge(tr, logger)

	b.OnIdle(at(9, 55, 0))
	b.OnHeartbeat(at(10, 0, 0))

	out := logs.String()
	for _, want := range []string{"disk full", "database is locked"} {
		if !strings.Contains(out, want) {
			t.Errorf("log = %q, want it to contain %q", out, want)
		}
	}
	if n := strings.Count(out, "level=ERROR"); n != 2 {
		t.Errorf("log has %d ERROR records, want 2:\n%s", n, out)
	}
}

func TestIdleBridge_NilLoggerDoesNotPanic(t *testing.T) {
	tr := newFakeTracker()
	tr.failOn(opPauseForIdle, errors.New("disk full"))
	tr.failOn(opHeartbeat, errors.New("database is locked"))
	b := desktop.NewIdleBridge(tr, nil)

	b.OnIdle(at(9, 55, 0))
	b.OnHeartbeat(at(10, 0, 0))

	if want := []string{opPauseForIdle, opHeartbeat}; !slices.Equal(tr.calls, want) {
		t.Errorf("tracker calls = %v, want %v", tr.calls, want)
	}
}
