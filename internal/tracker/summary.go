package tracker

import (
	"context"
	"fmt"
	"time"

	"apontador/internal/domain"
)

// Summary returns the time spent per card inside p (RN-12). Open segments
// count until now. It is a query and does not notify.
func (s *Service) Summary(ctx context.Context, p domain.Period) (domain.Summary, error) {
	refs, err := s.repo.SegmentsOverlapping(ctx, p)
	if err != nil {
		return domain.Summary{}, fmt.Errorf("summary: load segments: %w", err)
	}
	return domain.Summarize(refs, p, s.now()), nil
}

// DailySummary returns the time per card inside p split by calendar day in
// loc, the most recent day first (see domain.SummarizeByDay). Open segments
// count until now. It is a query and does not notify.
func (s *Service) DailySummary(ctx context.Context, p domain.Period, loc *time.Location) ([]domain.DayTotal, error) {
	refs, err := s.repo.SegmentsOverlapping(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("daily summary: load segments: %w", err)
	}
	return domain.SummarizeByDay(refs, p, s.now(), loc), nil
}

// RecentTimers returns at most limit finished timers with more than 0 s, the
// most recently finished first. A limit below 1 returns none without reading
// the repository. It is a query and does not notify.
func (s *Service) RecentTimers(ctx context.Context, limit int) ([]domain.FinishedTimer, error) {
	if limit < 1 {
		return []domain.FinishedTimer{}, nil
	}
	timers, err := s.repo.FinishedTimers(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("recent timers: %w", err)
	}
	return timers, nil
}
