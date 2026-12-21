package domain_test

import (
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"apontador/internal/domain"
)

// at returns a second-aligned UTC instant on a fixed day.
func at(hour, minute, second int) time.Time {
	return time.Date(2026, time.December, 16, hour, minute, second, 0, time.UTC)
}

func mustKey(t *testing.T, raw string) domain.CardKey {
	t.Helper()
	key, err := domain.ParseCardKey(raw)
	if err != nil {
		t.Fatalf("ParseCardKey(%q): %v", raw, err)
	}
	return key
}

func mustPause(t *testing.T, tm *domain.Timer, when time.Time, reason domain.EndReason) {
	t.Helper()
	if err := tm.Pause(when, reason); err != nil {
		t.Fatalf("Pause(%v, %q): %v", when, reason, err)
	}
}

func mustResume(t *testing.T, tm *domain.Timer, when time.Time) {
	t.Helper()
	if err := tm.Resume(when); err != nil {
		t.Fatalf("Resume(%v): %v", when, err)
	}
}

func mustFinish(t *testing.T, tm *domain.Timer, when time.Time, reason domain.EndReason) {
	t.Helper()
	if err := tm.Finish(when, reason); err != nil {
		t.Fatalf("Finish(%v, %q): %v", when, reason, err)
	}
}

// snapshot deep-copies a timer so later mutations can be detected.
func snapshot(tm *domain.Timer) domain.Timer {
	c := *tm
	c.Segments = slices.Clone(tm.Segments)
	return c
}

func assertUnchanged(t *testing.T, before domain.Timer, after *domain.Timer) {
	t.Helper()
	if !reflect.DeepEqual(before, *after) {
		t.Fatalf("timer changed after a failed transition:\nbefore: %+v\nafter:  %+v", before, *after)
	}
}

// timerIn builds a timer in the requested status, started at 10:00:00.
// paused: paused at 10:05:00 (reason pause). finished: finished at 10:05:00.
func timerIn(t *testing.T, status domain.TimerStatus) *domain.Timer {
	t.Helper()
	tm := domain.StartTimer(mustKey(t, "PROJ-1"), at(10, 0, 0))
	switch status {
	case domain.StatusRunning:
	case domain.StatusPaused:
		mustPause(t, tm, at(10, 5, 0), domain.EndPause)
	case domain.StatusFinished:
		mustFinish(t, tm, at(10, 5, 0), domain.EndFinish)
	default:
		t.Fatalf("unknown status %q", status)
	}
	return tm
}

func TestStartTimer_IsRunningWithOneOpenSegment(t *testing.T) {
	key := mustKey(t, "PROJ-123")
	start := at(10, 0, 0)

	tm := domain.StartTimer(key, start)

	if tm.Status != domain.StatusRunning {
		t.Errorf("Status = %q, want %q", tm.Status, domain.StatusRunning)
	}
	if tm.CardKey != key {
		t.Errorf("CardKey = %q, want %q", tm.CardKey, key)
	}
	if !tm.StartedAt.Equal(start) {
		t.Errorf("StartedAt = %v, want %v", tm.StartedAt, start)
	}
	if !tm.FinishedAt.IsZero() {
		t.Errorf("FinishedAt = %v, want zero", tm.FinishedAt)
	}
	if tm.ID != 0 {
		t.Errorf("ID = %d, want 0 until storage assigns one", tm.ID)
	}
	if len(tm.Segments) != 1 {
		t.Fatalf("len(Segments) = %d, want 1", len(tm.Segments))
	}
	seg := tm.Segments[0]
	if !seg.IsOpen() {
		t.Errorf("segment is closed, want open: %+v", seg)
	}
	if !seg.StartedAt.Equal(tm.StartedAt) {
		t.Errorf("segment StartedAt = %v, want timer StartedAt %v", seg.StartedAt, tm.StartedAt)
	}
	if seg.EndReason != "" {
		t.Errorf("segment EndReason = %q, want empty while open", seg.EndReason)
	}
	open, ok := tm.OpenSegment()
	if !ok || !reflect.DeepEqual(open, seg) {
		t.Errorf("OpenSegment() = %+v, %v; want %+v, true", open, ok, seg)
	}
}

// RN-06: every instant is truncated to the second.
func TestStartTimer_TruncatesToSecond(t *testing.T) {
	raw := time.Date(2026, time.December, 16, 10, 0, 0, 900_000_000, time.UTC)
	want := at(10, 0, 0)

	tm := domain.StartTimer(mustKey(t, "PROJ-1"), raw)

	if !tm.StartedAt.Equal(want) {
		t.Errorf("StartedAt = %v, want %v", tm.StartedAt, want)
	}
	if !tm.Segments[0].StartedAt.Equal(want) {
		t.Errorf("segment StartedAt = %v, want %v", tm.Segments[0].StartedAt, want)
	}
}

func TestTimer_Pause_ClosesOpenSegment(t *testing.T) {
	reasons := []domain.EndReason{domain.EndPause, domain.EndIdle, domain.EndRecovery, domain.EndShutdown}

	for _, reason := range reasons {
		t.Run(string(reason), func(t *testing.T) {
			tm := timerIn(t, domain.StatusRunning)
			end := at(10, 5, 0)

			if err := tm.Pause(end, reason); err != nil {
				t.Fatalf("Pause(%v, %q): %v", end, reason, err)
			}

			if tm.Status != domain.StatusPaused {
				t.Errorf("Status = %q, want %q", tm.Status, domain.StatusPaused)
			}
			if len(tm.Segments) != 1 {
				t.Fatalf("len(Segments) = %d, want 1", len(tm.Segments))
			}
			seg := tm.Segments[0]
			if seg.IsOpen() {
				t.Errorf("segment still open: %+v", seg)
			}
			if !seg.EndedAt.Equal(end) {
				t.Errorf("EndedAt = %v, want %v", seg.EndedAt, end)
			}
			if seg.EndReason != reason {
				t.Errorf("EndReason = %q, want %q", seg.EndReason, reason)
			}
			if _, ok := tm.OpenSegment(); ok {
				t.Errorf("OpenSegment() reported an open segment on a paused timer")
			}
			if !tm.FinishedAt.IsZero() {
				t.Errorf("FinishedAt = %v, want zero", tm.FinishedAt)
			}
		})
	}
}

// RN-05: pausing requires a running timer.
func TestTimer_Pause_WhenNotRunning_ReturnsErrNotRunning(t *testing.T) {
	for _, status := range []domain.TimerStatus{domain.StatusPaused, domain.StatusFinished} {
		t.Run(string(status), func(t *testing.T) {
			tm := timerIn(t, status)
			before := snapshot(tm)

			err := tm.Pause(at(10, 30, 0), domain.EndPause)

			if !errors.Is(err, domain.ErrNotRunning) {
				t.Fatalf("Pause on %s timer: error = %v, want ErrNotRunning", status, err)
			}
			assertUnchanged(t, before, tm)
		})
	}
}

func TestTimer_Pause_BeforeSegmentStart_ReturnsErrTimeOutOfOrder(t *testing.T) {
	tests := []struct {
		name  string
		build func(t *testing.T) *domain.Timer
		when  time.Time
	}{
		{
			name:  "before the first segment",
			build: func(t *testing.T) *domain.Timer { return timerIn(t, domain.StatusRunning) },
			when:  at(9, 59, 59),
		},
		{
			name: "before the resumed segment but after the timer start",
			build: func(t *testing.T) *domain.Timer {
				tm := timerIn(t, domain.StatusPaused) // paused at 10:05
				mustResume(t, tm, at(10, 10, 0))
				return tm
			},
			when: at(10, 9, 59),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tm := tt.build(t)
			before := snapshot(tm)

			err := tm.Pause(tt.when, domain.EndPause)

			if !errors.Is(err, domain.ErrTimeOutOfOrder) {
				t.Fatalf("Pause(%v): error = %v, want ErrTimeOutOfOrder", tt.when, err)
			}
			assertUnchanged(t, before, tm)
		})
	}
}

func TestTimer_Pause_RejectsFinishReasons(t *testing.T) {
	reasons := []domain.EndReason{domain.EndFinish, domain.EndSwitch, "", "lunch"}

	for _, reason := range reasons {
		t.Run(string(reason), func(t *testing.T) {
			tm := timerIn(t, domain.StatusRunning)
			before := snapshot(tm)

			err := tm.Pause(at(10, 5, 0), reason)

			if !errors.Is(err, domain.ErrInvalidReason) {
				t.Fatalf("Pause with reason %q: error = %v, want ErrInvalidReason", reason, err)
			}
			assertUnchanged(t, before, tm)
		})
	}
}

func TestTimer_Resume_OpensNewSegment(t *testing.T) {
	tests := []struct {
		name string
		when time.Time
	}{
		{name: "later than the pause", when: at(10, 10, 0)},
		{name: "same second as the pause", when: at(10, 5, 0)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tm := timerIn(t, domain.StatusPaused) // paused at 10:05
			first := tm.Segments[0]

			if err := tm.Resume(tt.when); err != nil {
				t.Fatalf("Resume(%v): %v", tt.when, err)
			}

			if tm.Status != domain.StatusRunning {
				t.Errorf("Status = %q, want %q", tm.Status, domain.StatusRunning)
			}
			if len(tm.Segments) != 2 {
				t.Fatalf("len(Segments) = %d, want 2", len(tm.Segments))
			}
			if !reflect.DeepEqual(tm.Segments[0], first) {
				t.Errorf("first segment changed: got %+v, want %+v", tm.Segments[0], first)
			}
			last := tm.Segments[1]
			if !last.IsOpen() {
				t.Errorf("last segment closed, want open: %+v", last)
			}
			if !last.StartedAt.Equal(tt.when) {
				t.Errorf("last segment StartedAt = %v, want %v", last.StartedAt, tt.when)
			}
			if open, ok := tm.OpenSegment(); !ok || !reflect.DeepEqual(open, last) {
				t.Errorf("OpenSegment() = %+v, %v; want %+v, true", open, ok, last)
			}
			if !tm.StartedAt.Equal(at(10, 0, 0)) {
				t.Errorf("timer StartedAt = %v, want it kept at %v", tm.StartedAt, at(10, 0, 0))
			}
		})
	}
}

// RN-05: resuming requires a paused timer.
func TestTimer_Resume_WhenNotPaused_ReturnsErrNotPaused(t *testing.T) {
	for _, status := range []domain.TimerStatus{domain.StatusRunning, domain.StatusFinished} {
		t.Run(string(status), func(t *testing.T) {
			tm := timerIn(t, status)
			before := snapshot(tm)

			err := tm.Resume(at(10, 30, 0))

			if !errors.Is(err, domain.ErrNotPaused) {
				t.Fatalf("Resume on %s timer: error = %v, want ErrNotPaused", status, err)
			}
			assertUnchanged(t, before, tm)
		})
	}
}

func TestTimer_Resume_BeforeLastEnd_ReturnsErrTimeOutOfOrder(t *testing.T) {
	tm := timerIn(t, domain.StatusPaused) // paused at 10:05
	before := snapshot(tm)

	err := tm.Resume(at(10, 4, 59))

	if !errors.Is(err, domain.ErrTimeOutOfOrder) {
		t.Fatalf("Resume before the last segment end: error = %v, want ErrTimeOutOfOrder", err)
	}
	assertUnchanged(t, before, tm)
}

func TestTimer_Finish_FromRunning_ClosesSegment(t *testing.T) {
	for _, reason := range []domain.EndReason{domain.EndFinish, domain.EndSwitch} {
		t.Run(string(reason), func(t *testing.T) {
			tm := timerIn(t, domain.StatusRunning)
			end := at(10, 30, 0)

			if err := tm.Finish(end, reason); err != nil {
				t.Fatalf("Finish(%v, %q): %v", end, reason, err)
			}

			if tm.Status != domain.StatusFinished {
				t.Errorf("Status = %q, want %q", tm.Status, domain.StatusFinished)
			}
			if !tm.FinishedAt.Equal(end) {
				t.Errorf("FinishedAt = %v, want %v", tm.FinishedAt, end)
			}
			if len(tm.Segments) != 1 {
				t.Fatalf("len(Segments) = %d, want 1", len(tm.Segments))
			}
			seg := tm.Segments[0]
			if seg.IsOpen() {
				t.Errorf("segment still open: %+v", seg)
			}
			if !seg.EndedAt.Equal(end) {
				t.Errorf("EndedAt = %v, want %v", seg.EndedAt, end)
			}
			if seg.EndReason != reason {
				t.Errorf("EndReason = %q, want %q", seg.EndReason, reason)
			}
		})
	}
}

func TestTimer_Finish_FromPaused_KeepsSegments(t *testing.T) {
	tm := timerIn(t, domain.StatusPaused) // paused at 10:05 with reason pause
	segments := slices.Clone(tm.Segments)
	end := at(10, 20, 0)

	if err := tm.Finish(end, domain.EndFinish); err != nil {
		t.Fatalf("Finish(%v): %v", end, err)
	}

	if tm.Status != domain.StatusFinished {
		t.Errorf("Status = %q, want %q", tm.Status, domain.StatusFinished)
	}
	if !tm.FinishedAt.Equal(end) {
		t.Errorf("FinishedAt = %v, want %v", tm.FinishedAt, end)
	}
	if !reflect.DeepEqual(tm.Segments, segments) {
		t.Errorf("Segments = %+v, want unchanged %+v", tm.Segments, segments)
	}
}

func TestTimer_Finish_Twice_ReturnsErrAlreadyFinished(t *testing.T) {
	tm := timerIn(t, domain.StatusRunning)
	mustFinish(t, tm, at(10, 30, 0), domain.EndFinish)
	before := snapshot(tm)

	err := tm.Finish(at(10, 40, 0), domain.EndFinish)

	if !errors.Is(err, domain.ErrAlreadyFinished) {
		t.Fatalf("second Finish: error = %v, want ErrAlreadyFinished", err)
	}
	assertUnchanged(t, before, tm)
}

func TestTimer_Finish_RejectsPauseReasons(t *testing.T) {
	reasons := []domain.EndReason{domain.EndPause, domain.EndIdle, domain.EndRecovery, domain.EndShutdown, ""}

	for _, status := range []domain.TimerStatus{domain.StatusRunning, domain.StatusPaused} {
		for _, reason := range reasons {
			t.Run(string(status)+"/"+string(reason), func(t *testing.T) {
				tm := timerIn(t, status)
				before := snapshot(tm)

				err := tm.Finish(at(10, 30, 0), reason)

				if !errors.Is(err, domain.ErrInvalidReason) {
					t.Fatalf("Finish with reason %q: error = %v, want ErrInvalidReason", reason, err)
				}
				assertUnchanged(t, before, tm)
			})
		}
	}
}

func TestTimer_Finish_BeforeLastInstant_ReturnsErrTimeOutOfOrder(t *testing.T) {
	tests := []struct {
		name   string
		status domain.TimerStatus
		when   time.Time
	}{
		{name: "running, before the open segment start", status: domain.StatusRunning, when: at(9, 59, 59)},
		{name: "paused, before the last segment end", status: domain.StatusPaused, when: at(10, 4, 59)},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tm := timerIn(t, tt.status)
			before := snapshot(tm)

			err := tm.Finish(tt.when, domain.EndFinish)

			if !errors.Is(err, domain.ErrTimeOutOfOrder) {
				t.Fatalf("Finish(%v): error = %v, want ErrTimeOutOfOrder", tt.when, err)
			}
			assertUnchanged(t, before, tm)
		})
	}
}

func TestTimer_ElapsedSeconds_SumsClosedAndOpenSegments(t *testing.T) {
	tm := domain.StartTimer(mustKey(t, "PROJ-1"), at(10, 0, 0))
	mustPause(t, tm, at(10, 1, 0), domain.EndPause) // 60 s
	mustResume(t, tm, at(10, 5, 0))
	mustPause(t, tm, at(10, 5, 30), domain.EndIdle) // 30 s
	mustResume(t, tm, at(10, 10, 0))                // open: 15 s at 10:10:15

	if got := tm.ElapsedSeconds(at(10, 10, 15)); got != 105 {
		t.Fatalf("ElapsedSeconds = %d, want 105", got)
	}

	// After finishing, "now" no longer matters.
	mustFinish(t, tm, at(10, 10, 15), domain.EndFinish)
	if got := tm.ElapsedSeconds(at(18, 0, 0)); got != 105 {
		t.Fatalf("ElapsedSeconds after Finish = %d, want 105", got)
	}
}

// RN-06: a pause in the same second as the start yields a valid 0 s segment.
func TestTimer_ElapsedSeconds_AllowsZeroLengthSegments(t *testing.T) {
	start := time.Date(2026, time.December, 16, 10, 0, 0, 200_000_000, time.UTC)
	pause := time.Date(2026, time.December, 16, 10, 0, 0, 800_000_000, time.UTC)

	tm := domain.StartTimer(mustKey(t, "PROJ-1"), start)
	mustPause(t, tm, pause, domain.EndPause)

	if got := tm.Segments[0].DurationSeconds(at(11, 0, 0)); got != 0 {
		t.Errorf("segment DurationSeconds = %d, want 0", got)
	}
	if got := tm.ElapsedSeconds(at(11, 0, 0)); got != 0 {
		t.Errorf("ElapsedSeconds = %d, want 0", got)
	}
}

func TestTimer_TruncatesEveryInstant(t *testing.T) {
	ms := func(hour, minute, second, millis int) time.Time {
		return at(hour, minute, second).Add(time.Duration(millis) * time.Millisecond)
	}

	tm := domain.StartTimer(mustKey(t, "PROJ-1"), ms(10, 0, 0, 999))
	mustPause(t, tm, ms(10, 1, 0, 999), domain.EndPause)
	mustResume(t, tm, ms(10, 2, 0, 500))
	if got := tm.ElapsedSeconds(ms(10, 2, 10, 999)); got != 70 {
		t.Errorf("ElapsedSeconds with fractional now = %d, want 70", got)
	}
	mustFinish(t, tm, ms(10, 3, 0, 1), domain.EndFinish)

	want := []time.Time{at(10, 0, 0), at(10, 1, 0), at(10, 2, 0), at(10, 3, 0)}
	got := []time.Time{tm.Segments[0].StartedAt, tm.Segments[0].EndedAt, tm.Segments[1].StartedAt, tm.Segments[1].EndedAt}
	for i := range want {
		if !got[i].Equal(want[i]) {
			t.Errorf("instant %d = %v, want %v", i, got[i], want[i])
		}
	}
	if !tm.FinishedAt.Equal(at(10, 3, 0)) {
		t.Errorf("FinishedAt = %v, want %v", tm.FinishedAt, at(10, 3, 0))
	}
}

func TestTimer_LastEndReason(t *testing.T) {
	tm := domain.StartTimer(mustKey(t, "PROJ-1"), at(10, 0, 0))
	if got := tm.LastEndReason(); got != "" {
		t.Fatalf("LastEndReason on a fresh timer = %q, want empty", got)
	}

	mustPause(t, tm, at(10, 5, 0), domain.EndIdle)
	if got := tm.LastEndReason(); got != domain.EndIdle {
		t.Fatalf("LastEndReason after idle pause = %q, want %q", got, domain.EndIdle)
	}

	// An open segment does not hide the last closed one.
	mustResume(t, tm, at(10, 10, 0))
	if got := tm.LastEndReason(); got != domain.EndIdle {
		t.Fatalf("LastEndReason after resume = %q, want %q", got, domain.EndIdle)
	}

	mustFinish(t, tm, at(10, 20, 0), domain.EndSwitch)
	if got := tm.LastEndReason(); got != domain.EndSwitch {
		t.Fatalf("LastEndReason after switch = %q, want %q", got, domain.EndSwitch)
	}
}

func TestSegment_DurationSeconds(t *testing.T) {
	tests := []struct {
		name string
		seg  domain.Segment
		now  time.Time
		want int64
	}{
		{
			name: "closed ignores now",
			seg:  domain.Segment{StartedAt: at(10, 0, 0), EndedAt: at(10, 1, 30), EndReason: domain.EndPause},
			now:  at(12, 0, 0),
			want: 90,
		},
		{
			name: "closed with zero length",
			seg:  domain.Segment{StartedAt: at(10, 0, 0), EndedAt: at(10, 0, 0), EndReason: domain.EndPause},
			now:  at(12, 0, 0),
			want: 0,
		},
		{
			name: "open counts until now",
			seg:  domain.Segment{StartedAt: at(10, 0, 0)},
			now:  at(10, 0, 45),
			want: 45,
		},
		{
			name: "open truncates a fractional now",
			seg:  domain.Segment{StartedAt: at(10, 0, 0)},
			now:  at(10, 0, 45).Add(900 * time.Millisecond),
			want: 45,
		},
		{
			name: "open with now before start is never negative",
			seg:  domain.Segment{StartedAt: at(10, 0, 0)},
			now:  at(9, 59, 0),
			want: 0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.seg.DurationSeconds(tt.now); got != tt.want {
				t.Fatalf("DurationSeconds(%v) = %d, want %d", tt.now, got, tt.want)
			}
			if wantOpen := tt.seg.EndedAt.IsZero(); tt.seg.IsOpen() != wantOpen {
				t.Fatalf("IsOpen() = %v, want %v", tt.seg.IsOpen(), wantOpen)
			}
		})
	}
}
