package tracker_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"apontador/internal/domain"
)

// RN-12: the summary combines the repository query with domain.Summarize.

// today is the UTC day of the fixture clock: [2026-12-16, 2026-12-17).
func today() domain.Period {
	return domain.Today(at(10, 0, 0), time.UTC)
}

func (f *fixture) mustSummary(t *testing.T, p domain.Period) domain.Summary {
	t.Helper()
	sum, err := f.svc.Summary(context.Background(), p)
	if err != nil {
		t.Fatalf("Summary: %v", err)
	}
	return sum
}

func assertCards(t *testing.T, got domain.Summary, wantTotal int64, wantCards []domain.CardTotal) {
	t.Helper()
	if got.TotalSeconds != wantTotal {
		t.Errorf("TotalSeconds = %d, want %d", got.TotalSeconds, wantTotal)
	}
	if got.Cards == nil || !slices.Equal(got.Cards, wantCards) {
		t.Errorf("Cards = %+v, want %+v", got.Cards, wantCards)
	}
}

func TestService_Summary_AggregatesRepositorySegments(t *testing.T) {
	f := newFixture()
	f.clock.Set(at(18, 0, 0))
	yesterday := func(hour int) time.Time { return at(hour, 0, 0).AddDate(0, 0, -1) }
	f.repo.cannedRefs = []domain.SegmentRef{
		{CardKey: "PROJ-1", StartedAt: at(9, 0, 0), EndedAt: at(10, 0, 0)},   // 3600
		{CardKey: "ABC-2", StartedAt: at(10, 0, 0), EndedAt: at(10, 30, 0)},  // 1800
		{CardKey: "PROJ-1", StartedAt: at(11, 0, 0), EndedAt: at(11, 15, 0)}, // 900
		{CardKey: "ABC-2", StartedAt: yesterday(23), EndedAt: at(0, 10, 0)},  // 600 inside today
	}
	p := today()

	sum := f.mustSummary(t, p)

	if !sum.Period.From.Equal(p.From) || !sum.Period.To.Equal(p.To) {
		t.Errorf("Period = [%v, %v), want [%v, %v)", sum.Period.From, sum.Period.To, p.From, p.To)
	}
	assertCards(t, sum, 6900, []domain.CardTotal{
		{CardKey: "PROJ-1", Seconds: 4500},
		{CardKey: "ABC-2", Seconds: 2400},
	})
	// Summary is a query: it does not notify.
	assertNotifications(t, f.notifier, 0)
}

func TestService_Summary_IncludesRunningTimerUpToNow(t *testing.T) {
	f := newFixture()
	f.mustStart(t, "PROJ-1") // 10:00
	f.clock.Set(at(10, 20, 0))
	f.mustPause(t)
	f.clock.Set(at(10, 30, 0))
	f.mustResume(t)
	f.clock.Set(at(10, 45, 30).Add(600 * time.Millisecond))

	sum := f.mustSummary(t, today())

	// 20 min closed + 15 min 30 s open until the fake clock (fraction dropped).
	assertCards(t, sum, 2130, []domain.CardTotal{{CardKey: "PROJ-1", Seconds: 2130}})
	if active := f.mustActive(t); sum.TotalSeconds != active.ElapsedSeconds {
		t.Errorf("summary total %d differs from the active timer elapsed %d", sum.TotalSeconds, active.ElapsedSeconds)
	}
}

func TestService_Summary_PassesPeriodToRepository(t *testing.T) {
	f := newFixture()
	p, err := domain.DayRange(at(0, 0, 0).AddDate(0, 0, -6), at(0, 0, 0), time.UTC)
	if err != nil {
		t.Fatalf("DayRange: %v", err)
	}

	f.mustSummary(t, p)

	if len(f.repo.periods) != 1 {
		t.Fatalf("SegmentsOverlapping calls = %d, want 1", len(f.repo.periods))
	}
	if got := f.repo.periods[0]; !got.From.Equal(p.From) || !got.To.Equal(p.To) {
		t.Fatalf("repository got period [%v, %v), want [%v, %v)", got.From, got.To, p.From, p.To)
	}
}

func TestService_Summary_PropagatesRepositoryError(t *testing.T) {
	errBoom := errors.New("disk on fire")
	f := newFixture()
	f.repo.failOn(opSegmentsOverlapping, errBoom)

	sum, err := f.svc.Summary(context.Background(), today())

	if !errors.Is(err, errBoom) {
		t.Fatalf("Summary error = %v, want it to wrap the repository error", err)
	}
	if err.Error() == errBoom.Error() {
		t.Errorf("error %q has no context, want it wrapped", err)
	}
	if sum.TotalSeconds != 0 || len(sum.Cards) != 0 {
		t.Errorf("Summary on error = %+v, want the zero value", sum)
	}
	assertNotifications(t, f.notifier, 0)
}

func TestService_Summary_EmptyRepositoryReturnsEmptyCards(t *testing.T) {
	f := newFixture()

	sum := f.mustSummary(t, today())

	assertCards(t, sum, 0, []domain.CardTotal{})
}

// RecentTimers and DailySummary are queries too: they read the repository,
// do not notify and write nothing.

func TestService_RecentTimers_ReturnsRepositoryTimers(t *testing.T) {
	f := newFixture()
	f.repo.finished = []domain.FinishedTimer{
		{TimerID: 7, CardKey: "PROJ-1", FinishedAt: at(9, 30, 0), Seconds: 1800},
		{TimerID: 3, CardKey: "ABC-2", FinishedAt: at(8, 0, 0), Seconds: 600},
	}

	got, err := f.svc.RecentTimers(context.Background(), 5)

	if err != nil {
		t.Fatalf("RecentTimers: %v", err)
	}
	if !slices.Equal(got, f.repo.finished) {
		t.Errorf("RecentTimers = %+v, want the repository list %+v", got, f.repo.finished)
	}
	if !slices.Equal(f.repo.limits, []int{5}) {
		t.Errorf("limits passed to the repository = %v, want [5]", f.repo.limits)
	}
	assertNotifications(t, f.notifier, 0)
}

func TestService_RecentTimers_NonPositiveLimitSkipsRepository(t *testing.T) {
	tests := []struct {
		name  string
		limit int
	}{
		{name: "zero", limit: 0},
		{name: "negative", limit: -1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixture()
			f.repo.finished = []domain.FinishedTimer{{TimerID: 1, CardKey: "PROJ-1", FinishedAt: at(9, 0, 0), Seconds: 60}}

			got, err := f.svc.RecentTimers(context.Background(), tt.limit)

			if err != nil {
				t.Fatalf("RecentTimers(%d): %v", tt.limit, err)
			}
			if got == nil || len(got) != 0 {
				t.Errorf("RecentTimers(%d) = %#v, want an empty non-nil slice", tt.limit, got)
			}
			if len(f.repo.limits) != 0 {
				t.Errorf("repository called with limits %v, want no call", f.repo.limits)
			}
		})
	}
}

func TestService_RecentTimers_PropagatesRepositoryError(t *testing.T) {
	errBoom := errors.New("disk on fire")
	f := newFixture()
	f.repo.failOn(opFinishedTimers, errBoom)

	got, err := f.svc.RecentTimers(context.Background(), 5)

	if !errors.Is(err, errBoom) {
		t.Fatalf("RecentTimers error = %v, want it to wrap the repository error", err)
	}
	if err.Error() == errBoom.Error() {
		t.Errorf("error %q has no context, want it wrapped", err)
	}
	if got != nil {
		t.Errorf("RecentTimers on error = %+v, want nil", got)
	}
	assertNotifications(t, f.notifier, 0)
}

func (f *fixture) mustDailySummary(t *testing.T, p domain.Period, loc *time.Location) []domain.DayTotal {
	t.Helper()
	days, err := f.svc.DailySummary(context.Background(), p, loc)
	if err != nil {
		t.Fatalf("DailySummary: %v", err)
	}
	return days
}

func assertDayTotals(t *testing.T, got, want []domain.DayTotal) {
	t.Helper()
	equal := got != nil && len(got) == len(want)
	for i := 0; equal && i < len(want); i++ {
		g, w := got[i], want[i]
		equal = g.Day.From.Equal(w.Day.From) && g.Day.To.Equal(w.Day.To) &&
			g.TotalSeconds == w.TotalSeconds && g.Cards != nil && slices.Equal(g.Cards, w.Cards)
	}
	if !equal {
		t.Fatalf("DailySummary =\n  %+v\nwant\n  %+v", got, want)
	}
}

func TestService_DailySummary_GroupsRepositorySegmentsByDay(t *testing.T) {
	brt := time.FixedZone("BRT", -3*60*60)
	brtDay := func(d int) domain.Period {
		return domain.Today(time.Date(2026, time.December, d, 12, 0, 0, 0, brt), brt)
	}
	f := newFixture()
	f.clock.Set(at(18, 0, 0))
	f.repo.cannedRefs = []domain.SegmentRef{
		{CardKey: "PROJ-1", StartedAt: at(13, 0, 0).AddDate(0, 0, -1), EndedAt: at(14, 0, 0).AddDate(0, 0, -1)}, // 15th 10:00–11:00 BRT
		{CardKey: "ABC-2", StartedAt: at(2, 0, 0), EndedAt: at(2, 30, 0)},                                       // 15th 23:00–23:30 BRT, the 16th in UTC
		{CardKey: "ABC-2", StartedAt: at(12, 0, 0), EndedAt: at(12, 10, 0)},                                     // 16th 09:00–09:10 BRT
	}
	p := domain.Period{From: brtDay(15).From, To: brtDay(16).To}

	days := f.mustDailySummary(t, p, brt)

	assertDayTotals(t, days, []domain.DayTotal{
		{Day: brtDay(16), TotalSeconds: 600, Cards: []domain.CardTotal{{CardKey: "ABC-2", Seconds: 600}}},
		{Day: brtDay(15), TotalSeconds: 5400, Cards: []domain.CardTotal{{CardKey: "PROJ-1", Seconds: 3600}, {CardKey: "ABC-2", Seconds: 1800}}},
	})
	if len(f.repo.periods) != 1 || !f.repo.periods[0].From.Equal(p.From) || !f.repo.periods[0].To.Equal(p.To) {
		t.Errorf("repository got periods %+v, want only [%v, %v)", f.repo.periods, p.From, p.To)
	}
	assertNotifications(t, f.notifier, 0)
}

func TestService_DailySummary_IncludesRunningTimerUpToNow(t *testing.T) {
	f := newFixture()
	f.clock.Set(at(0, 0, 0).Add(-30 * time.Minute)) // 2026-12-15 23:30 UTC
	f.mustStart(t, "PROJ-1")
	f.clock.Set(at(0, 20, 30).Add(600 * time.Millisecond))
	f.notifier.reset()
	before := f.repo.stored()
	yesterday := domain.Today(at(12, 0, 0).AddDate(0, 0, -1), time.UTC)

	days := f.mustDailySummary(t, domain.Period{From: yesterday.From, To: today().To}, time.UTC)

	// 30 min on the 15th and 20 min 30 s on the 16th, open until the fake
	// clock (fraction dropped).
	assertDayTotals(t, days, []domain.DayTotal{
		{Day: today(), TotalSeconds: 1230, Cards: []domain.CardTotal{{CardKey: "PROJ-1", Seconds: 1230}}},
		{Day: yesterday, TotalSeconds: 1800, Cards: []domain.CardTotal{{CardKey: "PROJ-1", Seconds: 1800}}},
	})
	assertNotifications(t, f.notifier, 0)
	assertStoredUnchanged(t, before, f.repo.stored())
	if active := f.mustActive(t); active.ElapsedSeconds != 3030 {
		t.Errorf("active elapsed = %d, want 3030, the sum of the days", active.ElapsedSeconds)
	}
}

func TestService_DailySummary_PropagatesRepositoryError(t *testing.T) {
	errBoom := errors.New("disk on fire")
	f := newFixture()
	f.repo.failOn(opSegmentsOverlapping, errBoom)

	days, err := f.svc.DailySummary(context.Background(), today(), time.UTC)

	if !errors.Is(err, errBoom) {
		t.Fatalf("DailySummary error = %v, want it to wrap the repository error", err)
	}
	if err.Error() == errBoom.Error() {
		t.Errorf("error %q has no context, want it wrapped", err)
	}
	if days != nil {
		t.Errorf("DailySummary on error = %+v, want nil", days)
	}
	assertNotifications(t, f.notifier, 0)
}
