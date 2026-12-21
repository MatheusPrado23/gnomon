import { useEffect, useState } from 'react';
import type { ActiveTimer } from '../api/types';

// tick holds the seconds counted since a given timer object arrived. Keeping
// the timer next to the count means a new timer never shows the old count,
// not even for the render before its interval starts.
interface Tick {
  timer: ActiveTimer | null;
  seconds: number;
}

/**
 * useElapsed returns the live elapsed time of timer, in seconds, without a tick
 * from the backend (docs/arquitetura.md §9). While running it adds the whole
 * seconds since this timer object arrived to its elapsedSeconds, refreshed
 * every second; otherwise it returns elapsedSeconds (0 without a timer).
 */
export function useElapsed(timer: ActiveTimer | null): number {
  const [tick, setTick] = useState<Tick>({ timer, seconds: 0 });
  const running = timer?.status === 'running';

  useEffect(() => {
    if (timer?.status !== 'running') {
      return undefined;
    }
    const arrivedAt = Date.now();
    const id = setInterval(() => {
      const seconds = Math.max(0, Math.floor((Date.now() - arrivedAt) / 1000));
      setTick({ timer, seconds });
    }, 1000);
    return () => clearInterval(id);
  }, [timer]);

  const base = timer?.elapsedSeconds ?? 0;
  if (!running || tick.timer !== timer) {
    return base;
  }
  return base + tick.seconds;
}
