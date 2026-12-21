package tracker_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"apontador/internal/domain"
	"apontador/internal/tracker"
)

// States the system-triggered use cases must handle. Each setup leaves the
// clock where the last command ran.

func stateNoTimer(*testing.T, *fixture) {}

func stateRunning(t *testing.T, f *fixture) {
	f.mustStart(t, "PROJ-1") // 10:00
}

func statePaused(t *testing.T, f *fixture) {
	f.mustStart(t, "PROJ-1") // 10:00
	f.clock.Set(at(10, 5, 0))
	f.mustPause(t)
}

func stateFinished(t *testing.T, f *fixture) {
	f.mustStart(t, "PROJ-1") // 10:00
	f.clock.Set(at(10, 5, 0))
	f.mustFinish(t)
}

// lastSegment returns the last segment of the only stored timer.
func (f *fixture) lastSegment(t *testing.T) domain.Segment {
	t.Helper()
	stored := f.repo.stored()
	if len(stored) != 1 {
		t.Fatalf("stored timers = %d, want 1", len(stored))
	}
	segs := stored[0].Segments
	return segs[len(segs)-1]
}

func (f *fixture) setHeartbeat(t *testing.T, when time.Time) {
	t.Helper()
	if err := f.repo.SetHeartbeat(context.Background(), when); err != nil {
		t.Fatalf("SetHeartbeat: %v", err)
	}
}

func assertSegmentClosed(t *testing.T, seg domain.Segment, wantEnd time.Time, wantReason domain.EndReason) {
	t.Helper()
	if seg.IsOpen() || !seg.EndedAt.Equal(wantEnd) || seg.EndReason != wantReason {
		t.Fatalf("segment = %+v, want closed at %v with reason %q", seg, wantEnd, wantReason)
	}
}

func assertHeartbeat(t *testing.T, r *fakeRepo, want time.Time) {
	t.Helper()
	if !r.hasHeartbeat || !r.heartbeat.Equal(want) {
		t.Fatalf("heartbeat = %v (stored %v), want %v", r.heartbeat, r.hasHeartbeat, want)
	}
}

// RN-07: the idle time is not counted; the segment closes at the last input.
func TestService_PauseForIdle_DiscountsIdleTime(t *testing.T) {
	tests := []struct {
		name         string
		lastActivity time.Time
	}{
		{name: "whole second", lastActivity: at(10, 20, 0)},
		{name: "fractional second is truncated", lastActivity: at(10, 20, 0).Add(700 * time.Millisecond)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()
			f.mustStart(t, "PROJ-1") // 10:00
			f.clock.Set(at(10, 25, 0))

			if err := f.svc.PauseForIdle(context.Background(), tt.lastActivity); err != nil {
				t.Fatalf("PauseForIdle: %v", err)
			}

			assertSegmentClosed(t, f.lastSegment(t), at(10, 20, 0), domain.EndIdle)
			snap := f.mustActive(t)
			if snap.Status != domain.StatusPaused || snap.ElapsedSeconds != 1200 {
				t.Fatalf("snapshot = %+v, want paused with 1200 s", snap)
			}
		})
	}
}

// RN-07: never before the start of the open segment.
func TestService_PauseForIdle_ClampsToSegmentStart(t *testing.T) {
	tests := []struct {
		name         string
		setup        func(*testing.T, *fixture)
		lastActivity time.Time
		wantEnd      time.Time
		wantElapsed  int64
	}{
		{
			name:         "first segment",
			setup:        stateRunning, // open since 10:00
			lastActivity: at(9, 50, 0),
			wantEnd:      at(10, 0, 0),
			wantElapsed:  0,
		},
		{
			name: "resumed segment",
			setup: func(t *testing.T, f *fixture) {
				statePaused(t, f) // 10:00–10:05
				f.clock.Set(at(10, 10, 0))
				f.mustResume(t) // open since 10:10
			},
			lastActivity: at(10, 7, 0),
			wantEnd:      at(10, 10, 0),
			wantElapsed:  300,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()
			tt.setup(t, f)
			f.clock.Set(at(10, 16, 0))

			if err := f.svc.PauseForIdle(context.Background(), tt.lastActivity); err != nil {
				t.Fatalf("PauseForIdle: %v", err)
			}

			assertSegmentClosed(t, f.lastSegment(t), tt.wantEnd, domain.EndIdle)
			if got := f.mustActive(t).ElapsedSeconds; got != tt.wantElapsed {
				t.Fatalf("ElapsedSeconds = %d, want %d", got, tt.wantElapsed)
			}
		})
	}
}

func TestService_PauseForIdle_FutureActivityUsesNow(t *testing.T) {
	f := newFixture()
	f.mustStart(t, "PROJ-1") // 10:00
	f.clock.Set(at(10, 10, 0))
	f.notifier.reset()

	if err := f.svc.PauseForIdle(context.Background(), at(10, 15, 0)); err != nil {
		t.Fatalf("PauseForIdle: %v", err)
	}

	assertSegmentClosed(t, f.lastSegment(t), at(10, 10, 0), domain.EndIdle)
	if len(f.notifier.idle) != 1 || f.notifier.idle[0].IdleSeconds != 0 {
		t.Fatalf("IdlePaused = %+v, want one with 0 idle seconds", f.notifier.idle)
	}
}

// A clock set back before the open segment closes it at its start, with a
// non-negative idle time, instead of failing.
func TestService_PauseForIdle_ClockBehindSegmentStart(t *testing.T) {
	f := newFixture()
	f.mustStart(t, "PROJ-1") // 10:00
	f.clock.Set(at(9, 0, 0))
	f.notifier.reset()

	if err := f.svc.PauseForIdle(context.Background(), at(8, 55, 0)); err != nil {
		t.Fatalf("PauseForIdle: %v", err)
	}

	assertSegmentClosed(t, f.lastSegment(t), at(10, 0, 0), domain.EndIdle)
	if len(f.notifier.idle) != 1 || f.notifier.idle[0].IdleSeconds != 0 {
		t.Fatalf("IdlePaused = %+v, want one with 0 idle seconds", f.notifier.idle)
	}
}

// RN-08: the frontend gets the new state first, then the idle notice.
func TestService_PauseForIdle_NotifiesIdlePaused(t *testing.T) {
	f := newFixture()
	started := f.mustStart(t, "PROJ-1") // 10:00
	f.clock.Set(at(10, 25, 0))
	f.notifier.reset()

	if err := f.svc.PauseForIdle(context.Background(), at(10, 20, 0)); err != nil {
		t.Fatalf("PauseForIdle: %v", err)
	}

	if want := []string{"TimerChanged", "IdlePaused"}; !slices.Equal(f.notifier.order, want) {
		t.Fatalf("notifications = %v, want %v", f.notifier.order, want)
	}
	assertSnapshot(t, f.notifier.changed[0], tracker.Snapshot{
		Active:         true,
		TimerID:        started.TimerID,
		CardKey:        "PROJ-1",
		Status:         domain.StatusPaused,
		ElapsedSeconds: 1200,
		LastEndReason:  domain.EndIdle,
	})
	got := f.notifier.idle[0]
	if got.CardKey != "PROJ-1" || !got.PausedAt.Equal(at(10, 20, 0)) || got.IdleSeconds != 300 {
		t.Fatalf("IdlePaused = %+v, want {PROJ-1 %v 300}", got, at(10, 20, 0))
	}
}

func TestService_PauseForIdle_WhenNotRunning_DoesNothing(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*testing.T, *fixture)
	}{
		{name: "no timer", setup: stateNoTimer},
		{name: "paused", setup: statePaused},
		{name: "finished", setup: stateFinished},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()
			tt.setup(t, f)
			f.clock.Set(at(11, 0, 0))
			before := f.repo.stored()
			f.notifier.reset()

			if err := f.svc.PauseForIdle(context.Background(), at(10, 50, 0)); err != nil {
				t.Fatalf("PauseForIdle: %v", err)
			}

			assertStoredUnchanged(t, before, f.repo.stored())
			assertNotifications(t, f.notifier, 0)
		})
	}
}

// RN-10: the heartbeat records the current instant.
func TestService_Heartbeat_StoresNow(t *testing.T) {
	tests := []struct {
		name string
		now  time.Time
		want time.Time
	}{
		{name: "whole second", now: at(10, 0, 30), want: at(10, 0, 30)},
		{name: "fractional second is truncated", now: at(10, 0, 30).Add(400 * time.Millisecond), want: at(10, 0, 30)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()
			f.clock.Set(tt.now)

			if err := f.svc.Heartbeat(context.Background()); err != nil {
				t.Fatalf("Heartbeat: %v", err)
			}

			assertHeartbeat(t, f.repo, tt.want)
			assertNotifications(t, f.notifier, 0)
		})
	}
}

// RN-10: after a crash, the orphan open segment closes at the last heartbeat.
func TestService_Recover_ClosesOpenSegmentAtHeartbeat(t *testing.T) {
	f := newFixture()
	started := f.mustStart(t, "PROJ-1") // 10:00
	f.setHeartbeat(t, at(10, 42, 30))
	f.clock.Set(at(15, 0, 0)) // the app is reopened hours later
	f.notifier.reset()

	if err := f.svc.Recover(context.Background()); err != nil {
		t.Fatalf("Recover: %v", err)
	}

	assertSegmentClosed(t, f.lastSegment(t), at(10, 42, 30), domain.EndRecovery)
	assertNotifications(t, f.notifier, 1)
	assertSnapshot(t, f.notifier.changed[0], tracker.Snapshot{
		Active:         true,
		TimerID:        started.TimerID,
		CardKey:        "PROJ-1",
		Status:         domain.StatusPaused,
		ElapsedSeconds: 2550,
		LastEndReason:  domain.EndRecovery,
	})
}

func TestService_Recover_ClampsEndToSegmentAndNow(t *testing.T) {
	resumed := func(t *testing.T, f *fixture) {
		statePaused(t, f) // 10:00–10:05
		f.clock.Set(at(10, 10, 0))
		f.mustResume(t) // open since 10:10
	}

	tests := []struct {
		name      string
		setup     func(*testing.T, *fixture)
		heartbeat *time.Time
		now       time.Time
		wantEnd   time.Time
	}{
		{name: "stale heartbeat before the segment", setup: stateRunning, heartbeat: ptr(at(9, 0, 0)), now: at(15, 0, 0), wantEnd: at(10, 0, 0)},
		{name: "heartbeat before the resumed segment", setup: resumed, heartbeat: ptr(at(10, 7, 0)), now: at(15, 0, 0), wantEnd: at(10, 10, 0)},
		{name: "heartbeat after now", setup: stateRunning, heartbeat: ptr(at(16, 0, 0)), now: at(15, 0, 0), wantEnd: at(15, 0, 0)},
		{name: "no heartbeat closes at the segment start", setup: stateRunning, heartbeat: nil, now: at(15, 0, 0), wantEnd: at(10, 0, 0)},
		{name: "fractional heartbeat is truncated", setup: stateRunning, heartbeat: ptr(at(10, 30, 0).Add(900 * time.Millisecond)), now: at(15, 0, 0), wantEnd: at(10, 30, 0)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()
			tt.setup(t, f)
			if tt.heartbeat != nil {
				f.setHeartbeat(t, *tt.heartbeat)
			}
			f.clock.Set(tt.now)

			if err := f.svc.Recover(context.Background()); err != nil {
				t.Fatalf("Recover: %v", err)
			}

			assertSegmentClosed(t, f.lastSegment(t), tt.wantEnd, domain.EndRecovery)
		})
	}
}

func TestService_Recover_WhenPausedOrNone_DoesNothing(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*testing.T, *fixture)
	}{
		{name: "no timer", setup: stateNoTimer},
		{name: "paused", setup: statePaused},
		{name: "finished", setup: stateFinished},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()
			tt.setup(t, f)
			f.setHeartbeat(t, at(10, 30, 0))
			f.clock.Set(at(15, 0, 0))
			before := f.repo.stored()
			f.notifier.reset()

			if err := f.svc.Recover(context.Background()); err != nil {
				t.Fatalf("Recover: %v", err)
			}

			assertStoredUnchanged(t, before, f.repo.stored())
			assertNotifications(t, f.notifier, 0)
		})
	}
}

// RN-11: closing the app pauses the running timer, without notifying.
func TestService_Shutdown_PausesRunningTimer(t *testing.T) {
	f := newFixture()
	f.mustStart(t, "PROJ-1") // 10:00
	f.clock.Set(at(12, 0, 0))
	f.notifier.reset()

	if err := f.svc.Shutdown(context.Background()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	assertSegmentClosed(t, f.lastSegment(t), at(12, 0, 0), domain.EndShutdown)
	if snap := f.mustActive(t); snap.Status != domain.StatusPaused {
		t.Fatalf("Status = %q, want paused", snap.Status)
	}
	assertHeartbeat(t, f.repo, at(12, 0, 0))
	assertNotifications(t, f.notifier, 0)
}

func TestService_Shutdown_WithoutRunningTimer_OnlyStoresHeartbeat(t *testing.T) {
	tests := []struct {
		name  string
		setup func(*testing.T, *fixture)
	}{
		{name: "no timer", setup: stateNoTimer},
		{name: "paused", setup: statePaused},
		{name: "finished", setup: stateFinished},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()
			tt.setup(t, f)
			f.clock.Set(at(12, 0, 0))
			before := f.repo.stored()
			f.notifier.reset()

			if err := f.svc.Shutdown(context.Background()); err != nil {
				t.Fatalf("Shutdown: %v", err)
			}

			assertStoredUnchanged(t, before, f.repo.stored())
			assertHeartbeat(t, f.repo, at(12, 0, 0))
			assertNotifications(t, f.notifier, 0)
		})
	}
}

// When pausing fails at shutdown, the heartbeat is still stored so that
// Recover can close the segment on the next start.
func TestService_Shutdown_StoresHeartbeatEvenIfPauseFails(t *testing.T) {
	errBoom := errors.New("disk on fire")

	for _, op := range []string{opActiveTimer, opSaveTimer} {
		t.Run(op, func(t *testing.T) {
			f := newFixture()
			stateRunning(t, f)
			f.clock.Set(at(12, 0, 0))
			f.repo.failOn(op, errBoom)

			err := f.svc.Shutdown(context.Background())

			if !errors.Is(err, errBoom) {
				t.Fatalf("Shutdown error = %v, want it to wrap the repository error", err)
			}
			assertHeartbeat(t, f.repo, at(12, 0, 0))
		})
	}
}

func TestService_Resilience_RepositoryErrorIsWrappedAndNotNotified(t *testing.T) {
	errBoom := errors.New("disk on fire")
	runPauseForIdle := func(s *tracker.Service) error { return s.PauseForIdle(context.Background(), at(10, 20, 0)) }
	runHeartbeat := func(s *tracker.Service) error { return s.Heartbeat(context.Background()) }
	runRecover := func(s *tracker.Service) error { return s.Recover(context.Background()) }
	runShutdown := func(s *tracker.Service) error { return s.Shutdown(context.Background()) }

	tests := []struct {
		name string
		op   string
		run  func(*tracker.Service) error
	}{
		{name: "PauseForIdle/ActiveTimer", op: opActiveTimer, run: runPauseForIdle},
		{name: "PauseForIdle/SaveTimer", op: opSaveTimer, run: runPauseForIdle},
		{name: "Heartbeat/SetHeartbeat", op: opSetHeartbeat, run: runHeartbeat},
		{name: "Recover/ActiveTimer", op: opActiveTimer, run: runRecover},
		{name: "Recover/Heartbeat", op: opHeartbeat, run: runRecover},
		{name: "Recover/SaveTimer", op: opSaveTimer, run: runRecover},
		{name: "Shutdown/SetHeartbeat", op: opSetHeartbeat, run: runShutdown},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()
			stateRunning(t, f)
			f.setHeartbeat(t, at(10, 15, 0))
			f.clock.Set(at(10, 25, 0))
			f.notifier.reset()
			f.repo.failOn(tt.op, errBoom)

			err := tt.run(f.svc)

			if !errors.Is(err, errBoom) {
				t.Fatalf("error = %v, want it to wrap the repository error", err)
			}
			if err.Error() == errBoom.Error() {
				t.Errorf("error %q has no context, want it wrapped", err)
			}
			assertNotifications(t, f.notifier, 0)
		})
	}
}

func ptr[T any](v T) *T {
	return &v
}
