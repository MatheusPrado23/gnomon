package domain

import (
	"fmt"
	"time"
)

// TimerStatus is the state of a Timer (see the state machine in
// docs/arquitetura.md §4).
type TimerStatus string

const (
	StatusRunning  TimerStatus = "running"
	StatusPaused   TimerStatus = "paused"
	StatusFinished TimerStatus = "finished"
)

// EndReason tells why a segment was closed.
type EndReason string

const (
	EndPause    EndReason = "pause"    // pause button
	EndIdle     EndReason = "idle"     // inactivity or suspend
	EndFinish   EndReason = "finish"   // finish button
	EndSwitch   EndReason = "switch"   // another card was started
	EndRecovery EndReason = "recovery" // the app crashed while running
	EndShutdown EndReason = "shutdown" // the app was closed while running
)

// isPauseReason reports whether r may close a segment through Pause.
func isPauseReason(r EndReason) bool {
	switch r {
	case EndPause, EndIdle, EndRecovery, EndShutdown:
		return true
	}
	return false
}

// isFinishReason reports whether r may close a segment through Finish.
func isFinishReason(r EndReason) bool {
	return r == EndFinish || r == EndSwitch
}

// Segment is a continuous stretch of work inside a Timer.
type Segment struct {
	ID        int64
	StartedAt time.Time
	EndedAt   time.Time // zero while open
	EndReason EndReason // empty while open
}

// IsOpen reports whether the segment is still being timed.
func (s Segment) IsOpen() bool {
	return s.EndedAt.IsZero()
}

// DurationSeconds returns the segment length in whole seconds (RN-06). An
// open segment counts until now; the result is never negative.
func (s Segment) DurationSeconds(now time.Time) int64 {
	end := s.EndedAt
	if s.IsOpen() {
		end = now.Truncate(time.Second)
	}
	d := end.Sub(s.StartedAt)
	if d < 0 {
		return 0
	}
	return int64(d / time.Second)
}

// Timer is one round of work on a card, from start to finish (ADR-0004). Its
// fields are exported for persistence; change its state only through the
// methods. A failed transition leaves the timer untouched.
type Timer struct {
	ID         int64
	CardKey    CardKey
	Status     TimerStatus
	StartedAt  time.Time
	FinishedAt time.Time // zero until finished
	Segments   []Segment
}

// StartTimer returns a running timer for key with one segment open at at.
func StartTimer(key CardKey, at time.Time) *Timer {
	at = at.Truncate(time.Second)
	return &Timer{
		CardKey:   key,
		Status:    StatusRunning,
		StartedAt: at,
		Segments:  []Segment{{StartedAt: at}},
	}
}

// Pause closes the open segment at at with reason, which must be pause, idle,
// recovery or shutdown, and moves the timer to paused (RN-05).
func (t *Timer) Pause(at time.Time, reason EndReason) error {
	at = at.Truncate(time.Second)
	i, open := t.openIndex()
	if t.Status != StatusRunning || !open {
		return fmt.Errorf("pause %s timer: %w", t.Status, ErrNotRunning)
	}
	if !isPauseReason(reason) {
		return fmt.Errorf("pause with reason %q: %w", reason, ErrInvalidReason)
	}
	if start := t.Segments[i].StartedAt; at.Before(start) {
		return fmt.Errorf("pause at %s before segment start %s: %w", at, start, ErrTimeOutOfOrder)
	}

	t.closeSegment(i, at, reason)
	t.Status = StatusPaused
	return nil
}

// Resume opens a new segment at at and moves the timer to running (RN-05).
func (t *Timer) Resume(at time.Time) error {
	at = at.Truncate(time.Second)
	if t.Status != StatusPaused {
		return fmt.Errorf("resume %s timer: %w", t.Status, ErrNotPaused)
	}
	if last := t.lastInstant(); at.Before(last) {
		return fmt.Errorf("resume at %s before last segment end %s: %w", at, last, ErrTimeOutOfOrder)
	}

	t.Segments = append(t.Segments, Segment{StartedAt: at})
	t.Status = StatusRunning
	return nil
}

// Finish ends the timer at at with reason, which must be finish or switch. A
// running timer has its open segment closed with reason; a paused timer keeps
// its segments as they are (RN-05).
func (t *Timer) Finish(at time.Time, reason EndReason) error {
	at = at.Truncate(time.Second)
	if t.Status == StatusFinished {
		return fmt.Errorf("finish timer: %w", ErrAlreadyFinished)
	}
	if !isFinishReason(reason) {
		return fmt.Errorf("finish with reason %q: %w", reason, ErrInvalidReason)
	}
	if last := t.lastInstant(); at.Before(last) {
		return fmt.Errorf("finish at %s before last recorded instant %s: %w", at, last, ErrTimeOutOfOrder)
	}

	if i, open := t.openIndex(); open {
		t.closeSegment(i, at, reason)
	}
	t.FinishedAt = at
	t.Status = StatusFinished
	return nil
}

// ElapsedSeconds returns the sum of all segment durations, counting an open
// segment until now.
func (t *Timer) ElapsedSeconds(now time.Time) int64 {
	var total int64
	for _, s := range t.Segments {
		total += s.DurationSeconds(now)
	}
	return total
}

// OpenSegment returns the segment being timed, if any.
func (t *Timer) OpenSegment() (Segment, bool) {
	i, open := t.openIndex()
	if !open {
		return Segment{}, false
	}
	return t.Segments[i], true
}

// LastEndReason returns the reason of the most recently closed segment, or
// "" when no segment has been closed yet.
func (t *Timer) LastEndReason() EndReason {
	for i := len(t.Segments) - 1; i >= 0; i-- {
		if !t.Segments[i].IsOpen() {
			return t.Segments[i].EndReason
		}
	}
	return ""
}

// openIndex returns the index of the open segment, which is always the last.
func (t *Timer) openIndex() (int, bool) {
	i := len(t.Segments) - 1
	if i < 0 || !t.Segments[i].IsOpen() {
		return 0, false
	}
	return i, true
}

// lastInstant is the earliest instant the next transition may use: the start
// of the open segment, else the end of the last segment, else the timer start.
func (t *Timer) lastInstant() time.Time {
	i := len(t.Segments) - 1
	if i < 0 {
		return t.StartedAt
	}
	if s := t.Segments[i]; s.IsOpen() {
		return s.StartedAt
	}
	return t.Segments[i].EndedAt
}

func (t *Timer) closeSegment(i int, at time.Time, reason EndReason) {
	t.Segments[i].EndedAt = at
	t.Segments[i].EndReason = reason
}
