package domain_test

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"
	_ "time/tzdata" // daylight saving tests must not depend on the system zoneinfo

	"apontador/internal/domain"
)

// RN-12: the summary adds up, per card, the intersection of each segment with
// the period [From, To); an open segment ends at now. Cards with 0 s are left
// out, and the rest are sorted by seconds desc, then by key asc.

// dec16 is Wednesday 2026-12-16 in BRT, the period used by most tests.
func dec16() domain.Period {
	return domain.Today(local(2026, time.December, 16, 12, 0, 0), brt())
}

// ref builds a closed segment reference.
func ref(key domain.CardKey, start, end time.Time) domain.SegmentRef {
	return domain.SegmentRef{CardKey: key, StartedAt: start, EndedAt: end}
}

// on16 returns an instant on BRT 2026-12-16.
func on16(hour, minute, second int) time.Time {
	return local(2026, time.December, 16, hour, minute, second)
}

func assertSummary(t *testing.T, got domain.Summary, wantPeriod domain.Period, wantTotal int64, wantCards []domain.CardTotal) {
	t.Helper()
	if !got.Period.From.Equal(wantPeriod.From) || !got.Period.To.Equal(wantPeriod.To) {
		t.Errorf("Period = [%v, %v), want [%v, %v)", got.Period.From, got.Period.To, wantPeriod.From, wantPeriod.To)
	}
	if got.TotalSeconds != wantTotal {
		t.Errorf("TotalSeconds = %d, want %d", got.TotalSeconds, wantTotal)
	}
	if got.Cards == nil {
		t.Fatalf("Cards is nil, want a non-nil slice")
	}
	if !slices.Equal(got.Cards, wantCards) {
		t.Errorf("Cards = %+v, want %+v", got.Cards, wantCards)
	}
}

func TestSummarize_SumsSegmentsPerCard(t *testing.T) {
	p := dec16()
	refs := []domain.SegmentRef{
		ref("PROJ-1", on16(9, 0, 0), on16(10, 0, 0)),   // 3600
		ref("ABC-2", on16(10, 0, 0), on16(10, 15, 0)),  // 900
		ref("PROJ-1", on16(11, 0, 0), on16(11, 30, 0)), // 1800
		ref("ABC-2", on16(15, 0, 0), on16(15, 0, 30)),  // 30
	}

	got := domain.Summarize(refs, p, on16(18, 0, 0))

	assertSummary(t, got, p, 6330, []domain.CardTotal{
		{CardKey: "PROJ-1", Seconds: 5400},
		{CardKey: "ABC-2", Seconds: 930},
	})
}

func TestSummarize_ClipsSegmentsToPeriod(t *testing.T) {
	p := dec16()

	tests := []struct {
		name string
		ref  domain.SegmentRef
		want int64
	}{
		{name: "crosses the start of the day", ref: ref("PROJ-1", local(2026, time.December, 15, 23, 0, 0), on16(1, 0, 0)), want: 3600},
		{name: "crosses the end of the day", ref: ref("PROJ-1", on16(23, 0, 0), local(2026, time.December, 17, 1, 0, 0)), want: 3600},
		{name: "covers the whole day", ref: ref("PROJ-1", local(2026, time.December, 15, 12, 0, 0), local(2026, time.December, 17, 12, 0, 0)), want: 86400},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := domain.Summarize([]domain.SegmentRef{tt.ref}, p, local(2026, time.December, 18, 0, 0, 0))

			assertSummary(t, got, p, tt.want, []domain.CardTotal{{CardKey: "PROJ-1", Seconds: tt.want}})
		})
	}
}

func TestSummarize_OpenSegmentUsesNow(t *testing.T) {
	p := dec16()

	tests := []struct {
		name string
		ref  domain.SegmentRef
		now  time.Time
		want int64
	}{
		{name: "counts until now", ref: domain.SegmentRef{CardKey: "PROJ-1", StartedAt: on16(10, 0, 0)}, now: on16(10, 20, 30), want: 1230},
		{name: "started yesterday", ref: domain.SegmentRef{CardKey: "PROJ-1", StartedAt: local(2026, time.December, 15, 23, 30, 0)}, now: on16(0, 10, 0), want: 600},
		{name: "now after the period is clipped", ref: domain.SegmentRef{CardKey: "PROJ-1", StartedAt: on16(23, 0, 0)}, now: local(2026, time.December, 17, 2, 0, 0), want: 3600},
		{name: "fractional now is truncated", ref: domain.SegmentRef{CardKey: "PROJ-1", StartedAt: on16(10, 0, 0)}, now: on16(10, 0, 10).Add(999 * time.Millisecond), want: 10},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := domain.Summarize([]domain.SegmentRef{tt.ref}, p, tt.now)

			assertSummary(t, got, p, tt.want, []domain.CardTotal{{CardKey: "PROJ-1", Seconds: tt.want}})
		})
	}
}

func TestSummarize_IgnoresSegmentsOutsidePeriod(t *testing.T) {
	p := dec16()
	refs := []domain.SegmentRef{
		ref("OLD-1", local(2026, time.December, 15, 9, 0, 0), local(2026, time.December, 15, 10, 0, 0)), // day before
		ref("OLD-1", local(2026, time.December, 15, 23, 0, 0), on16(0, 0, 0)),                           // ends exactly at From
		ref("NEW-1", local(2026, time.December, 17, 0, 0, 0), local(2026, time.December, 17, 1, 0, 0)),  // starts exactly at To
		ref("NEW-1", local(2026, time.December, 18, 9, 0, 0), local(2026, time.December, 18, 10, 0, 0)), // day after
		ref("IN-1", on16(9, 0, 0), on16(9, 1, 0)),                                                       // inside: 60
	}

	got := domain.Summarize(refs, p, local(2026, time.December, 19, 0, 0, 0))

	assertSummary(t, got, p, 60, []domain.CardTotal{{CardKey: "IN-1", Seconds: 60}})
}

func TestSummarize_SortsBySecondsDescThenKey(t *testing.T) {
	p := dec16()
	refs := []domain.SegmentRef{
		ref("ZZ-1", on16(8, 0, 0), on16(8, 10, 0)),   // 600
		ref("BB-2", on16(9, 0, 0), on16(9, 1, 0)),    // 60
		ref("AA-1", on16(10, 0, 0), on16(10, 10, 0)), // 600
		ref("MM-1", on16(11, 0, 0), on16(11, 20, 0)), // 1200
		ref("AB-1", on16(12, 0, 0), on16(12, 10, 0)), // 600
	}

	got := domain.Summarize(refs, p, on16(18, 0, 0))

	assertSummary(t, got, p, 3060, []domain.CardTotal{
		{CardKey: "MM-1", Seconds: 1200},
		{CardKey: "AA-1", Seconds: 600},
		{CardKey: "AB-1", Seconds: 600},
		{CardKey: "ZZ-1", Seconds: 600},
		{CardKey: "BB-2", Seconds: 60},
	})
}

func TestSummarize_EmptyInputReturnsEmptySlice(t *testing.T) {
	p := dec16()

	tests := []struct {
		name string
		refs []domain.SegmentRef
		now  time.Time
	}{
		{name: "nil refs", refs: nil, now: on16(12, 0, 0)},
		{name: "empty refs", refs: []domain.SegmentRef{}, now: on16(12, 0, 0)},
		{name: "only zero-length segments", refs: []domain.SegmentRef{ref("PROJ-1", on16(9, 0, 0), on16(9, 0, 0))}, now: on16(12, 0, 0)},
		{name: "open segment with now before its start", refs: []domain.SegmentRef{{CardKey: "PROJ-1", StartedAt: on16(13, 0, 0)}}, now: on16(12, 0, 0)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := domain.Summarize(tt.refs, p, tt.now)

			assertSummary(t, got, p, 0, []domain.CardTotal{})
		})
	}
}

// The all-time summary of a timer's segments matches Timer.ElapsedSeconds.
func TestSummarize_AllTimeMatchesTimerElapsed(t *testing.T) {
	tm := domain.StartTimer("PROJ-1", on16(9, 0, 0))
	mustPause(t, tm, on16(9, 30, 0), domain.EndPause)
	mustResume(t, tm, on16(10, 0, 0))
	now := on16(10, 5, 0).Add(500 * time.Millisecond)

	refs := make([]domain.SegmentRef, 0, len(tm.Segments))
	for _, s := range tm.Segments {
		refs = append(refs, domain.SegmentRef{CardKey: tm.CardKey, StartedAt: s.StartedAt, EndedAt: s.EndedAt})
	}

	got := domain.Summarize(refs, domain.AllTime(), now)

	want := tm.ElapsedSeconds(now)
	assertSummary(t, got, domain.AllTime(), want, []domain.CardTotal{{CardKey: "PROJ-1", Seconds: want}})
}

// SummarizeByDay applies the same intersection as Summarize (RN-12) and then
// splits each piece at the midnights of loc. Day is the whole local day, days
// with 0 s are left out, the most recent day comes first and the cards of a day
// are sorted as in Summarize.

// brtDay returns the whole BRT day [00:00, next 00:00).
func brtDay(year int, month time.Month, day int) domain.Period {
	return domain.Period{From: midnight(year, month, day), To: midnight(year, month, day+1)}
}

// utc returns an instant in UTC, used where a local wall clock is ambiguous.
func utc(year int, month time.Month, day, hour, minute int) time.Time {
	return time.Date(year, month, day, hour, minute, 0, 0, time.UTC)
}

// ct builds a card total.
func ct(key domain.CardKey, seconds int64) domain.CardTotal {
	return domain.CardTotal{CardKey: key, Seconds: seconds}
}

// dayOf builds an expected day whose total is the sum of its cards.
func dayOf(day domain.Period, cards ...domain.CardTotal) domain.DayTotal {
	var total int64
	for _, c := range cards {
		total += c.Seconds
	}
	return domain.DayTotal{Day: day, TotalSeconds: total, Cards: cards}
}

func mustLoadLocation(t *testing.T, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatalf("LoadLocation(%q): %v", name, err)
	}
	return loc
}

func formatDays(days []domain.DayTotal) string {
	var b strings.Builder
	for _, d := range days {
		fmt.Fprintf(&b, "\n  [%v, %v) total=%d cards=%+v", d.Day.From, d.Day.To, d.TotalSeconds, d.Cards)
	}
	return b.String()
}

func assertDays(t *testing.T, got, want []domain.DayTotal) {
	t.Helper()
	if got == nil {
		t.Fatalf("SummarizeByDay returned nil, want a non-nil slice")
	}
	equal := len(got) == len(want)
	for i := 0; equal && i < len(want); i++ {
		g, w := got[i], want[i]
		equal = g.Day.From.Equal(w.Day.From) && g.Day.To.Equal(w.Day.To) &&
			g.TotalSeconds == w.TotalSeconds && slices.Equal(g.Cards, w.Cards)
	}
	if !equal {
		t.Errorf("days differ\n got:%s\nwant:%s", formatDays(got), formatDays(want))
	}
	for i, d := range got {
		if d.Cards == nil {
			t.Errorf("day %d: Cards is nil, want a non-nil slice", i)
		}
	}
}

func TestSummarizeByDay_GroupsSegmentsPerLocalDay(t *testing.T) {
	p, err := domain.DayRange(midnight(2026, time.December, 14), midnight(2026, time.December, 16), brt())
	if err != nil {
		t.Fatalf("DayRange: %v", err)
	}
	refs := []domain.SegmentRef{
		// 22:00–23:00 BRT on the 14th is already the 15th in UTC: the day is the local one.
		ref("PROJ-1", local(2026, time.December, 14, 22, 0, 0), local(2026, time.December, 14, 23, 0, 0)), // 3600
		ref("PROJ-1", local(2026, time.December, 15, 9, 0, 0), local(2026, time.December, 15, 9, 30, 0)),  // 1800
		ref("ABC-2", local(2026, time.December, 15, 10, 0, 0), local(2026, time.December, 15, 10, 10, 0)), // 600
		ref("ABC-2", on16(21, 30, 0), on16(22, 0, 0)),                                                     // 1800, the 17th in UTC
	}

	got := domain.SummarizeByDay(refs, p, local(2026, time.December, 18, 0, 0, 0), brt())

	assertDays(t, got, []domain.DayTotal{
		dayOf(brtDay(2026, time.December, 16), ct("ABC-2", 1800)),
		dayOf(brtDay(2026, time.December, 15), ct("PROJ-1", 1800), ct("ABC-2", 600)),
		dayOf(brtDay(2026, time.December, 14), ct("PROJ-1", 3600)),
	})
}

func TestSummarizeByDay_SplitsSegmentAtLocalMidnight(t *testing.T) {
	tests := []struct {
		name string
		ref  domain.SegmentRef
		want []domain.DayTotal
	}{
		{
			name: "23:30 to 00:30 gives 30 min to each day",
			ref:  ref("PROJ-1", local(2026, time.December, 15, 23, 30, 0), on16(0, 30, 0)),
			want: []domain.DayTotal{
				dayOf(brtDay(2026, time.December, 16), ct("PROJ-1", 1800)),
				dayOf(brtDay(2026, time.December, 15), ct("PROJ-1", 1800)),
			},
		},
		{
			name: "spans three days",
			ref:  ref("PROJ-1", local(2026, time.December, 14, 22, 0, 0), on16(2, 0, 0)),
			want: []domain.DayTotal{
				dayOf(brtDay(2026, time.December, 16), ct("PROJ-1", 7200)),
				dayOf(brtDay(2026, time.December, 15), ct("PROJ-1", 86400)),
				dayOf(brtDay(2026, time.December, 14), ct("PROJ-1", 7200)),
			},
		},
		{
			name: "starts exactly at midnight",
			ref:  ref("PROJ-1", on16(0, 0, 0), on16(1, 0, 0)),
			want: []domain.DayTotal{dayOf(brtDay(2026, time.December, 16), ct("PROJ-1", 3600))},
		},
		{
			name: "ends exactly at midnight",
			ref:  ref("PROJ-1", local(2026, time.December, 15, 23, 0, 0), on16(0, 0, 0)),
			want: []domain.DayTotal{dayOf(brtDay(2026, time.December, 15), ct("PROJ-1", 3600))},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := domain.SummarizeByDay([]domain.SegmentRef{tt.ref}, domain.AllTime(), local(2026, time.December, 18, 0, 0, 0), brt())

			assertDays(t, got, tt.want)
		})
	}
}

func TestSummarizeByDay_ClipsSegmentsToPeriod(t *testing.T) {
	wholeDays, err := domain.DayRange(midnight(2026, time.December, 15), midnight(2026, time.December, 16), brt())
	if err != nil {
		t.Fatalf("DayRange: %v", err)
	}
	cutDays, err := domain.NewPeriod(local(2026, time.December, 15, 12, 0, 0), on16(6, 0, 0))
	if err != nil {
		t.Fatalf("NewPeriod: %v", err)
	}
	// Starts before both periods and ends after them.
	r := ref("PROJ-1", local(2026, time.December, 14, 20, 0, 0), local(2026, time.December, 17, 3, 0, 0))

	tests := []struct {
		name string
		p    domain.Period
		want []domain.DayTotal
	}{
		{
			name: "period of whole days",
			p:    wholeDays,
			want: []domain.DayTotal{
				dayOf(brtDay(2026, time.December, 16), ct("PROJ-1", 86400)),
				dayOf(brtDay(2026, time.December, 15), ct("PROJ-1", 86400)),
			},
		},
		{
			name: "period that cuts the days keeps Day whole",
			p:    cutDays,
			want: []domain.DayTotal{
				dayOf(brtDay(2026, time.December, 16), ct("PROJ-1", 6*3600)),  // 00:00–06:00
				dayOf(brtDay(2026, time.December, 15), ct("PROJ-1", 12*3600)), // 12:00–24:00
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := domain.SummarizeByDay([]domain.SegmentRef{r}, tt.p, local(2026, time.December, 18, 0, 0, 0), brt())

			assertDays(t, got, tt.want)
		})
	}
}

func TestSummarizeByDay_OpenSegmentUsesNow(t *testing.T) {
	tests := []struct {
		name  string
		p     domain.Period
		start time.Time
		now   time.Time
		want  []domain.DayTotal
	}{
		{
			name:  "counts until now",
			p:     domain.AllTime(),
			start: on16(10, 0, 0),
			now:   on16(10, 20, 30),
			want:  []domain.DayTotal{dayOf(brtDay(2026, time.December, 16), ct("PROJ-1", 1230))},
		},
		{
			name:  "crosses midnight",
			p:     domain.AllTime(),
			start: local(2026, time.December, 15, 23, 30, 0),
			now:   on16(0, 10, 0),
			want: []domain.DayTotal{
				dayOf(brtDay(2026, time.December, 16), ct("PROJ-1", 600)),
				dayOf(brtDay(2026, time.December, 15), ct("PROJ-1", 1800)),
			},
		},
		{
			name:  "fractional now is truncated",
			p:     domain.AllTime(),
			start: on16(10, 0, 0),
			now:   on16(10, 0, 10).Add(999 * time.Millisecond),
			want:  []domain.DayTotal{dayOf(brtDay(2026, time.December, 16), ct("PROJ-1", 10))},
		},
		{
			name:  "now after the period is clipped",
			p:     dec16(),
			start: on16(23, 0, 0),
			now:   local(2026, time.December, 17, 2, 0, 0),
			want:  []domain.DayTotal{dayOf(brtDay(2026, time.December, 16), ct("PROJ-1", 3600))},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			open := domain.SegmentRef{CardKey: "PROJ-1", StartedAt: tt.start}

			got := domain.SummarizeByDay([]domain.SegmentRef{open}, tt.p, tt.now, brt())

			assertDays(t, got, tt.want)
		})
	}
}

func TestSummarizeByDay_SortsDaysDescAndCardsBySeconds(t *testing.T) {
	refs := []domain.SegmentRef{
		ref("BB-2", local(2026, time.December, 14, 9, 0, 0), local(2026, time.December, 14, 9, 2, 0)),   // 14th: 120
		ref("ZZ-1", on16(8, 0, 0), on16(8, 10, 0)),                                                      // 16th: 600
		ref("AA-1", local(2026, time.December, 15, 9, 0, 0), local(2026, time.December, 15, 9, 1, 0)),   // 15th: 60
		ref("BB-2", on16(9, 0, 0), on16(9, 1, 0)),                                                       // 16th: 60
		ref("AA-1", local(2026, time.December, 14, 10, 0, 0), local(2026, time.December, 14, 10, 1, 0)), // 14th: 60
		ref("AA-1", on16(10, 0, 0), on16(10, 10, 0)),                                                    // 16th: 600
		ref("ZZ-1", local(2026, time.December, 15, 10, 0, 0), local(2026, time.December, 15, 11, 0, 0)), // 15th: 3600
		ref("MM-1", on16(11, 0, 0), on16(11, 20, 0)),                                                    // 16th: 1200
	}

	got := domain.SummarizeByDay(refs, domain.AllTime(), local(2026, time.December, 18, 0, 0, 0), brt())

	assertDays(t, got, []domain.DayTotal{
		// Tie at 600 s: ordered by key.
		dayOf(brtDay(2026, time.December, 16), ct("MM-1", 1200), ct("AA-1", 600), ct("ZZ-1", 600), ct("BB-2", 60)),
		dayOf(brtDay(2026, time.December, 15), ct("ZZ-1", 3600), ct("AA-1", 60)),
		// Sorted by the time of the day: BB-2 comes first although AA-1 has more time overall.
		dayOf(brtDay(2026, time.December, 14), ct("BB-2", 120), ct("AA-1", 60)),
	})
}

func TestSummarizeByDay_EmptyInputReturnsEmptySlice(t *testing.T) {
	p := dec16()

	tests := []struct {
		name string
		refs []domain.SegmentRef
		now  time.Time
	}{
		{name: "nil refs", refs: nil, now: on16(12, 0, 0)},
		{name: "empty refs", refs: []domain.SegmentRef{}, now: on16(12, 0, 0)},
		{name: "only outside the period", refs: []domain.SegmentRef{
			ref("OLD-1", local(2026, time.December, 15, 9, 0, 0), local(2026, time.December, 15, 10, 0, 0)), // day before
			ref("OLD-1", local(2026, time.December, 15, 23, 0, 0), on16(0, 0, 0)),                           // ends exactly at From
			ref("NEW-1", local(2026, time.December, 17, 0, 0, 0), local(2026, time.December, 17, 1, 0, 0)),  // starts exactly at To
		}, now: local(2026, time.December, 18, 0, 0, 0)},
		{name: "only zero-length segments", refs: []domain.SegmentRef{ref("PROJ-1", on16(9, 0, 0), on16(9, 0, 0))}, now: on16(12, 0, 0)},
		{name: "open segment with now before its start", refs: []domain.SegmentRef{{CardKey: "PROJ-1", StartedAt: on16(13, 0, 0)}}, now: on16(12, 0, 0)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := domain.SummarizeByDay(tt.refs, p, tt.now, brt())

			assertDays(t, got, []domain.DayTotal{})
		})
	}
}

func TestSummarizeByDay_HandlesDaylightSavingDay(t *testing.T) {
	saoPaulo := mustLoadLocation(t, "America/Sao_Paulo")
	beirut := mustLoadLocation(t, "Asia/Beirut")

	tests := []struct {
		name string
		loc  *time.Location
		ref  domain.SegmentRef
		want []domain.DayTotal
	}{
		{
			// 2018-11-04 00:00 -03 never happened: at 03:00 UTC the clock jumped
			// to 01:00 -02, so the 4th has 23 h. time.Date turns that missing
			// midnight into 23:00 of the 3rd, which must not end the 3rd early.
			name: "spring forward: 2018-11-04 in São Paulo has 23 h",
			loc:  saoPaulo,
			ref: ref("PROJ-1",
				time.Date(2018, time.November, 3, 23, 30, 0, 0, saoPaulo), // 02:30 UTC
				time.Date(2018, time.November, 4, 1, 30, 0, 0, saoPaulo),  // 03:30 UTC
			),
			want: []domain.DayTotal{
				dayOf(domain.Period{From: utc(2018, time.November, 4, 3, 0), To: utc(2018, time.November, 5, 2, 0)}, ct("PROJ-1", 1800)),
				dayOf(domain.Period{From: utc(2018, time.November, 3, 3, 0), To: utc(2018, time.November, 4, 3, 0)}, ct("PROJ-1", 1800)),
			},
		},
		{
			// At 2019-02-17 00:00 -02 (02:00 UTC) the clock went back to 23:00
			// -03 of the 16th, so the 16th has 25 h.
			name: "fall back: 2019-02-16 in São Paulo has 25 h",
			loc:  saoPaulo,
			ref:  ref("PROJ-1", utc(2019, time.February, 17, 1, 30), utc(2019, time.February, 17, 3, 30)), // 23:30 -02 → 00:30 -03
			want: []domain.DayTotal{
				dayOf(domain.Period{From: utc(2019, time.February, 17, 3, 0), To: utc(2019, time.February, 18, 3, 0)}, ct("PROJ-1", 1800)),
				dayOf(domain.Period{From: utc(2019, time.February, 16, 2, 0), To: utc(2019, time.February, 17, 3, 0)}, ct("PROJ-1", 5400)),
			},
		},
		{
			// East of UTC, time.Date moves the missing midnight forward, to the
			// jump at 22:00 UTC (00:00 +02 → 01:00 +03).
			name: "spring forward east of UTC: 2024-03-31 in Beirut has 23 h",
			loc:  beirut,
			ref:  ref("PROJ-1", utc(2024, time.March, 30, 21, 30), utc(2024, time.March, 30, 22, 30)), // 23:30 +02 → 01:30 +03
			want: []domain.DayTotal{
				dayOf(domain.Period{From: utc(2024, time.March, 30, 22, 0), To: utc(2024, time.March, 31, 21, 0)}, ct("PROJ-1", 1800)),
				dayOf(domain.Period{From: utc(2024, time.March, 29, 22, 0), To: utc(2024, time.March, 30, 22, 0)}, ct("PROJ-1", 1800)),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := domain.SummarizeByDay([]domain.SegmentRef{tt.ref}, domain.AllTime(), utc(2030, time.January, 1, 0, 0), tt.loc)

			assertDays(t, got, tt.want)
		})
	}
}

func TestSummarizeByDay_MatchesSummarizeTotals(t *testing.T) {
	saoPaulo := mustLoadLocation(t, "America/Sao_Paulo")
	now := on16(15, 30, 0).Add(700 * time.Millisecond)
	refs := []domain.SegmentRef{
		// Spans three days.
		ref("PROJ-1", local(2026, time.December, 14, 22, 15, 0), on16(1, 0, 0)),
		// Fractional start.
		ref("ABC-2", local(2026, time.December, 15, 9, 0, 0).Add(400*time.Millisecond), local(2026, time.December, 15, 17, 45, 30)),
		// Crosses the missing midnight of a 23 h day.
		ref("ABC-2", time.Date(2018, time.November, 3, 22, 0, 0, 0, saoPaulo), time.Date(2018, time.November, 4, 2, 0, 0, 0, saoPaulo)),
		// Crosses the end of a 25 h day.
		ref("PROJ-1", utc(2019, time.February, 17, 1, 0), utc(2019, time.February, 17, 4, 0)),
		// Zero length.
		ref("XYZ-9", on16(9, 0, 0), on16(9, 0, 0)),
		// Open until now.
		{CardKey: "PROJ-1", StartedAt: on16(14, 0, 0)},
	}
	want := domain.Summarize(refs, domain.AllTime(), now)
	wantPerCard := make(map[domain.CardKey]int64)
	for _, c := range want.Cards {
		wantPerCard[c.CardKey] = c.Seconds
	}

	tests := []struct {
		name string
		loc  *time.Location
	}{
		{name: "BRT", loc: brt()},
		{name: "UTC", loc: time.UTC},
		{name: "São Paulo", loc: saoPaulo},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			days := domain.SummarizeByDay(refs, domain.AllTime(), now, tt.loc)

			var total int64
			perCard := make(map[domain.CardKey]int64)
			for _, d := range days {
				var dayTotal int64
				for _, c := range d.Cards {
					perCard[c.CardKey] += c.Seconds
					dayTotal += c.Seconds
				}
				if dayTotal != d.TotalSeconds {
					t.Errorf("day %v: TotalSeconds = %d, want the sum of its cards %d", d.Day.From, d.TotalSeconds, dayTotal)
				}
				total += d.TotalSeconds
			}
			if total != want.TotalSeconds {
				t.Errorf("sum of the days = %d, want Summarize total %d", total, want.TotalSeconds)
			}
			if !maps.Equal(perCard, wantPerCard) {
				t.Errorf("per card = %v, want Summarize %v", perCard, wantPerCard)
			}
		})
	}
}

// A nil location falls back to time.Local instead of panicking.
func TestSummarizeByDay_NilLocationUsesLocal(t *testing.T) {
	refs := []domain.SegmentRef{
		ref("PROJ-1", local(2026, time.December, 15, 20, 0, 0), on16(4, 0, 0)),
		ref("ABC-2", on16(10, 0, 0), on16(11, 0, 0)),
	}
	now := local(2026, time.December, 18, 0, 0, 0)

	got := domain.SummarizeByDay(refs, domain.AllTime(), now, nil)

	assertDays(t, got, domain.SummarizeByDay(refs, domain.AllTime(), now, time.Local))
}
