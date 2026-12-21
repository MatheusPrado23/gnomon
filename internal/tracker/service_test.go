package tracker_test

import (
	"context"
	"errors"
	"reflect"
	"testing"
	"time"

	"apontador/internal/clock"
	"apontador/internal/domain"
	"apontador/internal/tracker"
)

// at returns a second-aligned UTC instant on a fixed day.
func at(hour, minute, second int) time.Time {
	return time.Date(2026, time.December, 16, hour, minute, second, 0, time.UTC)
}

type fixture struct {
	repo     *fakeRepo
	clock    *clock.Fake
	notifier *fakeNotifier
	svc      *tracker.Service
}

// newFixture returns a service whose clock starts at 10:00:00.
func newFixture() *fixture {
	f := &fixture{
		repo:     newFakeRepo(),
		clock:    clock.NewFake(at(10, 0, 0)),
		notifier: &fakeNotifier{},
	}
	f.svc = tracker.NewService(f.repo, f.clock, f.notifier)
	return f
}

func (f *fixture) mustStart(t *testing.T, rawKey string) tracker.Snapshot {
	t.Helper()
	snap, err := f.svc.Start(context.Background(), rawKey)
	if err != nil {
		t.Fatalf("Start(%q): %v", rawKey, err)
	}
	return snap
}

func (f *fixture) mustPause(t *testing.T) tracker.Snapshot {
	t.Helper()
	snap, err := f.svc.Pause(context.Background())
	if err != nil {
		t.Fatalf("Pause: %v", err)
	}
	return snap
}

func (f *fixture) mustResume(t *testing.T) tracker.Snapshot {
	t.Helper()
	snap, err := f.svc.Resume(context.Background())
	if err != nil {
		t.Fatalf("Resume: %v", err)
	}
	return snap
}

func (f *fixture) mustFinish(t *testing.T) tracker.Snapshot {
	t.Helper()
	snap, err := f.svc.Finish(context.Background())
	if err != nil {
		t.Fatalf("Finish: %v", err)
	}
	return snap
}

func (f *fixture) mustActive(t *testing.T) tracker.Snapshot {
	t.Helper()
	snap, err := f.svc.Active(context.Background())
	if err != nil {
		t.Fatalf("Active: %v", err)
	}
	return snap
}

func (f *fixture) mustStoredTimer(t *testing.T, id int64) *domain.Timer {
	t.Helper()
	tm, ok := f.repo.timer(id)
	if !ok {
		t.Fatalf("timer %d not found in the repository", id)
	}
	return tm
}

func snapshotsEqual(a, b tracker.Snapshot) bool {
	return a.Active == b.Active &&
		a.TimerID == b.TimerID &&
		a.CardKey == b.CardKey &&
		a.Status == b.Status &&
		a.ElapsedSeconds == b.ElapsedSeconds &&
		a.RunningSince.Equal(b.RunningSince) &&
		a.LastEndReason == b.LastEndReason
}

func assertSnapshot(t *testing.T, got, want tracker.Snapshot) {
	t.Helper()
	if !snapshotsEqual(got, want) {
		t.Fatalf("snapshot mismatch:\ngot:  %+v\nwant: %+v", got, want)
	}
}

func assertNotifications(t *testing.T, n *fakeNotifier, want int) {
	t.Helper()
	if got := n.count(); got != want {
		t.Fatalf("notifications = %d (%v), want %d", got, n.order, want)
	}
}

func assertStoredUnchanged(t *testing.T, before, after []*domain.Timer) {
	t.Helper()
	if !reflect.DeepEqual(before, after) {
		t.Fatalf("repository changed after a failed command:\nbefore: %+v\nafter:  %+v", before, after)
	}
}

func TestService_Start_CreatesRunningTimer(t *testing.T) {
	f := newFixture()

	snap := f.mustStart(t, "PROJ-1")

	if snap.TimerID == 0 {
		t.Fatalf("TimerID = 0, want the ID assigned by the repository")
	}
	assertSnapshot(t, snap, tracker.Snapshot{
		Active:         true,
		TimerID:        snap.TimerID,
		CardKey:        "PROJ-1",
		Status:         domain.StatusRunning,
		ElapsedSeconds: 0,
		RunningSince:   at(10, 0, 0),
	})

	stored := f.mustStoredTimer(t, snap.TimerID)
	if stored.Status != domain.StatusRunning || stored.CardKey != "PROJ-1" {
		t.Errorf("stored timer = %+v, want PROJ-1 running", stored)
	}
	if !stored.StartedAt.Equal(at(10, 0, 0)) {
		t.Errorf("stored StartedAt = %v, want %v", stored.StartedAt, at(10, 0, 0))
	}
	if len(stored.Segments) != 1 || !stored.Segments[0].IsOpen() {
		t.Errorf("stored segments = %+v, want one open segment", stored.Segments)
	}
	if n := len(f.repo.stored()); n != 1 {
		t.Errorf("stored timers = %d, want 1", n)
	}
}

// RN-01: an invalid key is rejected before touching the repository.
func TestService_Start_InvalidKey_ReturnsErrInvalidCardKey(t *testing.T) {
	for _, raw := range []string{"", "PROJ", "P-1", "PROJ-0"} {
		t.Run(raw, func(t *testing.T) {
			f := newFixture()

			snap, err := f.svc.Start(context.Background(), raw)

			if !errors.Is(err, domain.ErrInvalidCardKey) {
				t.Fatalf("Start(%q) error = %v, want ErrInvalidCardKey", raw, err)
			}
			assertSnapshot(t, snap, tracker.Snapshot{})
			if n := len(f.repo.stored()); n != 0 {
				t.Errorf("stored timers = %d, want 0", n)
			}
			if len(f.repo.ensured) != 0 {
				t.Errorf("EnsureCard calls = %+v, want none", f.repo.ensured)
			}
			assertNotifications(t, f.notifier, 0)
		})
	}
}

func TestService_Start_EnsuresCardExists(t *testing.T) {
	f := newFixture()

	snap := f.mustStart(t, "  proj-123 \t")

	want := []ensuredCard{{Key: "PROJ-123", At: at(10, 0, 0)}}
	if len(f.repo.ensured) != 1 || f.repo.ensured[0].Key != want[0].Key || !f.repo.ensured[0].At.Equal(want[0].At) {
		t.Fatalf("EnsureCard calls = %+v, want %+v", f.repo.ensured, want)
	}
	if snap.CardKey != "PROJ-123" {
		t.Fatalf("snapshot CardKey = %q, want the normalized key PROJ-123", snap.CardKey)
	}
}

// RN-04: starting the card that is already running is an error.
func TestService_Start_SameCardRunning_ReturnsErrAlreadyRunning(t *testing.T) {
	f := newFixture()
	f.mustStart(t, "PROJ-1")
	f.clock.Advance(time.Minute)
	before := f.repo.stored()
	f.notifier.reset()

	snap, err := f.svc.Start(context.Background(), "proj-1")

	if !errors.Is(err, tracker.ErrAlreadyRunning) {
		t.Fatalf("Start of the running card: error = %v, want ErrAlreadyRunning", err)
	}
	assertSnapshot(t, snap, tracker.Snapshot{})
	assertStoredUnchanged(t, before, f.repo.stored())
	assertNotifications(t, f.notifier, 0)
}

// RN-04: starting the card that is paused resumes it.
func TestService_Start_SameCardPaused_Resumes(t *testing.T) {
	f := newFixture()
	first := f.mustStart(t, "PROJ-1")
	f.clock.Set(at(10, 5, 0))
	f.mustPause(t)
	f.clock.Set(at(10, 10, 0))

	snap := f.mustStart(t, "PROJ-1")

	assertSnapshot(t, snap, tracker.Snapshot{
		Active:         true,
		TimerID:        first.TimerID,
		CardKey:        "PROJ-1",
		Status:         domain.StatusRunning,
		ElapsedSeconds: 300,
		RunningSince:   at(10, 10, 0),
		LastEndReason:  domain.EndPause,
	})
	if n := len(f.repo.stored()); n != 1 {
		t.Fatalf("stored timers = %d, want 1 (no new timer)", n)
	}
	stored := f.mustStoredTimer(t, first.TimerID)
	if len(stored.Segments) != 2 {
		t.Fatalf("stored segments = %+v, want 2", stored.Segments)
	}
	if last := stored.Segments[1]; !last.IsOpen() || !last.StartedAt.Equal(at(10, 10, 0)) {
		t.Fatalf("last segment = %+v, want open since %v", last, at(10, 10, 0))
	}
}

// RN-03 / ADR-0005: starting another card finishes the active one.
func TestService_Start_OtherCard_FinishesCurrentWithSwitchReason(t *testing.T) {
	tests := []struct {
		name           string
		pauseFirst     bool
		wantLastReason domain.EndReason
		wantPrevEnd    time.Time
	}{
		// A running timer has its open segment closed with reason switch.
		{name: "previous running", pauseFirst: false, wantLastReason: domain.EndSwitch, wantPrevEnd: at(10, 10, 0)},
		// A paused timer keeps its segments; only FinishedAt is set.
		{name: "previous paused", pauseFirst: true, wantLastReason: domain.EndPause, wantPrevEnd: at(10, 5, 0)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()
			prev := f.mustStart(t, "PROJ-1")
			if tt.pauseFirst {
				f.clock.Set(at(10, 5, 0))
				f.mustPause(t)
			}
			f.clock.Set(at(10, 10, 0))

			snap := f.mustStart(t, "PROJ-2")

			old := f.mustStoredTimer(t, prev.TimerID)
			if old.Status != domain.StatusFinished {
				t.Errorf("previous Status = %q, want finished", old.Status)
			}
			if !old.FinishedAt.Equal(at(10, 10, 0)) {
				t.Errorf("previous FinishedAt = %v, want %v", old.FinishedAt, at(10, 10, 0))
			}
			if got := old.LastEndReason(); got != tt.wantLastReason {
				t.Errorf("previous LastEndReason = %q, want %q", got, tt.wantLastReason)
			}
			if end := old.Segments[len(old.Segments)-1].EndedAt; !end.Equal(tt.wantPrevEnd) {
				t.Errorf("previous last segment end = %v, want %v", end, tt.wantPrevEnd)
			}

			if snap.TimerID == prev.TimerID {
				t.Fatalf("new TimerID = %d, want a new timer", snap.TimerID)
			}
			assertSnapshot(t, snap, tracker.Snapshot{
				Active:       true,
				TimerID:      snap.TimerID,
				CardKey:      "PROJ-2",
				Status:       domain.StatusRunning,
				RunningSince: at(10, 10, 0),
			})
			// RN-02: at most one active timer.
			if n := f.repo.activeCount(); n != 1 {
				t.Fatalf("active timers = %d, want 1", n)
			}
		})
	}
}

// A clock set back (e.g. a system time change) must not corrupt the active
// timer: the domain error propagates and nothing is saved or created.
func TestService_ClockBehindActiveTimer_ReturnsErrTimeOutOfOrder(t *testing.T) {
	commands := []struct {
		name string
		run  func(*tracker.Service) (tracker.Snapshot, error)
	}{
		{name: "Start other card", run: func(s *tracker.Service) (tracker.Snapshot, error) { return s.Start(context.Background(), "PROJ-2") }},
		{name: "Pause", run: func(s *tracker.Service) (tracker.Snapshot, error) { return s.Pause(context.Background()) }},
		{name: "Finish", run: func(s *tracker.Service) (tracker.Snapshot, error) { return s.Finish(context.Background()) }},
	}

	for _, cmd := range commands {
		t.Run(cmd.name, func(t *testing.T) {
			f := newFixture()
			f.mustStart(t, "PROJ-1") // at 10:00
			f.clock.Set(at(9, 0, 0))
			before := f.repo.stored()
			f.notifier.reset()

			snap, err := cmd.run(f.svc)

			if !errors.Is(err, domain.ErrTimeOutOfOrder) {
				t.Fatalf("%s error = %v, want domain.ErrTimeOutOfOrder", cmd.name, err)
			}
			assertSnapshot(t, snap, tracker.Snapshot{})
			assertStoredUnchanged(t, before, f.repo.stored())
			if len(f.repo.ensured) != 1 {
				t.Errorf("EnsureCard calls = %+v, want only the first start", f.repo.ensured)
			}
			assertNotifications(t, f.notifier, 0)
		})
	}
}

func TestService_Pause_ClosesSegmentWithPauseReason(t *testing.T) {
	f := newFixture()
	started := f.mustStart(t, "PROJ-1")
	f.clock.Set(at(10, 25, 0))

	snap := f.mustPause(t)

	assertSnapshot(t, snap, tracker.Snapshot{
		Active:         true,
		TimerID:        started.TimerID,
		CardKey:        "PROJ-1",
		Status:         domain.StatusPaused,
		ElapsedSeconds: 1500,
		LastEndReason:  domain.EndPause,
	})
	stored := f.mustStoredTimer(t, started.TimerID)
	if stored.Status != domain.StatusPaused {
		t.Errorf("stored Status = %q, want paused", stored.Status)
	}
	seg := stored.Segments[0]
	if !seg.EndedAt.Equal(at(10, 25, 0)) || seg.EndReason != domain.EndPause {
		t.Errorf("stored segment = %+v, want ended at %v with reason pause", seg, at(10, 25, 0))
	}
}

func TestService_Pause_WithoutActive_ReturnsErrNoActiveTimer(t *testing.T) {
	commands := []struct {
		name string
		run  func(*tracker.Service) (tracker.Snapshot, error)
	}{
		{name: "Pause", run: func(s *tracker.Service) (tracker.Snapshot, error) { return s.Pause(context.Background()) }},
		{name: "Resume", run: func(s *tracker.Service) (tracker.Snapshot, error) { return s.Resume(context.Background()) }},
	}
	states := []struct {
		name  string
		setup func(*testing.T, *fixture)
	}{
		{name: "no timer", setup: func(*testing.T, *fixture) {}},
		{name: "last timer finished", setup: func(t *testing.T, f *fixture) {
			f.mustStart(t, "PROJ-1")
			f.mustFinish(t)
		}},
	}

	for _, cmd := range commands {
		for _, st := range states {
			t.Run(cmd.name+"/"+st.name, func(t *testing.T) {
				f := newFixture()
				st.setup(t, f)
				before := f.repo.stored()
				f.notifier.reset()

				snap, err := cmd.run(f.svc)

				if !errors.Is(err, tracker.ErrNoActiveTimer) {
					t.Fatalf("%s error = %v, want ErrNoActiveTimer", cmd.name, err)
				}
				assertSnapshot(t, snap, tracker.Snapshot{})
				assertStoredUnchanged(t, before, f.repo.stored())
				assertNotifications(t, f.notifier, 0)
			})
		}
	}
}

// RN-05: pausing requires a running timer; the domain error propagates.
func TestService_Pause_WhenPaused_ReturnsDomainError(t *testing.T) {
	f := newFixture()
	f.mustStart(t, "PROJ-1")
	f.clock.Advance(time.Minute)
	f.mustPause(t)
	f.clock.Advance(time.Minute)
	before := f.repo.stored()
	f.notifier.reset()

	snap, err := f.svc.Pause(context.Background())

	if !errors.Is(err, domain.ErrNotRunning) {
		t.Fatalf("Pause on a paused timer: error = %v, want domain.ErrNotRunning", err)
	}
	assertSnapshot(t, snap, tracker.Snapshot{})
	assertStoredUnchanged(t, before, f.repo.stored())
	assertNotifications(t, f.notifier, 0)
}

// RN-05: resuming requires a paused timer; the domain error propagates.
func TestService_Resume_WhenRunning_ReturnsDomainError(t *testing.T) {
	f := newFixture()
	f.mustStart(t, "PROJ-1")
	before := f.repo.stored()
	f.notifier.reset()

	_, err := f.svc.Resume(context.Background())

	if !errors.Is(err, domain.ErrNotPaused) {
		t.Fatalf("Resume on a running timer: error = %v, want domain.ErrNotPaused", err)
	}
	assertStoredUnchanged(t, before, f.repo.stored())
	assertNotifications(t, f.notifier, 0)
}

func TestService_Resume_ReopensSegment(t *testing.T) {
	f := newFixture()
	started := f.mustStart(t, "PROJ-1")
	f.clock.Set(at(10, 5, 0))
	f.mustPause(t)
	f.clock.Set(at(10, 30, 0))

	snap := f.mustResume(t)

	assertSnapshot(t, snap, tracker.Snapshot{
		Active:         true,
		TimerID:        started.TimerID,
		CardKey:        "PROJ-1",
		Status:         domain.StatusRunning,
		ElapsedSeconds: 300,
		RunningSince:   at(10, 30, 0),
		LastEndReason:  domain.EndPause,
	})
	stored := f.mustStoredTimer(t, started.TimerID)
	if len(stored.Segments) != 2 || !stored.Segments[1].IsOpen() {
		t.Fatalf("stored segments = %+v, want 2 with the last open", stored.Segments)
	}
	if stored.Segments[1].ID == 0 {
		t.Errorf("new segment has no ID after save")
	}
}

func TestService_Finish_FromPaused(t *testing.T) {
	f := newFixture()
	started := f.mustStart(t, "PROJ-1")
	f.clock.Set(at(10, 20, 0))
	f.mustPause(t)
	f.clock.Set(at(11, 0, 0))

	snap := f.mustFinish(t)

	assertSnapshot(t, snap, tracker.Snapshot{
		Active:         false,
		TimerID:        started.TimerID,
		CardKey:        "PROJ-1",
		Status:         domain.StatusFinished,
		ElapsedSeconds: 1200,
		LastEndReason:  domain.EndPause,
	})
	stored := f.mustStoredTimer(t, started.TimerID)
	if stored.Status != domain.StatusFinished || !stored.FinishedAt.Equal(at(11, 0, 0)) {
		t.Errorf("stored timer = %+v, want finished at %v", stored, at(11, 0, 0))
	}
	if len(stored.Segments) != 1 {
		t.Errorf("stored segments = %+v, want 1 (kept as paused)", stored.Segments)
	}
	assertSnapshot(t, f.mustActive(t), tracker.Snapshot{})
}

func TestService_Finish_FromRunning(t *testing.T) {
	f := newFixture()
	started := f.mustStart(t, "PROJ-1")
	f.clock.Set(at(10, 45, 0))

	snap := f.mustFinish(t)

	assertSnapshot(t, snap, tracker.Snapshot{
		Active:         false,
		TimerID:        started.TimerID,
		CardKey:        "PROJ-1",
		Status:         domain.StatusFinished,
		ElapsedSeconds: 2700,
		LastEndReason:  domain.EndFinish,
	})
	stored := f.mustStoredTimer(t, started.TimerID)
	if seg := stored.Segments[0]; !seg.EndedAt.Equal(at(10, 45, 0)) || seg.EndReason != domain.EndFinish {
		t.Errorf("stored segment = %+v, want ended at %v with reason finish", seg, at(10, 45, 0))
	}
}

func TestService_Finish_WithoutActive_ReturnsErrNoActiveTimer(t *testing.T) {
	f := newFixture()

	snap, err := f.svc.Finish(context.Background())

	if !errors.Is(err, tracker.ErrNoActiveTimer) {
		t.Fatalf("Finish error = %v, want ErrNoActiveTimer", err)
	}
	assertSnapshot(t, snap, tracker.Snapshot{})
	assertNotifications(t, f.notifier, 0)
}

func TestService_Active_ReportsElapsedAndRunningSince(t *testing.T) {
	f := newFixture()
	started := f.mustStart(t, "PROJ-1")
	f.clock.Advance(90 * time.Second)
	f.notifier.reset()

	running := f.mustActive(t)

	assertSnapshot(t, running, tracker.Snapshot{
		Active:         true,
		TimerID:        started.TimerID,
		CardKey:        "PROJ-1",
		Status:         domain.StatusRunning,
		ElapsedSeconds: 90,
		RunningSince:   at(10, 0, 0),
	})

	f.mustPause(t) // at 10:01:30
	f.clock.Advance(time.Hour)
	f.notifier.reset()

	paused := f.mustActive(t)

	assertSnapshot(t, paused, tracker.Snapshot{
		Active:         true,
		TimerID:        started.TimerID,
		CardKey:        "PROJ-1",
		Status:         domain.StatusPaused,
		ElapsedSeconds: 90,
		LastEndReason:  domain.EndPause,
	})
	// Active is a query: it does not notify.
	assertNotifications(t, f.notifier, 0)
}

func TestService_Active_WithoutTimer_ReturnsInactiveSnapshot(t *testing.T) {
	f := newFixture()

	snap, err := f.svc.Active(context.Background())

	if err != nil {
		t.Fatalf("Active: %v", err)
	}
	if snap != (tracker.Snapshot{}) {
		t.Fatalf("Active() = %+v, want Snapshot{}", snap)
	}
	assertNotifications(t, f.notifier, 0)
}

func TestService_NotifiesOncePerSuccessfulCommand(t *testing.T) {
	f := newFixture()

	var returned []tracker.Snapshot
	returned = append(returned, f.mustStart(t, "PROJ-1"))
	f.clock.Advance(time.Minute)
	returned = append(returned, f.mustPause(t))
	f.clock.Advance(time.Minute)
	returned = append(returned, f.mustResume(t))
	f.clock.Advance(time.Minute)
	returned = append(returned, f.mustFinish(t))

	assertNotifications(t, f.notifier, 4)
	for i, want := range returned {
		if !snapshotsEqual(f.notifier.changed[i], want) {
			t.Errorf("notification %d = %+v, want the returned snapshot %+v", i, f.notifier.changed[i], want)
		}
	}
	if len(f.notifier.idle) != 0 {
		t.Errorf("IdlePaused notifications = %+v, want none", f.notifier.idle)
	}
}

func TestService_RepositoryError_IsWrappedAndNotNotified(t *testing.T) {
	errBoom := errors.New("disk on fire")

	noTimer := func(*testing.T, *fixture) {}
	running := func(t *testing.T, f *fixture) { f.mustStart(t, "PROJ-1") }
	paused := func(t *testing.T, f *fixture) {
		f.mustStart(t, "PROJ-1")
		f.clock.Advance(time.Minute)
		f.mustPause(t)
	}
	start := func(key string) func(*tracker.Service) (tracker.Snapshot, error) {
		return func(s *tracker.Service) (tracker.Snapshot, error) { return s.Start(context.Background(), key) }
	}
	pause := func(s *tracker.Service) (tracker.Snapshot, error) { return s.Pause(context.Background()) }
	resume := func(s *tracker.Service) (tracker.Snapshot, error) { return s.Resume(context.Background()) }
	finish := func(s *tracker.Service) (tracker.Snapshot, error) { return s.Finish(context.Background()) }
	active := func(s *tracker.Service) (tracker.Snapshot, error) { return s.Active(context.Background()) }

	tests := []struct {
		name  string
		setup func(*testing.T, *fixture)
		op    string
		run   func(*tracker.Service) (tracker.Snapshot, error)
	}{
		{name: "Start/ActiveTimer", setup: noTimer, op: opActiveTimer, run: start("PROJ-2")},
		{name: "Start/EnsureCard", setup: noTimer, op: opEnsureCard, run: start("PROJ-2")},
		{name: "Start/CreateTimer", setup: noTimer, op: opCreateTimer, run: start("PROJ-2")},
		{name: "Start switch/SaveTimer", setup: running, op: opSaveTimer, run: start("PROJ-2")},
		{name: "Start resume/SaveTimer", setup: paused, op: opSaveTimer, run: start("PROJ-1")},
		{name: "Pause/ActiveTimer", setup: running, op: opActiveTimer, run: pause},
		{name: "Pause/SaveTimer", setup: running, op: opSaveTimer, run: pause},
		{name: "Resume/ActiveTimer", setup: paused, op: opActiveTimer, run: resume},
		{name: "Resume/SaveTimer", setup: paused, op: opSaveTimer, run: resume},
		{name: "Finish/ActiveTimer", setup: running, op: opActiveTimer, run: finish},
		{name: "Finish/SaveTimer", setup: running, op: opSaveTimer, run: finish},
		{name: "Active/ActiveTimer", setup: running, op: opActiveTimer, run: active},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()
			tt.setup(t, f)
			f.clock.Advance(time.Minute)
			f.notifier.reset()
			f.repo.failOn(tt.op, errBoom)

			snap, err := tt.run(f.svc)

			if !errors.Is(err, errBoom) {
				t.Fatalf("error = %v, want it to wrap the repository error", err)
			}
			if err.Error() == errBoom.Error() {
				t.Errorf("error %q has no context, want it wrapped", err)
			}
			assertSnapshot(t, snap, tracker.Snapshot{})
			assertNotifications(t, f.notifier, 0)
		})
	}
}
