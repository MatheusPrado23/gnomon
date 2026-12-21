// Package idle detects user inactivity and turns it into deterministic
// OnIdle/OnHeartbeat callbacks (RN-07, RN-09, RN-10; ADR-0006, ADR-0007).
// Only the system detector touches the operating system; the Monitor reads
// time from an injected clock.Clock, so its logic is tested synchronously.
package idle

import "time"

// Detector reports how long the user has gone without keyboard or mouse
// input.
type Detector interface {
	IdleDuration() (time.Duration, error)
}

// idleFromTicks returns the time between two millisecond tick counts. The
// subtraction is done in uint32 so it stays correct when the counter wraps
// around (every ~49.7 days on Windows).
func idleFromTicks(now, lastInput uint32) time.Duration {
	return time.Duration(now-lastInput) * time.Millisecond
}
