package tracker_test

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"apontador/internal/domain"
	"apontador/internal/tracker"
)

// Repository method names, used to inject errors.
const (
	opActiveTimer         = "ActiveTimer"
	opEnsureCard          = "EnsureCard"
	opCreateTimer         = "CreateTimer"
	opSaveTimer           = "SaveTimer"
	opSegmentsOverlapping = "SegmentsOverlapping"
	opFinishedTimers      = "FinishedTimers"
	opHeartbeat           = "Heartbeat"
	opSetHeartbeat        = "SetHeartbeat"
)

var errUnknownTimer = errors.New("fake repo: unknown timer")

type ensuredCard struct {
	Key domain.CardKey
	At  time.Time
}

// fakeRepo is an in-memory tracker.Repository. Like a real database, it
// stores and returns deep copies, so the service cannot rely on sharing
// memory with it.
type fakeRepo struct {
	timers        map[int64]*domain.Timer
	nextTimerID   int64
	nextSegmentID int64
	ensured       []ensuredCard
	heartbeat     time.Time
	hasHeartbeat  bool
	failures      map[string]error
	// periods records every period passed to SegmentsOverlapping.
	periods []domain.Period
	// cannedRefs, when not nil, is returned by SegmentsOverlapping instead
	// of the segments of the stored timers.
	cannedRefs []domain.SegmentRef
	// finished is what FinishedTimers returns, cut to the limit.
	finished []domain.FinishedTimer
	// limits records every limit passed to FinishedTimers.
	limits []int
}

var _ tracker.Repository = (*fakeRepo)(nil)

func newFakeRepo() *fakeRepo {
	return &fakeRepo{
		timers:   make(map[int64]*domain.Timer),
		failures: make(map[string]error),
	}
}

// failOn makes every later call to the method op return err.
func (r *fakeRepo) failOn(op string, err error) {
	r.failures[op] = err
}

func (r *fakeRepo) fail(op string) error {
	return r.failures[op]
}

func cloneTimer(t *domain.Timer) *domain.Timer {
	c := *t
	c.Segments = slices.Clone(t.Segments)
	return &c
}

func isActive(t *domain.Timer) bool {
	return t.Status == domain.StatusRunning || t.Status == domain.StatusPaused
}

// assignSegmentIDs gives an ID to every segment that has none yet.
func (r *fakeRepo) assignSegmentIDs(t *domain.Timer) {
	for i := range t.Segments {
		if t.Segments[i].ID == 0 {
			r.nextSegmentID++
			t.Segments[i].ID = r.nextSegmentID
		}
	}
}

func (r *fakeRepo) ActiveTimer(ctx context.Context) (*domain.Timer, error) {
	if err := r.fail(opActiveTimer); err != nil {
		return nil, err
	}
	for _, t := range r.timers {
		if isActive(t) {
			return cloneTimer(t), nil
		}
	}
	return nil, nil
}

func (r *fakeRepo) EnsureCard(ctx context.Context, key domain.CardKey, at time.Time) error {
	if err := r.fail(opEnsureCard); err != nil {
		return err
	}
	r.ensured = append(r.ensured, ensuredCard{Key: key, At: at})
	return nil
}

func (r *fakeRepo) CreateTimer(ctx context.Context, t *domain.Timer) error {
	if err := r.fail(opCreateTimer); err != nil {
		return err
	}
	r.nextTimerID++
	t.ID = r.nextTimerID
	r.assignSegmentIDs(t)
	r.timers[t.ID] = cloneTimer(t)
	return nil
}

func (r *fakeRepo) SaveTimer(ctx context.Context, t *domain.Timer) error {
	if err := r.fail(opSaveTimer); err != nil {
		return err
	}
	if _, ok := r.timers[t.ID]; !ok {
		return fmt.Errorf("save timer %d: %w", t.ID, errUnknownTimer)
	}
	r.assignSegmentIDs(t)
	r.timers[t.ID] = cloneTimer(t)
	return nil
}

func (r *fakeRepo) SegmentsOverlapping(ctx context.Context, p domain.Period) ([]domain.SegmentRef, error) {
	r.periods = append(r.periods, p)
	if err := r.fail(opSegmentsOverlapping); err != nil {
		return nil, err
	}
	if r.cannedRefs != nil {
		return slices.Clone(r.cannedRefs), nil
	}
	var refs []domain.SegmentRef
	for _, t := range r.timers {
		for _, s := range t.Segments {
			if s.StartedAt.Before(p.To) && (s.IsOpen() || s.EndedAt.After(p.From)) {
				refs = append(refs, domain.SegmentRef{CardKey: t.CardKey, StartedAt: s.StartedAt, EndedAt: s.EndedAt})
			}
		}
	}
	return refs, nil
}

func (r *fakeRepo) FinishedTimers(ctx context.Context, limit int) ([]domain.FinishedTimer, error) {
	r.limits = append(r.limits, limit)
	if err := r.fail(opFinishedTimers); err != nil {
		return nil, err
	}
	n := max(0, min(limit, len(r.finished)))
	return append([]domain.FinishedTimer{}, r.finished[:n]...), nil
}

func (r *fakeRepo) Heartbeat(ctx context.Context) (time.Time, bool, error) {
	if err := r.fail(opHeartbeat); err != nil {
		return time.Time{}, false, err
	}
	return r.heartbeat, r.hasHeartbeat, nil
}

func (r *fakeRepo) SetHeartbeat(ctx context.Context, at time.Time) error {
	if err := r.fail(opSetHeartbeat); err != nil {
		return err
	}
	r.heartbeat, r.hasHeartbeat = at, true
	return nil
}

// timer returns a copy of the stored timer with the given ID.
func (r *fakeRepo) timer(id int64) (*domain.Timer, bool) {
	t, ok := r.timers[id]
	if !ok {
		return nil, false
	}
	return cloneTimer(t), true
}

// stored returns copies of all stored timers, ordered by ID.
func (r *fakeRepo) stored() []*domain.Timer {
	ids := slices.SortedFunc(maps.Keys(r.timers), cmp.Compare[int64])
	out := make([]*domain.Timer, 0, len(ids))
	for _, id := range ids {
		out = append(out, cloneTimer(r.timers[id]))
	}
	return out
}

// activeCount returns how many stored timers are running or paused (RN-02:
// at most one).
func (r *fakeRepo) activeCount() int {
	n := 0
	for _, t := range r.timers {
		if isActive(t) {
			n++
		}
	}
	return n
}

// fakeNotifier records every notification in order.
type fakeNotifier struct {
	changed []tracker.Snapshot
	idle    []tracker.IdlePause
	order   []string // "TimerChanged" or "IdlePaused", in call order
}

var _ tracker.Notifier = (*fakeNotifier)(nil)

func (n *fakeNotifier) TimerChanged(s tracker.Snapshot) {
	n.changed = append(n.changed, s)
	n.order = append(n.order, "TimerChanged")
}

func (n *fakeNotifier) IdlePaused(p tracker.IdlePause) {
	n.idle = append(n.idle, p)
	n.order = append(n.order, "IdlePaused")
}

func (n *fakeNotifier) count() int {
	return len(n.order)
}

func (n *fakeNotifier) reset() {
	n.changed, n.idle, n.order = nil, nil, nil
}
