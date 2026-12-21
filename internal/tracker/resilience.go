package tracker

import (
	"context"
	"errors"
	"fmt"
	"time"

	"apontador/internal/domain"
)

// Use cases triggered by the system rather than by the user: inactivity
// (RN-07, RN-08), heartbeat and crash recovery (RN-10) and app shutdown
// (RN-11). See ADR-0006 and ADR-0007.

// PauseForIdle pauses the running timer at the last user input, so the idle
// time is not counted (RN-07). The pause instant is lastActivity truncated to
// the second and clamped to [start of the open segment, now]. It notifies
// TimerChanged, then IdlePaused. Without a running timer it does nothing.
func (s *Service) PauseForIdle(ctx context.Context, lastActivity time.Time) error {
	const op = "pause for idle"
	t, seg, err := s.runningTimer(ctx, op)
	if err != nil || t == nil {
		return err
	}
	now := s.now()
	pausedAt := clamp(lastActivity.Truncate(time.Second), seg.StartedAt, now)

	if err := s.pauseAndSave(ctx, op, t, pausedAt, domain.EndIdle); err != nil {
		return err
	}
	s.changed(t, now)
	s.notifier.IdlePaused(IdlePause{
		CardKey:     t.CardKey,
		PausedAt:    pausedAt,
		IdleSeconds: max(0, int64(now.Sub(pausedAt)/time.Second)),
	})
	return nil
}

// Heartbeat stores the current instant, used by Recover after a crash.
func (s *Service) Heartbeat(ctx context.Context) error {
	if err := s.repo.SetHeartbeat(ctx, s.now()); err != nil {
		return fmt.Errorf("heartbeat: %w", err)
	}
	return nil
}

// Recover closes the open segment of a timer left running by a crash
// (RN-10). The segment ends at the last heartbeat clamped to [segment start,
// now], or at the segment start when there is no heartbeat, so no time is
// invented. It notifies TimerChanged. Without a running timer it does
// nothing.
func (s *Service) Recover(ctx context.Context) error {
	const op = "recover"
	t, seg, err := s.runningTimer(ctx, op)
	if err != nil || t == nil {
		return err
	}
	now := s.now()
	heartbeat, ok, err := s.repo.Heartbeat(ctx)
	if err != nil {
		return fmt.Errorf("%s: load heartbeat: %w", op, err)
	}
	end := seg.StartedAt
	if ok {
		end = clamp(heartbeat.Truncate(time.Second), seg.StartedAt, now)
	}

	if err := s.pauseAndSave(ctx, op, t, end, domain.EndRecovery); err != nil {
		return err
	}
	s.changed(t, now)
	return nil
}

// Shutdown pauses the running timer at now with reason shutdown (RN-11) and
// always stores the heartbeat, even if pausing failed, so that Recover can
// still close the segment on the next start. It does not notify: the app is
// closing.
func (s *Service) Shutdown(ctx context.Context) error {
	const op = "shutdown"
	now := s.now()

	pauseErr := s.pauseIfRunning(ctx, op, now, domain.EndShutdown)

	var heartbeatErr error
	if err := s.repo.SetHeartbeat(ctx, now); err != nil {
		heartbeatErr = fmt.Errorf("%s: store heartbeat: %w", op, err)
	}
	return errors.Join(pauseErr, heartbeatErr)
}

// runningTimer returns the running timer and its open segment, or a nil
// timer when no timer is running.
func (s *Service) runningTimer(ctx context.Context, op string) (*domain.Timer, domain.Segment, error) {
	t, err := s.repo.ActiveTimer(ctx)
	if err != nil {
		return nil, domain.Segment{}, fmt.Errorf("%s: load active timer: %w", op, err)
	}
	if t == nil || t.Status != domain.StatusRunning {
		return nil, domain.Segment{}, nil
	}
	seg, open := t.OpenSegment()
	if !open {
		return nil, domain.Segment{}, nil
	}
	return t, seg, nil
}

// pauseIfRunning pauses the running timer, if any, at now (never before its
// open segment) and saves it, without notifying.
func (s *Service) pauseIfRunning(ctx context.Context, op string, now time.Time, reason domain.EndReason) error {
	t, seg, err := s.runningTimer(ctx, op)
	if err != nil || t == nil {
		return err
	}
	return s.pauseAndSave(ctx, op, t, clamp(now, seg.StartedAt, now), reason)
}

func (s *Service) pauseAndSave(ctx context.Context, op string, t *domain.Timer, at time.Time, reason domain.EndReason) error {
	if err := t.Pause(at, reason); err != nil {
		return fmt.Errorf("%s: %w", op, err)
	}
	if err := s.repo.SaveTimer(ctx, t); err != nil {
		return fmt.Errorf("%s: save timer: %w", op, err)
	}
	return nil
}

// clamp limits x to [lo, hi]. If the bounds are inverted (a clock set back
// before lo), lo wins: a segment never ends before it starts.
func clamp(x, lo, hi time.Time) time.Time {
	if x.After(hi) {
		x = hi
	}
	if x.Before(lo) {
		x = lo
	}
	return x
}
