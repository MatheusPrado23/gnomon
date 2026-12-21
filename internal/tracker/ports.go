// Package tracker holds the use cases of the time tracker. It defines the
// ports it needs (Repository, Notifier), which storage and desktop implement
// (ADR-0008: interfaces live with the consumer).
package tracker

import (
	"context"
	"time"

	"apontador/internal/domain"
)

// Repository persists cards, timers, segments and the heartbeat.
type Repository interface {
	// ActiveTimer returns the running or paused timer, or nil, nil if none.
	ActiveTimer(ctx context.Context) (*domain.Timer, error)
	// EnsureCard records the card if it does not exist yet. Idempotent.
	EnsureCard(ctx context.Context, key domain.CardKey, at time.Time) error
	// CreateTimer inserts t and its segments, assigning t.ID and the
	// segment IDs.
	CreateTimer(ctx context.Context, t *domain.Timer) error
	// SaveTimer atomically stores t's status, finished time and segments,
	// both new and changed.
	SaveTimer(ctx context.Context, t *domain.Timer) error
	// SegmentsOverlapping returns the segments that intersect p.
	SegmentsOverlapping(ctx context.Context, p domain.Period) ([]domain.SegmentRef, error)
	// FinishedTimers returns at most limit finished timers with more than 0 s,
	// the most recently finished first.
	FinishedTimers(ctx context.Context, limit int) ([]domain.FinishedTimer, error)
	// Heartbeat returns the last stored heartbeat, if any.
	Heartbeat(ctx context.Context) (time.Time, bool, error)
	// SetHeartbeat stores at as the last heartbeat.
	SetHeartbeat(ctx context.Context, at time.Time) error
}

// Notifier tells the outside world (the frontend) about state changes.
type Notifier interface {
	TimerChanged(s Snapshot)
	IdlePaused(p IdlePause)
}

// Snapshot is the state of a timer at a given instant. The zero value means
// "no active timer".
type Snapshot struct {
	Active         bool // running or paused
	TimerID        int64
	CardKey        domain.CardKey
	Status         domain.TimerStatus
	ElapsedSeconds int64
	RunningSince   time.Time // start of the open segment; zero unless running
	LastEndReason  domain.EndReason
}

// IdlePause describes a pause caused by inactivity (RN-07, RN-08).
type IdlePause struct {
	CardKey     domain.CardKey
	PausedAt    time.Time
	IdleSeconds int64
}
