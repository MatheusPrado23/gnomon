package domain

import (
	"cmp"
	"slices"
	"time"
)

// SegmentRef is the slice of a segment that Summarize needs.
type SegmentRef struct {
	CardKey   CardKey
	StartedAt time.Time
	EndedAt   time.Time // zero while open
}

// CardTotal is the time spent on one card inside a period.
type CardTotal struct {
	CardKey CardKey
	Seconds int64
}

// Summary is the time spent per card inside a period.
type Summary struct {
	Period       Period
	TotalSeconds int64
	Cards        []CardTotal // never nil
}

// DayTotal is the time per card inside one local calendar day.
type DayTotal struct {
	Day          Period // [00:00, next 00:00) of the day in loc
	TotalSeconds int64
	Cards        []CardTotal // never nil
}

// FinishedTimer is a finished timer with its total time.
type FinishedTimer struct {
	TimerID    int64
	CardKey    CardKey
	FinishedAt time.Time
	Seconds    int64
}

// Summarize adds up, per card, the intersection of each segment with p; an
// open segment ends at now (RN-12). Cards with 0 s are left out. Cards are
// sorted by seconds descending, then by key ascending.
func Summarize(refs []SegmentRef, p Period, now time.Time) Summary {
	perCard := make(map[CardKey]int64)
	for _, r := range refs {
		if s := r.secondsWithin(p, now); s > 0 {
			perCard[r.CardKey] += s
		}
	}

	cards, total := sortedCards(perCard)
	return Summary{Period: p, TotalSeconds: total, Cards: cards}
}

// SummarizeByDay splits the summary of p by local calendar day.
//
// Each segment is intersected with p as in Summarize (RN-12), and that piece is
// split at the midnights of loc: a segment from 23:30 to 00:30 gives 30 min to
// each day. Day is the whole local day even where p cuts it. Days with 0 s are
// left out; the most recent day comes first and the cards of a day are sorted
// as in Summarize. Only the days that have segments are visited. A nil loc
// means time.Local.
func SummarizeByDay(refs []SegmentRef, p Period, now time.Time, loc *time.Location) []DayTotal {
	if loc == nil {
		loc = time.Local
	}

	type dayCards struct {
		day     Period
		perCard map[CardKey]int64
	}
	byDay := make(map[int64]*dayCards) // by the Unix second the day starts
	for _, r := range refs {
		start, end := r.unixWithin(p, now)
		for start < end {
			day := localDay(start, loc)
			// The day ends after start; max only guarantees that the loop moves on.
			cut := min(end, max(day.To.Unix(), start+1))
			dc := byDay[day.From.Unix()]
			if dc == nil {
				dc = &dayCards{day: day, perCard: make(map[CardKey]int64)}
				byDay[day.From.Unix()] = dc
			}
			dc.perCard[r.CardKey] += cut - start
			start = cut
		}
	}

	days := make([]DayTotal, 0, len(byDay))
	for _, dc := range byDay {
		cards, total := sortedCards(dc.perCard)
		days = append(days, DayTotal{Day: dc.day, TotalSeconds: total, Cards: cards})
	}
	slices.SortFunc(days, func(a, b DayTotal) int {
		return b.Day.From.Compare(a.Day.From)
	})
	return days
}

// sortedCards turns seconds per card into totals sorted by seconds descending,
// then by key ascending, and returns their sum.
func sortedCards(perCard map[CardKey]int64) ([]CardTotal, int64) {
	cards := make([]CardTotal, 0, len(perCard))
	var total int64
	for key, seconds := range perCard {
		cards = append(cards, CardTotal{CardKey: key, Seconds: seconds})
		total += seconds
	}
	slices.SortFunc(cards, func(a, b CardTotal) int {
		if c := cmp.Compare(b.Seconds, a.Seconds); c != 0 {
			return c
		}
		return cmp.Compare(a.CardKey, b.CardKey)
	})
	return cards, total
}

// localDay returns the calendar day in loc that contains the Unix second sec.
func localDay(sec int64, loc *time.Location) Period {
	y, m, d := time.Unix(sec, 0).In(loc).Date()
	return Period{From: dayStart(y, m, d, loc), To: dayStart(y, m, d+1, loc)}
}

// dayStart returns the first instant of the day y-m-d in loc. Like Today, it
// builds 00:00 with time.Date, which also normalizes an overflowing day.
//
// When a daylight saving jump skips midnight, 00:00 does not exist and
// time.Date returns another wall clock: west of UTC, late in the day before
// (2018-11-04 in São Paulo gives 23:00 of the 3rd); east of UTC, right after
// the jump. Either way the day starts at the jump, which bounds the zone in
// effect at that instant.
func dayStart(y int, m time.Month, d int, loc *time.Location) time.Time {
	t := time.Date(y, m, d, 0, 0, 0, 0, loc)
	if h, mi, s := t.Clock(); h == 0 && mi == 0 && s == 0 {
		return t
	}
	zoneStart, zoneEnd := t.ZoneBounds()
	if _, _, day := time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Date(); t.Day() != day {
		return zoneEnd // fell back into the day before
	}
	return zoneStart
}

// secondsWithin returns max(0, min(end, p.To) − max(start, p.From)) in whole
// seconds, where end is now for an open segment.
func (r SegmentRef) secondsWithin(p Period, now time.Time) int64 {
	start, end := r.unixWithin(p, now)
	return max(0, end-start)
}

// unixWithin returns, in Unix seconds, where the segment starts and ends inside
// p; end is now for an open segment, and start ≥ end means they do not
// overlap. Unix seconds truncate fractional instants (RN-06) and cannot
// overflow the way a time.Duration would across AllTime.
func (r SegmentRef) unixWithin(p Period, now time.Time) (start, end int64) {
	s, e := r.StartedAt, r.EndedAt
	if e.IsZero() {
		e = now
	}
	if s.Before(p.From) {
		s = p.From
	}
	if e.After(p.To) {
		e = p.To
	}
	return s.Unix(), e.Unix()
}
