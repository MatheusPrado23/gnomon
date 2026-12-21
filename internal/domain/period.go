package domain

import (
	"fmt"
	"time"
)

// Period is the half-open interval [From, To) used by summaries (RN-12).
type Period struct {
	From time.Time
	To   time.Time
}

// NewPeriod returns [from, to). from must be strictly before to; otherwise the
// error wraps ErrInvalidPeriod.
func NewPeriod(from, to time.Time) (Period, error) {
	if !from.Before(to) {
		return Period{}, fmt.Errorf("%w: from %s is not before to %s", ErrInvalidPeriod, from, to)
	}
	return Period{From: from, To: to}, nil
}

// Calendar boundaries are built with time.Date from date components, letting
// it normalize overflowing days and months. Adding 24*time.Hour would be wrong
// on days that are not 24 hours long (daylight saving transitions).

// Today returns [00:00 today, 00:00 tomorrow) in loc (RN-13).
func Today(now time.Time, loc *time.Location) Period {
	y, m, d := now.In(loc).Date()
	return Period{
		From: time.Date(y, m, d, 0, 0, 0, 0, loc),
		To:   time.Date(y, m, d+1, 0, 0, 0, 0, loc),
	}
}

// ThisWeek returns [Monday 00:00, next Monday 00:00) in loc (RN-13).
func ThisWeek(now time.Time, loc *time.Location) Period {
	n := now.In(loc)
	y, m, d := n.Date()
	sinceMonday := (int(n.Weekday()) + 6) % 7 // Monday = 0 … Sunday = 6
	monday := d - sinceMonday
	return Period{
		From: time.Date(y, m, monday, 0, 0, 0, 0, loc),
		To:   time.Date(y, m, monday+7, 0, 0, 0, 0, loc),
	}
}

// ThisMonth returns [1st 00:00, 1st of next month 00:00) in loc (RN-13).
func ThisMonth(now time.Time, loc *time.Location) Period {
	y, m, _ := now.In(loc).Date()
	return Period{
		From: time.Date(y, m, 1, 0, 0, 0, 0, loc),
		To:   time.Date(y, m+1, 1, 0, 0, 0, 0, loc),
	}
}

// DayRange returns the period covering the calendar days of first and last in
// loc, both inclusive: [first 00:00, day after last 00:00). The time of day of
// the arguments is ignored. last before first wraps ErrInvalidPeriod.
func DayRange(first, last time.Time, loc *time.Location) (Period, error) {
	fy, fm, fd := first.In(loc).Date()
	ly, lm, ld := last.In(loc).Date()
	p, err := NewPeriod(
		time.Date(fy, fm, fd, 0, 0, 0, 0, loc),
		time.Date(ly, lm, ld+1, 0, 0, 0, 0, loc),
	)
	if err != nil {
		return Period{}, fmt.Errorf("day range: %w", err)
	}
	return p, nil
}

// AllTime returns a period that contains every instant the app records:
// [Unix 0, 9999-01-01 UTC).
func AllTime() Period {
	return Period{
		From: time.Unix(0, 0).UTC(),
		To:   time.Date(9999, time.January, 1, 0, 0, 0, 0, time.UTC),
	}
}
