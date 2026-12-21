package tracker

import (
	"context"
	"fmt"
	"time"

	"apontador/internal/clock"
	"apontador/internal/domain"
)

// Service runs the timer use cases and keeps at most one active timer in the
// whole system (RN-02). Every successful command notifies TimerChanged exactly
// once with the snapshot it returns; failed commands do not notify.
type Service struct {
	repo     Repository
	clock    clock.Clock
	notifier Notifier
}

// NewService returns a Service backed by repo, clk and n.
func NewService(repo Repository, clk clock.Clock, n Notifier) *Service {
	return &Service{repo: repo, clock: clk, notifier: n}
}

// Start begins tracking the card rawKey (RN-01, RN-03, RN-04):
//   - the same card running is an error (ErrAlreadyRunning);
//   - the same card paused is resumed;
//   - another active card is finished with reason switch, then a new timer
//     is created for rawKey.
func (s *Service) Start(ctx context.Context, rawKey string) (Snapshot, error) {
	key, err := domain.ParseCardKey(rawKey)
	if err != nil {
		return Snapshot{}, fmt.Errorf("start: %w", err)
	}
	active, err := s.repo.ActiveTimer(ctx)
	if err != nil {
		return Snapshot{}, fmt.Errorf("start: load active timer: %w", err)
	}
	now := s.now()

	if active != nil {
		if active.CardKey == key {
			if active.Status == domain.StatusRunning {
				return Snapshot{}, fmt.Errorf("start %s: %w", key, ErrAlreadyRunning)
			}
			return s.apply(ctx, "start", active, now, func(t *domain.Timer) error {
				return t.Resume(now)
			})
		}
		if err := active.Finish(now, domain.EndSwitch); err != nil {
			return Snapshot{}, fmt.Errorf("start: finish %s: %w", active.CardKey, err)
		}
		if err := s.repo.SaveTimer(ctx, active); err != nil {
			return Snapshot{}, fmt.Errorf("start: save timer: %w", err)
		}
	}

	if err := s.repo.EnsureCard(ctx, key, now); err != nil {
		return Snapshot{}, fmt.Errorf("start: ensure card: %w", err)
	}
	t := domain.StartTimer(key, now)
	if err := s.repo.CreateTimer(ctx, t); err != nil {
		return Snapshot{}, fmt.Errorf("start: create timer: %w", err)
	}
	return s.changed(t, now), nil
}

// Pause pauses the running timer with reason pause.
func (s *Service) Pause(ctx context.Context) (Snapshot, error) {
	return s.onActive(ctx, "pause", func(t *domain.Timer, now time.Time) error {
		return t.Pause(now, domain.EndPause)
	})
}

// Resume resumes the paused timer.
func (s *Service) Resume(ctx context.Context) (Snapshot, error) {
	return s.onActive(ctx, "resume", func(t *domain.Timer, now time.Time) error {
		return t.Resume(now)
	})
}

// Finish finishes the active timer with reason finish and returns its final
// snapshot (Active false, Status finished, total elapsed).
func (s *Service) Finish(ctx context.Context) (Snapshot, error) {
	return s.onActive(ctx, "finish", func(t *domain.Timer, now time.Time) error {
		return t.Finish(now, domain.EndFinish)
	})
}

// Active returns the snapshot of the active timer, or Snapshot{} if none. It
// is a query and does not notify.
func (s *Service) Active(ctx context.Context) (Snapshot, error) {
	t, err := s.repo.ActiveTimer(ctx)
	if err != nil {
		return Snapshot{}, fmt.Errorf("active: load active timer: %w", err)
	}
	if t == nil {
		return Snapshot{}, nil
	}
	return snapshotOf(t, s.now()), nil
}

// now reads the clock once per use case, truncated to the second (RN-06).
func (s *Service) now() time.Time {
	return s.clock.Now().Truncate(time.Second)
}

// onActive loads the active timer and applies change to it at now.
func (s *Service) onActive(ctx context.Context, op string, change func(*domain.Timer, time.Time) error) (Snapshot, error) {
	t, err := s.repo.ActiveTimer(ctx)
	if err != nil {
		return Snapshot{}, fmt.Errorf("%s: load active timer: %w", op, err)
	}
	if t == nil {
		return Snapshot{}, fmt.Errorf("%s: %w", op, ErrNoActiveTimer)
	}
	now := s.now()
	return s.apply(ctx, op, t, now, func(t *domain.Timer) error {
		return change(t, now)
	})
}

// apply runs a domain transition on t, saves it and notifies the change.
func (s *Service) apply(ctx context.Context, op string, t *domain.Timer, now time.Time, change func(*domain.Timer) error) (Snapshot, error) {
	if err := change(t); err != nil {
		return Snapshot{}, fmt.Errorf("%s: %w", op, err)
	}
	if err := s.repo.SaveTimer(ctx, t); err != nil {
		return Snapshot{}, fmt.Errorf("%s: save timer: %w", op, err)
	}
	return s.changed(t, now), nil
}

// changed notifies TimerChanged with t's snapshot at now and returns it.
func (s *Service) changed(t *domain.Timer, now time.Time) Snapshot {
	snap := snapshotOf(t, now)
	s.notifier.TimerChanged(snap)
	return snap
}

func snapshotOf(t *domain.Timer, now time.Time) Snapshot {
	snap := Snapshot{
		Active:         t.Status == domain.StatusRunning || t.Status == domain.StatusPaused,
		TimerID:        t.ID,
		CardKey:        t.CardKey,
		Status:         t.Status,
		ElapsedSeconds: t.ElapsedSeconds(now),
		LastEndReason:  t.LastEndReason(),
	}
	if seg, open := t.OpenSegment(); open && t.Status == domain.StatusRunning {
		snap.RunningSince = seg.StartedAt
	}
	return snap
}
