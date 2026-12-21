package desktop

import (
	"context"
	"log/slog"
	"time"
)

// IdleBridge implements idle.Handler (without importing idle) by forwarding
// the monitor's callbacks to the tracker (docs/arquitetura.md §7.2). The
// monitor's goroutine has no one to return an error to, so errors are
// logged.
type IdleBridge struct {
	tr  Tracker
	log *slog.Logger
}

// NewIdleBridge returns an IdleBridge. A nil log discards the errors.
func NewIdleBridge(tr Tracker, log *slog.Logger) *IdleBridge {
	return &IdleBridge{tr: tr, log: orDiscard(log)}
}

// OnIdle pauses the running timer at lastActivity, so the idle time is not
// counted (RN-07, RN-09).
func (b *IdleBridge) OnIdle(lastActivity time.Time) {
	if err := b.tr.PauseForIdle(context.Background(), lastActivity); err != nil {
		b.log.Error("pause for idle failed", "lastActivity", lastActivity, "error", err)
	}
}

// OnHeartbeat records the heartbeat (RN-10). The tracker reads the instant
// from its own clock, so now is not used.
func (b *IdleBridge) OnHeartbeat(now time.Time) {
	if err := b.tr.Heartbeat(context.Background()); err != nil {
		b.log.Error("heartbeat failed", "error", err)
	}
}
