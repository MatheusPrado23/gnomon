import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { act, renderHook } from '@testing-library/react';
import type { ActiveTimer } from '../api/types';
import { useElapsed } from './useElapsed';

// docs/arquitetura.md §9: elapsed = elapsedSeconds + (now − arrival of the
// reply), refreshed every second; there is no tick event from the backend.

function timerWith(status: ActiveTimer['status'], elapsedSeconds: number): ActiveTimer {
  return {
    active: status === 'running' || status === 'paused',
    timerId: 1,
    cardKey: 'PROJ-1',
    status,
    elapsedSeconds,
    runningSince: status === 'running' ? 1_766_000_000 : 0,
    lastEndReason: status === 'paused' ? 'pause' : '',
  };
}

function renderElapsed(timer: ActiveTimer | null) {
  return renderHook(({ timer }: { timer: ActiveTimer | null }) => useElapsed(timer), {
    initialProps: { timer },
  });
}

function advance(ms: number) {
  act(() => {
    vi.advanceTimersByTime(ms);
  });
}

beforeEach(() => {
  vi.useFakeTimers();
  vi.setSystemTime(new Date('2026-12-17T12:00:00Z'));
});

afterEach(() => {
  vi.useRealTimers();
});

describe('useElapsed', () => {
  it('conta segundos enquanto o timer está rodando', () => {
    const { result } = renderElapsed(timerWith('running', 100));
    expect(result.current).toBe(100);

    advance(3000);

    expect(result.current).toBe(103);
  });

  it('fica parado quando o timer está pausado', () => {
    const { result } = renderElapsed(timerWith('paused', 100));
    expect(result.current).toBe(100);

    advance(10_000);

    expect(result.current).toBe(100);
    expect(vi.getTimerCount()).toBe(0);
  });

  it('reinicia a base quando o timer muda', () => {
    const { result, rerender } = renderElapsed(timerWith('running', 100));
    advance(5000);
    expect(result.current).toBe(105);

    rerender({ timer: timerWith('running', 200) });
    expect(result.current).toBe(200);
    advance(2000);
    expect(result.current).toBe(202);

    // A new reply with the same values is a new base too: elapsedSeconds is
    // measured at the moment of the reply.
    rerender({ timer: timerWith('running', 100) });
    expect(result.current).toBe(100);
    advance(1000);
    expect(result.current).toBe(101);
  });

  it('arredonda para baixo os segundos parciais', () => {
    const { result } = renderElapsed(timerWith('running', 100));

    advance(999);
    expect(result.current).toBe(100);

    advance(1);
    expect(result.current).toBe(101);
  });

  it('devolve zero sem timer', () => {
    const { result } = renderElapsed(null);

    advance(5000);

    expect(result.current).toBe(0);
    expect(vi.getTimerCount()).toBe(0);
  });

  it('mostra o total do timer finalizado sem contar', () => {
    const { result } = renderElapsed(timerWith('finished', 3900));

    advance(5000);

    expect(result.current).toBe(3900);
    expect(vi.getTimerCount()).toBe(0);
  });

  it('para de contar quando o timer passa a pausado', () => {
    const { result, rerender } = renderElapsed(timerWith('running', 100));
    advance(4000);
    expect(result.current).toBe(104);

    rerender({ timer: timerWith('paused', 104) });
    advance(10_000);

    expect(result.current).toBe(104);
    expect(vi.getTimerCount()).toBe(0);
  });

  it('limpa o intervalo ao desmontar', () => {
    const { unmount } = renderElapsed(timerWith('running', 100));
    expect(vi.getTimerCount()).toBe(1);

    unmount();

    expect(vi.getTimerCount()).toBe(0);
  });
});
