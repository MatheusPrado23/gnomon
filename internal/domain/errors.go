package domain

import "errors"

var (
	// ErrInvalidCardKey reports a card key that does not match the Jira key
	// format (RN-01).
	ErrInvalidCardKey = errors.New("invalid card key")

	// ErrNotRunning reports a transition that requires a running timer.
	ErrNotRunning = errors.New("timer is not running")

	// ErrNotPaused reports a transition that requires a paused timer.
	ErrNotPaused = errors.New("timer is not paused")

	// ErrAlreadyFinished reports a transition on a finished timer.
	ErrAlreadyFinished = errors.New("timer is already finished")

	// ErrInvalidReason reports an end reason not accepted by the transition.
	ErrInvalidReason = errors.New("invalid end reason")

	// ErrTimeOutOfOrder reports an instant earlier than the timer's last
	// recorded instant.
	ErrTimeOutOfOrder = errors.New("time out of order")

	// ErrInvalidPeriod reports a period whose start is not before its end.
	ErrInvalidPeriod = errors.New("invalid period")
)
