// Internal test package: idleFromTicks is unexported.
package idle

import (
	"math"
	"runtime"
	"testing"
	"time"
)

// GetTickCount wraps around every ~49.7 days, so the idle time must be the
// difference modulo 2³² (ADR-0006).
func TestIdleFromTicks_HandlesWraparound(t *testing.T) {
	tests := []struct {
		name      string
		now, last uint32
		want      time.Duration
	}{
		{name: "normal", now: 5_000, last: 2_000, want: 3 * time.Second},
		{name: "equal", now: 7_000, last: 7_000, want: 0},
		{name: "wraparound", now: 1_000, last: 4_294_967_000, want: 1_296 * time.Millisecond},
		{name: "wraparound right after zero", now: 0, last: math.MaxUint32, want: time.Millisecond},
		{name: "largest difference", now: math.MaxUint32, last: 0, want: math.MaxUint32 * time.Millisecond},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := idleFromTicks(tt.now, tt.last); got != tt.want {
				t.Errorf("idleFromTicks(%d, %d) = %v, want %v", tt.now, tt.last, got, tt.want)
			}
		})
	}
}

// Outside Windows there is no input API: the stub never reports idle time.
// The Windows detector is only compiled (GOOS=windows go vet), not tested.
func TestNewSystemDetector_ReportsNoIdleOutsideWindows(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the Windows detector depends on an interactive session")
	}
	d, err := NewSystemDetector().IdleDuration()
	if err != nil {
		t.Fatalf("IdleDuration() error = %v, want nil", err)
	}
	if d != 0 {
		t.Errorf("IdleDuration() = %v, want 0", d)
	}
}
