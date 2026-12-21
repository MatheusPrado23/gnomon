package desktop

import "apontador/internal/tracker"

// Event names sent to the frontend (docs/arquitetura.md §8).
const (
	EventTimerChanged = "timer:changed"
	EventIdlePaused   = "timer:idle-paused"
)

// EventEmitter sends an event to the frontend. The Wails adapter lives in
// package main.
type EventEmitter interface {
	Emit(name string, data any)
}

// Notifier implements tracker.Notifier by emitting the DTOs as events.
type Notifier struct {
	em EventEmitter
}

// NewNotifier returns a Notifier that emits through em.
func NewNotifier(em EventEmitter) *Notifier {
	return &Notifier{em: em}
}

var _ tracker.Notifier = (*Notifier)(nil)

// TimerChanged emits EventTimerChanged with the snapshot as an ActiveTimer.
func (n *Notifier) TimerChanged(s tracker.Snapshot) {
	n.em.Emit(EventTimerChanged, toActiveTimer(s))
}

// IdlePaused emits EventIdlePaused with the pause as an IdlePausedEvent.
func (n *Notifier) IdlePaused(p tracker.IdlePause) {
	n.em.Emit(EventIdlePaused, toIdlePausedEvent(p))
}
