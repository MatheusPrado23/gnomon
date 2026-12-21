import { beforeEach, describe, expect, it, vi } from 'vitest';
import { Events } from '@wailsio/runtime';
import { TimerService } from '../../bindings/apontador/internal/desktop';
import {
  finishTimer,
  getActiveTimer,
  getDailySummary,
  getRecentTimers,
  getSummary,
  onIdlePaused,
  onTimerChanged,
  pauseTimer,
  resumeTimer,
  startTimer,
  toErrorMessage,
} from './timer';
import type { ActiveTimer, DailySummaryView, IdlePausedEvent, RecentTimer, SummaryView } from './types';

vi.mock('@wailsio/runtime', () => ({
  Events: { On: vi.fn() },
}));

vi.mock('../../bindings/apontador/internal/desktop', () => ({
  TimerService: {
    Start: vi.fn(),
    Pause: vi.fn(),
    Resume: vi.fn(),
    Finish: vi.fn(),
    Active: vi.fn(),
    Summary: vi.fn(),
    RecentTimers: vi.fn(),
    DailySummary: vi.fn(),
  },
}));

// The generated events module registers event data creators with the real
// runtime; the test only needs the event names (docs/arquitetura.md §8).
vi.mock('../../bindings/events', () => ({
  TimerChanged: 'timer:changed',
  TimerIdlePaused: 'timer:idle-paused',
}));

const runningTimer: ActiveTimer = {
  active: true,
  timerId: 7,
  cardKey: 'PROJ-123',
  status: 'running',
  elapsedSeconds: 125,
  runningSince: 1_765_000_000,
  lastEndReason: '',
};

async function rejectionOf(promise: Promise<unknown>): Promise<unknown> {
  try {
    await promise;
  } catch (e) {
    return e;
  }
  throw new Error('promise resolved, want a rejection');
}

beforeEach(() => {
  vi.resetAllMocks();
});

describe('comandos do timer', () => {
  it('startTimer repassa o código do card ao backend', async () => {
    vi.mocked(TimerService.Start).mockResolvedValue(runningTimer);

    await expect(startTimer('PROJ-123')).resolves.toEqual(runningTimer);

    expect(TimerService.Start).toHaveBeenCalledTimes(1);
    expect(TimerService.Start).toHaveBeenCalledWith('PROJ-123');
  });

  it('pauseTimer, resumeTimer, finishTimer e getActiveTimer devolvem o ActiveTimer do backend', async () => {
    const paused: ActiveTimer = { ...runningTimer, status: 'paused', runningSince: 0, lastEndReason: 'pause' };
    const finished: ActiveTimer = { ...runningTimer, active: false, status: 'finished', runningSince: 0 };
    vi.mocked(TimerService.Pause).mockResolvedValue(paused);
    vi.mocked(TimerService.Resume).mockResolvedValue(runningTimer);
    vi.mocked(TimerService.Finish).mockResolvedValue(finished);
    vi.mocked(TimerService.Active).mockResolvedValue(runningTimer);

    await expect(pauseTimer()).resolves.toEqual(paused);
    await expect(resumeTimer()).resolves.toEqual(runningTimer);
    await expect(finishTimer()).resolves.toEqual(finished);
    await expect(getActiveTimer()).resolves.toEqual(runningTimer);

    expect(TimerService.Pause).toHaveBeenCalledTimes(1);
    expect(TimerService.Resume).toHaveBeenCalledTimes(1);
    expect(TimerService.Finish).toHaveBeenCalledTimes(1);
    expect(TimerService.Active).toHaveBeenCalledTimes(1);
  });

  it('erros do backend viram Error com mensagem de texto', async () => {
    const cases: Array<{ rejection: unknown; message: string }> = [
      { rejection: 'Código de card inválido. Use o formato PROJ-123.', message: 'Código de card inválido. Use o formato PROJ-123.' },
      { rejection: { message: 'Nenhum timer ativo.' }, message: 'Nenhum timer ativo.' },
      { rejection: new Error('Erro inesperado. Detalhes no log.'), message: 'Erro inesperado. Detalhes no log.' },
    ];

    for (const { rejection, message } of cases) {
      vi.mocked(TimerService.Start).mockRejectedValueOnce(rejection);

      const err = await rejectionOf(startTimer('PROJ-123'));

      expect(err, JSON.stringify(rejection)).toBeInstanceOf(Error);
      expect((err as Error).message).toBe(message);
    }
  });

  it('todos os comandos convertem a rejeição do backend em Error', async () => {
    vi.mocked(TimerService.Pause).mockRejectedValue('Nenhum timer rodando.');
    vi.mocked(TimerService.Resume).mockRejectedValue('Nenhum timer pausado.');
    vi.mocked(TimerService.Finish).mockRejectedValue('Nenhum timer ativo.');
    vi.mocked(TimerService.Active).mockRejectedValue({ message: 'Erro inesperado. Detalhes no log.' });
    vi.mocked(TimerService.Summary).mockRejectedValue('Período inválido.');

    const cases: Array<[Promise<unknown>, string]> = [
      [pauseTimer(), 'Nenhum timer rodando.'],
      [resumeTimer(), 'Nenhum timer pausado.'],
      [finishTimer(), 'Nenhum timer ativo.'],
      [getActiveTimer(), 'Erro inesperado. Detalhes no log.'],
      [getSummary({ period: 'today', from: '', to: '' }), 'Período inválido.'],
    ];

    for (const [promise, message] of cases) {
      const err = await rejectionOf(promise);
      expect(err, message).toBeInstanceOf(Error);
      expect((err as Error).message).toBe(message);
    }
  });
});

describe('getSummary', () => {
  it('getSummary repassa o pedido e devolve o resumo', async () => {
    const view: SummaryView = {
      from: 1_765_000_000,
      to: 1_765_086_400,
      totalSeconds: 5400,
      cards: [
        { cardKey: 'PROJ-1', seconds: 3600 },
        { cardKey: 'PROJ-2', seconds: 1800 },
      ],
    };
    vi.mocked(TimerService.Summary).mockResolvedValue(view);

    const req = { period: 'custom', from: '2026-12-01', to: '2026-12-17' } as const;
    await expect(getSummary(req)).resolves.toEqual(view);

    expect(TimerService.Summary).toHaveBeenCalledWith(req);
  });

  it('getSummary troca cards nulo por lista vazia', async () => {
    vi.mocked(TimerService.Summary).mockResolvedValue({ from: 1, to: 2, totalSeconds: 0, cards: null });

    const view = await getSummary({ period: 'today', from: '', to: '' });

    expect(view.cards).toEqual([]);
  });
});

describe('getRecentTimers', () => {
  it('getRecentTimers repassa o limite e devolve os timers', async () => {
    const timers: RecentTimer[] = [
      { timerId: 9, cardKey: 'PROJ-2', finishedAt: 1_797_431_400, seconds: 3600 },
      { timerId: 4, cardKey: 'PROJ-1', finishedAt: 1_797_423_300, seconds: 1800 },
    ];
    vi.mocked(TimerService.RecentTimers).mockResolvedValue(timers);

    await expect(getRecentTimers(3)).resolves.toEqual(timers);

    expect(TimerService.RecentTimers).toHaveBeenCalledTimes(1);
    expect(TimerService.RecentTimers).toHaveBeenCalledWith(3);
  });

  it('getRecentTimers troca lista nula por vazia', async () => {
    vi.mocked(TimerService.RecentTimers).mockResolvedValue(null);

    await expect(getRecentTimers(10)).resolves.toEqual([]);
  });
});

describe('getDailySummary', () => {
  it('getDailySummary repassa o pedido e devolve os dias', async () => {
    const view: DailySummaryView = {
      from: 1_797_217_200,
      to: 1_797_822_000,
      days: [
        {
          date: '2026-12-16',
          totalSeconds: 5400,
          cards: [
            { cardKey: 'PROJ-2', seconds: 3600 },
            { cardKey: 'PROJ-1', seconds: 1800 },
          ],
        },
        { date: '2026-12-15', totalSeconds: 600, cards: [{ cardKey: 'PROJ-1', seconds: 600 }] },
      ],
    };
    vi.mocked(TimerService.DailySummary).mockResolvedValue(view);

    const req = { period: 'week', from: '', to: '' } as const;
    await expect(getDailySummary(req)).resolves.toEqual(view);

    expect(TimerService.DailySummary).toHaveBeenCalledTimes(1);
    expect(TimerService.DailySummary).toHaveBeenCalledWith(req);
  });

  it('getDailySummary troca listas nulas por vazias', async () => {
    const req = { period: 'all', from: '', to: '' } as const;
    vi.mocked(TimerService.DailySummary).mockResolvedValueOnce({ from: 1, to: 2, days: null });
    vi.mocked(TimerService.DailySummary).mockResolvedValueOnce({
      from: 1,
      to: 2,
      days: [{ date: '2026-12-16', totalSeconds: 0, cards: null }],
    });

    await expect(getDailySummary(req)).resolves.toEqual({ from: 1, to: 2, days: [] });
    await expect(getDailySummary(req)).resolves.toEqual({
      from: 1,
      to: 2,
      days: [{ date: '2026-12-16', totalSeconds: 0, cards: [] }],
    });
  });

  it('getRecentTimers e getDailySummary convertem a rejeição do backend em Error', async () => {
    vi.mocked(TimerService.RecentTimers).mockRejectedValue('Erro inesperado. Detalhes no log.');
    vi.mocked(TimerService.DailySummary).mockRejectedValue({ message: 'Período inválido.' });

    const cases: Array<[Promise<unknown>, string]> = [
      [getRecentTimers(10), 'Erro inesperado. Detalhes no log.'],
      [getDailySummary({ period: 'custom', from: '2026-12-03', to: '2026-12-01' }), 'Período inválido.'],
    ];

    for (const [promise, message] of cases) {
      const err = await rejectionOf(promise);
      expect(err, message).toBeInstanceOf(Error);
      expect((err as Error).message).toBe(message);
    }
  });
});

describe('toErrorMessage', () => {
  it('toErrorMessage extrai o texto de Error, string e objeto com message', () => {
    expect(toErrorMessage(new Error('falhou'))).toBe('falhou');
    expect(toErrorMessage('falhou')).toBe('falhou');
    expect(toErrorMessage({ message: 'falhou' })).toBe('falhou');
  });

  it('toErrorMessage usa mensagem genérica quando não há texto', () => {
    const generic = 'Erro inesperado.';
    for (const value of [undefined, null, 42, {}, { message: 42 }, '', '   ', new Error('')]) {
      expect(toErrorMessage(value), String(value)).toBe(generic);
    }
  });
});

describe('eventos', () => {
  it('onTimerChanged entrega o payload e devolve função que cancela a inscrição', () => {
    const unsubscribe = vi.fn();
    vi.mocked(Events.On).mockReturnValue(unsubscribe);
    const received: ActiveTimer[] = [];

    const cancel = onTimerChanged((t) => received.push(t));

    expect(Events.On).toHaveBeenCalledTimes(1);
    const [eventName, handler] = vi.mocked(Events.On).mock.calls[0];
    expect(eventName).toBe('timer:changed');

    handler({ name: 'timer:changed', data: runningTimer });
    expect(received).toEqual([runningTimer]);

    expect(unsubscribe).not.toHaveBeenCalled();
    cancel();
    expect(unsubscribe).toHaveBeenCalledTimes(1);
  });

  it('onIdlePaused entrega o payload e devolve função que cancela a inscrição', () => {
    const unsubscribe = vi.fn();
    vi.mocked(Events.On).mockReturnValue(unsubscribe);
    const received: IdlePausedEvent[] = [];
    const payload: IdlePausedEvent = { cardKey: 'PROJ-123', pausedAt: 1_765_000_300, idleSeconds: 300 };

    const cancel = onIdlePaused((e) => received.push(e));

    expect(Events.On).toHaveBeenCalledTimes(1);
    const [eventName, handler] = vi.mocked(Events.On).mock.calls[0];
    expect(eventName).toBe('timer:idle-paused');

    handler({ name: 'timer:idle-paused', data: payload });
    expect(received).toEqual([payload]);

    cancel();
    expect(unsubscribe).toHaveBeenCalledTimes(1);
  });
});
