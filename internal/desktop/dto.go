package desktop

import (
	"time"

	"apontador/internal/domain"
	"apontador/internal/tracker"
)

// DTOs exchanged with the frontend, exactly as in docs/arquitetura.md §8:
// JSON in camelCase, instants as Unix seconds and durations in seconds.

// ActiveTimer is the state of the active timer (or of the timer just
// finished). With no timer every field is zero.
type ActiveTimer struct {
	Active         bool   `json:"active"`
	TimerID        int64  `json:"timerId"`
	CardKey        string `json:"cardKey"`
	Status         string `json:"status"`         // running | paused | finished | ""
	ElapsedSeconds int64  `json:"elapsedSeconds"` // at the moment of the reply
	RunningSince   int64  `json:"runningSince"`   // start of the open segment; 0 unless running
	LastEndReason  string `json:"lastEndReason"`  // reason of the last closed segment
}

// SummaryRequest asks for the summary of a period.
type SummaryRequest struct {
	Period string `json:"period"` // today | week | month | all | custom
	From   string `json:"from"`   // YYYY-MM-DD, custom only, inclusive
	To     string `json:"to"`     // YYYY-MM-DD, custom only, inclusive
}

// CardTotal is the time spent on one card within a period.
type CardTotal struct {
	CardKey string `json:"cardKey"`
	Seconds int64  `json:"seconds"`
}

// SummaryView is the summary of the period [From, To).
type SummaryView struct {
	From         int64       `json:"from"`
	To           int64       `json:"to"`
	TotalSeconds int64       `json:"totalSeconds"`
	Cards        []CardTotal `json:"cards"`
}

// RecentTimer is a finished timer with its total time.
type RecentTimer struct {
	TimerID    int64  `json:"timerId"`
	CardKey    string `json:"cardKey"`
	FinishedAt int64  `json:"finishedAt"` // Unix s
	Seconds    int64  `json:"seconds"`
}

// DayTotal is the time per card within one local day.
type DayTotal struct {
	Date         string      `json:"date"` // YYYY-MM-DD, local day
	TotalSeconds int64       `json:"totalSeconds"`
	Cards        []CardTotal `json:"cards"`
}

// DailySummaryView is the summary of the period [From, To) split by local
// day, the most recent day first.
type DailySummaryView struct {
	From int64      `json:"from"`
	To   int64      `json:"to"`
	Days []DayTotal `json:"days"`
}

// IdlePausedEvent is the payload of EventIdlePaused (RN-08).
type IdlePausedEvent struct {
	CardKey     string `json:"cardKey"`
	PausedAt    int64  `json:"pausedAt"`
	IdleSeconds int64  `json:"idleSeconds"`
}

// toActiveTimer converts a snapshot. RunningSince is 0 when the timer is not
// running, and the zero snapshot (no timer) gives the zero ActiveTimer,
// Status "" included.
func toActiveTimer(s tracker.Snapshot) ActiveTimer {
	return ActiveTimer{
		Active:         s.Active,
		TimerID:        s.TimerID,
		CardKey:        s.CardKey.String(),
		Status:         string(s.Status),
		ElapsedSeconds: s.ElapsedSeconds,
		RunningSince:   unixOrZero(s.RunningSince),
		LastEndReason:  string(s.LastEndReason),
	}
}

// toSummaryView converts a summary. Cards is never nil, so it is [] and not
// null in JSON.
func toSummaryView(s domain.Summary) SummaryView {
	return SummaryView{
		From:         s.Period.From.Unix(),
		To:           s.Period.To.Unix(),
		TotalSeconds: s.TotalSeconds,
		Cards:        toCardTotals(s.Cards),
	}
}

// toCardTotals converts card totals, keeping their order. The result is never
// nil.
func toCardTotals(cards []domain.CardTotal) []CardTotal {
	out := make([]CardTotal, 0, len(cards))
	for _, c := range cards {
		out = append(out, CardTotal{CardKey: c.CardKey.String(), Seconds: c.Seconds})
	}
	return out
}

// toRecentTimers converts finished timers, keeping their order. The result is
// never nil, so it is [] and not null in JSON.
func toRecentTimers(timers []domain.FinishedTimer) []RecentTimer {
	out := make([]RecentTimer, 0, len(timers))
	for _, t := range timers {
		out = append(out, RecentTimer{
			TimerID:    t.TimerID,
			CardKey:    t.CardKey.String(),
			FinishedAt: t.FinishedAt.Unix(),
			Seconds:    t.Seconds,
		})
	}
	return out
}

// toDailySummaryView converts the days of p, keeping their order. Date is
// the day's start in loc; Days and the cards of each day are never nil.
func toDailySummaryView(p domain.Period, days []domain.DayTotal, loc *time.Location) DailySummaryView {
	out := make([]DayTotal, 0, len(days))
	for _, d := range days {
		out = append(out, DayTotal{
			Date:         d.Day.From.In(loc).Format(dateLayout),
			TotalSeconds: d.TotalSeconds,
			Cards:        toCardTotals(d.Cards),
		})
	}
	return DailySummaryView{From: p.From.Unix(), To: p.To.Unix(), Days: out}
}

// toIdlePausedEvent converts an idle pause.
func toIdlePausedEvent(p tracker.IdlePause) IdlePausedEvent {
	return IdlePausedEvent{
		CardKey:     p.CardKey.String(),
		PausedAt:    unixOrZero(p.PausedAt),
		IdleSeconds: p.IdleSeconds,
	}
}

// unixOrZero returns t in Unix seconds, or 0 for the zero time (whose Unix
// value would be negative).
func unixOrZero(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.Unix()
}
