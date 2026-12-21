// Frontend types mirroring the DTOs of internal/desktop (docs/arquitetura.md §8).
// Instants are Unix seconds (UTC); durations are whole seconds.

/** TimerStatus is the status of a timer; '' when there is no timer. */
export type TimerStatus = 'running' | 'paused' | 'finished' | '';

/** ActiveTimer is the state of the active timer (or of the one just finished). */
export interface ActiveTimer {
  active: boolean;
  timerId: number;
  cardKey: string;
  status: TimerStatus;
  /** Elapsed time at the moment of the reply. */
  elapsedSeconds: number;
  /** Start of the open segment; 0 unless running. */
  runningSince: number;
  /** Reason of the last closed segment. */
  lastEndReason: string;
}

/** SummaryPeriod is the period of a summary request. */
export type SummaryPeriod = 'today' | 'week' | 'month' | 'all' | 'custom';

/** SummaryRequest asks for the summary of a period. */
export interface SummaryRequest {
  period: SummaryPeriod;
  /** YYYY-MM-DD, custom only, inclusive. */
  from: string;
  /** YYYY-MM-DD, custom only, inclusive. */
  to: string;
}

/** CardTotal is the time spent on one card within a period. */
export interface CardTotal {
  cardKey: string;
  seconds: number;
}

/** SummaryView is the summary of the period [from, to). */
export interface SummaryView {
  from: number;
  to: number;
  totalSeconds: number;
  cards: CardTotal[];
}

/** RecentTimer is a finished timer with its total time. */
export interface RecentTimer {
  timerId: number;
  cardKey: string;
  /** Instant it was finished. */
  finishedAt: number;
  seconds: number;
}

/** DayTotal is the time per card within one local day. */
export interface DayTotal {
  /** YYYY-MM-DD, local day. */
  date: string;
  totalSeconds: number;
  cards: CardTotal[];
}

/** DailySummaryView is the summary of the period [from, to) split by local day, the most recent first. */
export interface DailySummaryView {
  from: number;
  to: number;
  days: DayTotal[];
}

/** IdlePausedEvent is the payload of the timer:idle-paused event (RN-08). */
export interface IdlePausedEvent {
  cardKey: string;
  pausedAt: number;
  idleSeconds: number;
}
