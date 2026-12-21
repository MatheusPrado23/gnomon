import { useCallback, useEffect, useRef, useState } from 'react';
import {
  finishTimer,
  getActiveTimer,
  onTimerChanged,
  pauseTimer,
  resumeTimer,
  startTimer,
} from '../api/timer';
import type { ActiveTimer } from '../api/types';

export interface ActiveTimerState {
  /** null until the first load; after finish() it is the finished timer. */
  timer: ActiveTimer | null;
  /** Message of the last failed call; null after a successful one. */
  error: string | null;
  /** True while a command is running. */
  busy: boolean;
  start(cardKey: string): Promise<void>;
  pause(): Promise<void>;
  resume(): Promise<void>;
  finish(): Promise<void>;
  refresh(): Promise<void>;
}

// The api layer rejects with Error; anything else is shown as text.
function messageOf(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

/**
 * useActiveTimer holds the timer state: it loads the active timer on mount,
 * follows timer:changed and runs the commands. Commands never reject: a
 * failure keeps the timer and exposes the message in error.
 */
export function useActiveTimer(): ActiveTimerState {
  const [timer, setTimer] = useState<ActiveTimer | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [pending, setPending] = useState(0);
  // version counts the timer updates, so a load that started before a newer
  // update (event or command reply) does not overwrite it.
  const version = useRef(0);

  const apply = useCallback((t: ActiveTimer) => {
    version.current += 1;
    setTimer(t);
  }, []);

  const refresh = useCallback(async () => {
    const startedAt = version.current;
    try {
      const t = await getActiveTimer();
      if (version.current === startedAt) {
        apply(t);
        setError(null);
      }
    } catch (e) {
      setError(messageOf(e));
    }
  }, [apply]);

  useEffect(() => {
    // Subscribe before loading so no change is missed in between.
    const unsubscribe = onTimerChanged(apply);
    void refresh();
    return unsubscribe;
  }, [apply, refresh]);

  const run = useCallback(
    async (command: () => Promise<ActiveTimer>) => {
      setPending((n) => n + 1);
      try {
        apply(await command());
        setError(null);
      } catch (e) {
        setError(messageOf(e));
      } finally {
        setPending((n) => n - 1);
      }
    },
    [apply],
  );

  const start = useCallback((cardKey: string) => run(() => startTimer(cardKey)), [run]);
  const pause = useCallback(() => run(pauseTimer), [run]);
  const resume = useCallback(() => run(resumeTimer), [run]);
  const finish = useCallback(() => run(finishTimer), [run]);

  return { timer, error, busy: pending > 0, start, pause, resume, finish, refresh };
}
