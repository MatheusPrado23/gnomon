package clock_test

import (
	"sync"
	"testing"
	"time"

	"apontador/internal/clock"
)

// fixedStart returns a fixed, second-aligned instant used by the Fake tests.
func fixedStart() time.Time {
	return time.Date(2026, time.December, 16, 9, 30, 0, 0, time.UTC)
}

// TestReal_Now_IsCloseToSystemTime checks that Real reads the system clock
// (ADR-0003: clock.Real is the only place that calls time.Now()).
func TestReal_Now_IsCloseToSystemTime(t *testing.T) {
	want := time.Now()
	got := clock.Real{}.Now()

	diff := got.Sub(want)
	if diff < 0 {
		diff = -diff
	}
	if diff >= time.Second {
		t.Fatalf("Real.Now() = %v, system time = %v: difference %v, want < 1s", got, want, diff)
	}
}

func TestFake_Now_ReturnsInitialTime(t *testing.T) {
	start := fixedStart()
	tests := []struct {
		name    string
		initial time.Time
	}{
		{name: "utc instant", initial: start},
		{name: "non-utc zone", initial: time.Date(2026, time.March, 1, 23, 59, 59, 0, time.FixedZone("BRT", -3*60*60))},
		{name: "zero time", initial: time.Time{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := clock.NewFake(tt.initial)

			if got := f.Now(); !got.Equal(tt.initial) {
				t.Fatalf("Now() = %v, want %v", got, tt.initial)
			}
			// Reading the time must not move it.
			if got := f.Now(); !got.Equal(tt.initial) {
				t.Fatalf("second Now() = %v, want %v", got, tt.initial)
			}
		})
	}
}

func TestFake_Advance_MovesTimeForward(t *testing.T) {
	start := fixedStart()
	tests := []struct {
		name  string
		steps []time.Duration
		want  time.Time
	}{
		{name: "ninety seconds", steps: []time.Duration{90 * time.Second}, want: start.Add(90 * time.Second)},
		{name: "zero keeps time", steps: []time.Duration{0}, want: start},
		{name: "steps accumulate", steps: []time.Duration{time.Minute, 30 * time.Second, time.Hour}, want: start.Add(time.Hour + 90*time.Second)},
		{name: "crosses midnight", steps: []time.Duration{15 * time.Hour}, want: time.Date(2026, time.December, 17, 0, 30, 0, 0, time.UTC)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := clock.NewFake(start)

			for _, d := range tt.steps {
				f.Advance(d)
			}

			if got := f.Now(); !got.Equal(tt.want) {
				t.Fatalf("Now() after Advance%v = %v, want %v", tt.steps, got, tt.want)
			}
		})
	}
}

func TestFake_Set_ReplacesTime(t *testing.T) {
	start := fixedStart()
	tests := []struct {
		name string
		to   time.Time
	}{
		{name: "forward", to: start.Add(48 * time.Hour)},
		{name: "backward", to: start.Add(-2 * time.Hour)},
		{name: "same instant", to: start},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := clock.NewFake(start)

			f.Set(tt.to)

			if got := f.Now(); !got.Equal(tt.to) {
				t.Fatalf("Now() after Set(%v) = %v, want %v", tt.to, got, tt.to)
			}
		})
	}

	t.Run("advance continues from the new instant", func(t *testing.T) {
		f := clock.NewFake(start)
		to := start.Add(10 * time.Minute)

		f.Set(to)
		f.Advance(5 * time.Second)

		want := to.Add(5 * time.Second)
		if got := f.Now(); !got.Equal(want) {
			t.Fatalf("Now() = %v, want %v", got, want)
		}
	})
}

// TestFake_IsSafeForConcurrentUse mirrors the idle monitor, which reads and
// moves the clock from its own goroutine. Run with -race to catch data races.
func TestFake_IsSafeForConcurrentUse(t *testing.T) {
	start := fixedStart()
	const goroutines = 100
	f := clock.NewFake(start)

	var wg sync.WaitGroup
	wg.Add(2 * goroutines)
	for range goroutines {
		go func() {
			defer wg.Done()
			f.Advance(time.Second)
		}()
		go func() {
			defer wg.Done()
			_ = f.Now()
		}()
	}
	wg.Wait()

	want := start.Add(goroutines * time.Second)
	if got := f.Now(); !got.Equal(want) {
		t.Fatalf("Now() after %d concurrent Advance(1s) = %v, want %v", goroutines, got, want)
	}
}

func TestClock_ImplementationsSatisfyInterface(t *testing.T) {
	start := fixedStart()
	var _ clock.Clock = clock.Real{}
	var _ clock.Clock = (*clock.Fake)(nil)

	clocks := map[string]clock.Clock{
		"Real":  clock.Real{},
		"*Fake": clock.NewFake(start),
	}
	for name, c := range clocks {
		t.Run(name, func(t *testing.T) {
			if c.Now().IsZero() {
				t.Fatalf("%s.Now() through the Clock interface returned the zero time", name)
			}
		})
	}
}
