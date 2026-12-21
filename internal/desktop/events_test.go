package desktop_test

import (
	"reflect"
	"testing"

	"apontador/internal/desktop"
	"apontador/internal/domain"
	"apontador/internal/tracker"
)

func assertEmitted(t *testing.T, em *fakeEmitter, want []emitted) {
	t.Helper()
	if !reflect.DeepEqual(em.events, want) {
		t.Errorf("emitted = %+v, want %+v", em.events, want)
	}
}

func TestNotifier_EmitsTimerChanged(t *testing.T) {
	if desktop.EventTimerChanged != "timer:changed" {
		t.Fatalf("EventTimerChanged = %q, want \"timer:changed\"", desktop.EventTimerChanged)
	}
	tests := []struct {
		name string
		snap tracker.Snapshot
		want desktop.ActiveTimer
	}{
		{
			name: "running",
			snap: tracker.Snapshot{Active: true, TimerID: 3, CardKey: "PROJ-9", Status: domain.StatusRunning, ElapsedSeconds: 42, RunningSince: at(9, 59, 18)},
			want: desktop.ActiveTimer{Active: true, TimerID: 3, CardKey: "PROJ-9", Status: "running", ElapsedSeconds: 42, RunningSince: at(9, 59, 18).Unix()},
		},
		{
			name: "recovered after a crash",
			snap: tracker.Snapshot{Active: true, TimerID: 3, CardKey: "PROJ-9", Status: domain.StatusPaused, ElapsedSeconds: 600, LastEndReason: domain.EndRecovery},
			want: desktop.ActiveTimer{Active: true, TimerID: 3, CardKey: "PROJ-9", Status: "paused", ElapsedSeconds: 600, LastEndReason: "recovery"},
		},
		{
			name: "no active timer",
			snap: tracker.Snapshot{},
			want: desktop.ActiveTimer{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			em := &fakeEmitter{}
			var n tracker.Notifier = desktop.NewNotifier(em)

			n.TimerChanged(tt.snap)

			assertEmitted(t, em, []emitted{{name: "timer:changed", data: tt.want}})
		})
	}
}

// RN-08: the event carries what the idle banner shows.
func TestNotifier_EmitsIdlePaused(t *testing.T) {
	if desktop.EventIdlePaused != "timer:idle-paused" {
		t.Fatalf("EventIdlePaused = %q, want \"timer:idle-paused\"", desktop.EventIdlePaused)
	}
	em := &fakeEmitter{}
	var n tracker.Notifier = desktop.NewNotifier(em)

	n.IdlePaused(tracker.IdlePause{CardKey: "PROJ-1", PausedAt: at(9, 55, 0), IdleSeconds: 300})

	assertEmitted(t, em, []emitted{{
		name: "timer:idle-paused",
		data: desktop.IdlePausedEvent{CardKey: "PROJ-1", PausedAt: 1_797_425_700, IdleSeconds: 300},
	}})
}
