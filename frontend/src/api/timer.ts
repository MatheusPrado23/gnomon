// The only bridge to the Wails bindings and to @wailsio/runtime
// (docs/arquitetura.md §8 and §9). Components and hooks import from here.
import { Events } from '@wailsio/runtime';
import { TimerService } from '../../bindings/apontador/internal/desktop';
import type {
  ActiveTimer as BackendActiveTimer,
  DailySummaryView as BackendDailySummaryView,
  SummaryView as BackendSummaryView,
} from '../../bindings/apontador/internal/desktop';
import { TimerChanged, TimerIdlePaused } from '../../bindings/events';
import type {
  ActiveTimer,
  DailySummaryView,
  IdlePausedEvent,
  RecentTimer,
  SummaryRequest,
  SummaryView,
  TimerStatus,
} from './types';

/** Shown when a rejection carries no usable text. */
const GENERIC_ERROR_MESSAGE = 'Erro inesperado.';

/**
 * toErrorMessage extracts the text of a rejection: an Error (the runtime
 * rejects with RuntimeError), a string or an object with a string message.
 * Anything without text yields a generic pt-BR message.
 */
export function toErrorMessage(e: unknown): string {
  let text = '';
  if (typeof e === 'string') {
    text = e;
  } else if (e instanceof Error) {
    text = e.message;
  } else if (typeof e === 'object' && e !== null && 'message' in e && typeof e.message === 'string') {
    text = e.message;
  }
  text = text.trim();
  return text === '' ? GENERIC_ERROR_MESSAGE : text;
}

// call runs a binding and turns any rejection into an Error with a text message.
async function call<T>(fn: () => PromiseLike<T>): Promise<T> {
  try {
    return await fn();
  } catch (e) {
    throw new Error(toErrorMessage(e));
  }
}

function toActiveTimer(t: BackendActiveTimer): ActiveTimer {
  return { ...t, status: t.status as TimerStatus };
}

function toSummaryView(v: BackendSummaryView): SummaryView {
  return { ...v, cards: v.cards ?? [] };
}

function toDailySummaryView(v: BackendDailySummaryView): DailySummaryView {
  const days = (v.days ?? []).map((d) => ({ ...d, cards: d.cards ?? [] }));
  return { ...v, days };
}

/** startTimer starts the card as typed by the user; the backend normalizes it (RN-01). */
export async function startTimer(cardKey: string): Promise<ActiveTimer> {
  return toActiveTimer(await call(() => TimerService.Start(cardKey)));
}

export async function pauseTimer(): Promise<ActiveTimer> {
  return toActiveTimer(await call(() => TimerService.Pause()));
}

export async function resumeTimer(): Promise<ActiveTimer> {
  return toActiveTimer(await call(() => TimerService.Resume()));
}

/** finishTimer returns the finished timer: not active, status finished, with its total. */
export async function finishTimer(): Promise<ActiveTimer> {
  return toActiveTimer(await call(() => TimerService.Finish()));
}

/** getActiveTimer returns the active timer, or one with active=false and zeroed fields. */
export async function getActiveTimer(): Promise<ActiveTimer> {
  return toActiveTimer(await call(() => TimerService.Active()));
}

/** getSummary returns the time per card in the period; cards is never null. */
export async function getSummary(req: SummaryRequest): Promise<SummaryView> {
  return toSummaryView(await call(() => TimerService.Summary(req)));
}

/** getRecentTimers returns the latest finished timers, most recent first; the backend caps limit at 50. */
export async function getRecentTimers(limit: number): Promise<RecentTimer[]> {
  return (await call(() => TimerService.RecentTimers(limit))) ?? [];
}

/** getDailySummary returns the time per card in the period split by local day, most recent first; days and cards are never null. */
export async function getDailySummary(req: SummaryRequest): Promise<DailySummaryView> {
  return toDailySummaryView(await call(() => TimerService.DailySummary(req)));
}

/** onTimerChanged subscribes to timer:changed and returns the unsubscribe function. */
export function onTimerChanged(cb: (t: ActiveTimer) => void): () => void {
  return Events.On(TimerChanged, (ev) => cb(toActiveTimer(ev.data)));
}

/** onIdlePaused subscribes to timer:idle-paused and returns the unsubscribe function. */
export function onIdlePaused(cb: (e: IdlePausedEvent) => void): () => void {
  return Events.On(TimerIdlePaused, (ev) => cb(ev.data));
}
