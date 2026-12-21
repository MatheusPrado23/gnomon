package domain_test

import (
	"errors"
	"testing"
	"time"

	"apontador/internal/domain"
)

// RN-13 and ADR-0003: periods are computed in an injected location. Tests use
// a fixed zone so they never depend on the machine's time.Local or tzdata.

// brt is UTC-3, the user's local zone.
func brt() *time.Location {
	return time.FixedZone("BRT", -3*60*60)
}

// local returns an instant in BRT.
func local(year int, month time.Month, day, hour, minute, second int) time.Time {
	return time.Date(year, month, day, hour, minute, second, 0, brt())
}

// midnight returns 00:00 of the given BRT day.
func midnight(year int, month time.Month, day int) time.Time {
	return local(year, month, day, 0, 0, 0)
}

func assertPeriod(t *testing.T, got domain.Period, wantFrom, wantTo time.Time) {
	t.Helper()
	if !got.From.Equal(wantFrom) || !got.To.Equal(wantTo) {
		t.Fatalf("period = [%v, %v), want [%v, %v)", got.From, got.To, wantFrom, wantTo)
	}
}

func TestNewPeriod_RejectsEmptyOrInverted(t *testing.T) {
	from := midnight(2026, time.December, 16)

	tests := []struct {
		name string
		to   time.Time
	}{
		{name: "from equals to", to: from},
		{name: "from after to", to: from.Add(-time.Second)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := domain.NewPeriod(from, tt.to)
			if !errors.Is(err, domain.ErrInvalidPeriod) {
				t.Fatalf("NewPeriod(%v, %v) error = %v, want ErrInvalidPeriod", from, tt.to, err)
			}
			if got != (domain.Period{}) {
				t.Fatalf("NewPeriod(%v, %v) = %+v, want zero Period on error", from, tt.to, got)
			}
		})
	}

	t.Run("one second is valid", func(t *testing.T) {
		to := from.Add(time.Second)
		got, err := domain.NewPeriod(from, to)
		if err != nil {
			t.Fatalf("NewPeriod(%v, %v): %v", from, to, err)
		}
		assertPeriod(t, got, from, to)
	})
}

func TestToday_StartsAtLocalMidnight(t *testing.T) {
	tests := []struct {
		name string
		now  time.Time
		day  int
	}{
		{name: "middle of the day", now: local(2026, time.December, 16, 15, 30, 0), day: 16},
		{name: "local midnight belongs to its own day", now: midnight(2026, time.December, 16), day: 16},
		{name: "last second of the day", now: local(2026, time.December, 16, 23, 59, 59), day: 16},
		// 01:30 UTC on the 16th is still 22:30 of the 15th in BRT.
		{name: "utc instant converted to the local day", now: time.Date(2026, time.December, 16, 1, 30, 0, 0, time.UTC), day: 15},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := domain.Today(tt.now, brt())

			assertPeriod(t, got, midnight(2026, time.December, tt.day), midnight(2026, time.December, tt.day+1))
		})
	}
}

// 2026-12-14 is a Monday.
func TestThisWeek_StartsOnMonday(t *testing.T) {
	tests := []struct {
		name     string
		now      time.Time
		wantFrom time.Time
		wantTo   time.Time
	}{
		{name: "monday", now: local(2026, time.December, 14, 0, 0, 0), wantFrom: midnight(2026, time.December, 14), wantTo: midnight(2026, time.December, 21)},
		{name: "wednesday", now: local(2026, time.December, 16, 15, 0, 0), wantFrom: midnight(2026, time.December, 14), wantTo: midnight(2026, time.December, 21)},
		{name: "sunday", now: local(2026, time.December, 20, 23, 59, 59), wantFrom: midnight(2026, time.December, 14), wantTo: midnight(2026, time.December, 21)},
		{name: "week across the new year", now: local(2027, time.January, 1, 9, 0, 0), wantFrom: midnight(2026, time.December, 28), wantTo: midnight(2027, time.January, 4)},
		// 02:00 UTC on Monday the 21st is still Sunday the 20th in BRT.
		{name: "utc instant converted to the local day", now: time.Date(2026, time.December, 21, 2, 0, 0, 0, time.UTC), wantFrom: midnight(2026, time.December, 14), wantTo: midnight(2026, time.December, 21)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := domain.ThisWeek(tt.now, brt())

			assertPeriod(t, got, tt.wantFrom, tt.wantTo)
			if wd := got.From.In(brt()).Weekday(); wd != time.Monday {
				t.Fatalf("week starts on %v, want Monday", wd)
			}
		})
	}
}

func TestThisMonth_CoversWholeMonth(t *testing.T) {
	tests := []struct {
		name     string
		now      time.Time
		wantFrom time.Time
		wantTo   time.Time
	}{
		{name: "december into next january", now: local(2026, time.December, 16, 10, 0, 0), wantFrom: midnight(2026, time.December, 1), wantTo: midnight(2027, time.January, 1)},
		{name: "first instant of the month", now: midnight(2026, time.November, 1), wantFrom: midnight(2026, time.November, 1), wantTo: midnight(2026, time.December, 1)},
		{name: "january 31st", now: local(2027, time.January, 31, 23, 0, 0), wantFrom: midnight(2027, time.January, 1), wantTo: midnight(2027, time.February, 1)},
		{name: "leap february", now: local(2028, time.February, 29, 12, 0, 0), wantFrom: midnight(2028, time.February, 1), wantTo: midnight(2028, time.March, 1)},
		// 02:00 UTC on Jan 1st is still Dec 31st in BRT.
		{name: "utc instant converted to the local month", now: time.Date(2027, time.January, 1, 2, 0, 0, 0, time.UTC), wantFrom: midnight(2026, time.December, 1), wantTo: midnight(2027, time.January, 1)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := domain.ThisMonth(tt.now, brt())

			assertPeriod(t, got, tt.wantFrom, tt.wantTo)
		})
	}
}

func TestDayRange_IsInclusive(t *testing.T) {
	tests := []struct {
		name     string
		first    time.Time
		last     time.Time
		wantFrom time.Time
		wantTo   time.Time
	}{
		{name: "three days", first: midnight(2026, time.December, 1), last: midnight(2026, time.December, 3), wantFrom: midnight(2026, time.December, 1), wantTo: midnight(2026, time.December, 4)},
		{name: "single day", first: midnight(2026, time.December, 16), last: midnight(2026, time.December, 16), wantFrom: midnight(2026, time.December, 16), wantTo: midnight(2026, time.December, 17)},
		{name: "times of day are ignored", first: local(2026, time.December, 1, 18, 0, 0), last: local(2026, time.December, 3, 8, 0, 0), wantFrom: midnight(2026, time.December, 1), wantTo: midnight(2026, time.December, 4)},
		{name: "across the new year", first: midnight(2026, time.December, 30), last: midnight(2027, time.January, 2), wantFrom: midnight(2026, time.December, 30), wantTo: midnight(2027, time.January, 3)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := domain.DayRange(tt.first, tt.last, brt())
			if err != nil {
				t.Fatalf("DayRange(%v, %v): %v", tt.first, tt.last, err)
			}
			assertPeriod(t, got, tt.wantFrom, tt.wantTo)
		})
	}

	t.Run("last before first is an error", func(t *testing.T) {
		first := midnight(2026, time.December, 3)
		last := midnight(2026, time.December, 1)

		got, err := domain.DayRange(first, last, brt())

		if !errors.Is(err, domain.ErrInvalidPeriod) {
			t.Fatalf("DayRange(%v, %v) error = %v, want ErrInvalidPeriod", first, last, err)
		}
		if got != (domain.Period{}) {
			t.Fatalf("DayRange(%v, %v) = %+v, want zero Period on error", first, last, got)
		}
	})
}

func TestAllTime_CoversEverything(t *testing.T) {
	got := domain.AllTime()

	if !got.From.Equal(time.Unix(0, 0)) {
		t.Errorf("From = %v, want Unix 0", got.From)
	}
	if !got.To.After(time.Date(9000, time.January, 1, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("To = %v, want after 9000-01-01", got.To)
	}
	if want := time.Date(9999, time.January, 1, 0, 0, 0, 0, time.UTC); !got.To.Equal(want) {
		t.Errorf("To = %v, want %v", got.To, want)
	}
	if _, err := domain.NewPeriod(got.From, got.To); err != nil {
		t.Errorf("AllTime() is not a valid period: %v", err)
	}
}
