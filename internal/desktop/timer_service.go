// Package desktop is the layer the Wails app exposes to the frontend: simple
// methods with JSON DTOs, user messages in pt-BR, events, the bridge from the
// idle monitor and the database path. It does not import Wails (ADR-0008).
package desktop

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"apontador/internal/clock"
	"apontador/internal/domain"
	"apontador/internal/tracker"
)

// Tracker is the part of tracker.Service that desktop uses.
type Tracker interface {
	Start(ctx context.Context, rawKey string) (tracker.Snapshot, error)
	Pause(ctx context.Context) (tracker.Snapshot, error)
	Resume(ctx context.Context) (tracker.Snapshot, error)
	Finish(ctx context.Context) (tracker.Snapshot, error)
	Active(ctx context.Context) (tracker.Snapshot, error)
	Summary(ctx context.Context, p domain.Period) (domain.Summary, error)
	DailySummary(ctx context.Context, p domain.Period, loc *time.Location) ([]domain.DayTotal, error)
	RecentTimers(ctx context.Context, limit int) ([]domain.FinishedTimer, error)
	PauseForIdle(ctx context.Context, lastActivity time.Time) error
	Heartbeat(ctx context.Context) error
}

// TimerService is the service registered in Wails. Its exported methods are
// the frontend API (docs/arquitetura.md §8).
type TimerService struct {
	tr  Tracker
	loc *time.Location
	clk clock.Clock
	log *slog.Logger
}

// NewTimerService returns a TimerService. loc is the user's time zone, used
// for the summary periods; nil means time.Local. Unexpected errors are logged
// to log; nil discards them.
func NewTimerService(tr Tracker, loc *time.Location, clk clock.Clock, log *slog.Logger) *TimerService {
	if loc == nil {
		loc = time.Local
	}
	return &TimerService{tr: tr, loc: loc, clk: clk, log: orDiscard(log)}
}

// Start starts the card cardKey, as typed by the user (RN-01). A paused timer
// of the same card is resumed (RN-04); another active timer is finished
// first (RN-03).
func (s *TimerService) Start(cardKey string) (ActiveTimer, error) {
	return s.reply(s.tr.Start(context.Background(), cardKey))
}

// Pause pauses the running timer (RN-05).
func (s *TimerService) Pause() (ActiveTimer, error) {
	return s.reply(s.tr.Pause(context.Background()))
}

// Resume resumes the paused timer (RN-05).
func (s *TimerService) Resume() (ActiveTimer, error) {
	return s.reply(s.tr.Resume(context.Background()))
}

// Finish finishes the active timer and returns it: not active, status
// finished, with its total time (RN-05).
func (s *TimerService) Finish() (ActiveTimer, error) {
	return s.reply(s.tr.Finish(context.Background()))
}

// Active returns the active timer, or the zero ActiveTimer if there is none.
func (s *TimerService) Active() (ActiveTimer, error) {
	return s.reply(s.tr.Active(context.Background()))
}

// reply converts the result of a tracker command for the frontend.
func (s *TimerService) reply(snap tracker.Snapshot, err error) (ActiveTimer, error) {
	if err != nil {
		return ActiveTimer{}, userError(s.log, err)
	}
	return toActiveTimer(snap), nil
}

// Summary periods accepted in SummaryRequest.Period (RN-13).
const (
	periodToday  = "today"
	periodWeek   = "week"
	periodMonth  = "month"
	periodAll    = "all"
	periodCustom = "custom"
)

// dateLayout is the format of SummaryRequest.From and To.
const dateLayout = "2006-01-02"

// Summary returns the time per card in the requested period (RN-12).
func (s *TimerService) Summary(req SummaryRequest) (SummaryView, error) {
	p, err := s.period(req)
	if err != nil {
		return SummaryView{}, userError(s.log, err)
	}
	sum, err := s.tr.Summary(context.Background(), p)
	if err != nil {
		return SummaryView{}, userError(s.log, err)
	}
	return toSummaryView(sum), nil
}

// DailySummary returns the time per card in the requested period split by
// local day, the most recent day first. The period is resolved as in Summary.
func (s *TimerService) DailySummary(req SummaryRequest) (DailySummaryView, error) {
	p, err := s.period(req)
	if err != nil {
		return DailySummaryView{}, userError(s.log, err)
	}
	days, err := s.tr.DailySummary(context.Background(), p, s.loc)
	if err != nil {
		return DailySummaryView{}, userError(s.log, err)
	}
	return toDailySummaryView(p, days, s.loc), nil
}

// maxRecentTimers caps the limit of RecentTimers.
const maxRecentTimers = 50

// RecentTimers returns the latest finished timers with more than 0 s, the
// most recently finished first. limit is capped at 50; below 1 there are none.
func (s *TimerService) RecentTimers(limit int) ([]RecentTimer, error) {
	timers, err := s.tr.RecentTimers(context.Background(), min(limit, maxRecentTimers))
	if err != nil {
		return nil, userError(s.log, err)
	}
	return toRecentTimers(timers), nil
}

// period resolves req to a period. Today, week and month are computed at the
// clock's current instant in the service's location; custom covers the days
// From and To, both inclusive, in that location.
func (s *TimerService) period(req SummaryRequest) (domain.Period, error) {
	switch req.Period {
	case periodToday:
		return domain.Today(s.clk.Now(), s.loc), nil
	case periodWeek:
		return domain.ThisWeek(s.clk.Now(), s.loc), nil
	case periodMonth:
		return domain.ThisMonth(s.clk.Now(), s.loc), nil
	case periodAll:
		return domain.AllTime(), nil
	case periodCustom:
		return s.customPeriod(req.From, req.To)
	}
	return domain.Period{}, fmt.Errorf("%w: unknown period %q", errInvalidSummaryRequest, req.Period)
}

func (s *TimerService) customPeriod(from, to string) (domain.Period, error) {
	first, err := time.ParseInLocation(dateLayout, from, s.loc)
	if err != nil {
		return domain.Period{}, fmt.Errorf("%w: from: %w", errInvalidSummaryRequest, err)
	}
	last, err := time.ParseInLocation(dateLayout, to, s.loc)
	if err != nil {
		return domain.Period{}, fmt.Errorf("%w: to: %w", errInvalidSummaryRequest, err)
	}
	return domain.DayRange(first, last, s.loc)
}
