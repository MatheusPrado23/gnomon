// Package clock abstracts the current time so code that depends on it can be
// tested deterministically (ADR-0003). Real is the only place in the codebase
// allowed to call time.Now(); everything else receives a Clock.
package clock

import (
	"sync"
	"time"
)

// Clock reports the current instant.
type Clock interface {
	Now() time.Time
}

// Real is the production Clock backed by the system time.
type Real struct{}

// Now returns the current system time.
func (Real) Now() time.Time {
	return time.Now()
}

// Fake is a manually controlled Clock for tests. It is safe for concurrent
// use, since the idle monitor reads it from its own goroutine.
type Fake struct {
	mu  sync.Mutex
	now time.Time
}

// NewFake returns a Fake whose current instant is t.
func NewFake(t time.Time) *Fake {
	return &Fake{now: t}
}

// Now returns the Fake's current instant.
func (f *Fake) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

// Set replaces the Fake's current instant with t.
func (f *Fake) Set(t time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = t
}

// Advance moves the Fake's current instant forward by d.
func (f *Fake) Advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(d)
}
