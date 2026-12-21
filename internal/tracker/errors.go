package tracker

import "errors"

var (
	// ErrNoActiveTimer reports a command that needs a running or paused timer
	// when there is none.
	ErrNoActiveTimer = errors.New("no active timer")

	// ErrAlreadyRunning reports a start of the card whose timer is already
	// running (RN-04).
	ErrAlreadyRunning = errors.New("timer already running for this card")
)
