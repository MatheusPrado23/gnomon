import { beforeEach, describe, expect, it, vi, type Mock } from 'vitest';
import { act, renderHook } from '@testing-library/react';
import {
  finishTimer,
  getActiveTimer,
  onTimerChanged,
  pauseTimer,
  resumeTimer,
  startTimer,
} from '../api/timer';
import type { ActiveTimer } from '../api/types';
import { useActiveTimer } from './useActiveTimer';

// An explicit factory keeps the real Wails runtime out of the test.
vi.mock('../api/timer', () => ({
  getActiveTimer: vi.fn(),
  startTimer: vi.fn(),
  pauseTimer: vi.fn(),
  resumeTimer: vi.fn(),
  finishTimer: vi.fn(),
  onTimerChanged: vi.fn(),
}));

const noTimer: ActiveTimer = {
  active: false,
  timerId: 0,
  cardKey: '',
  status: '',
  elapsedSeconds: 0,
  runningSince: 0,
  lastEndReason: '',
};

const running: ActiveTimer = {
  active: true,
  timerId: 1,
  cardKey: 'PROJ-1',
  status: 'running',
  elapsedSeconds: 120,
  runningSince: 1_766_000_000,
  lastEndReason: '',
};

const paused: ActiveTimer = { ...running, status: 'paused', runningSince: 0, lastEndReason: 'pause' };

const finished: ActiveTimer = { ...running, active: false, status: 'finished', runningSince: 0, elapsedSeconds: 3900 };

function deferred<T>() {
  let resolve!: (value: T) => void;
  let reject!: (reason: unknown) => void;
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

// flush lets pending promise callbacks (and the state updates they make) run.
async function flush() {
  await act(async () => {});
}

async function renderLoaded(initial: ActiveTimer = running) {
  vi.mocked(getActiveTimer).mockResolvedValue(initial);
  const hook = renderHook(() => useActiveTimer());
  await flush();
  return hook;
}

function timerChangedCallback(): (t: ActiveTimer) => void {
  expect(onTimerChanged).toHaveBeenCalledTimes(1);
  return vi.mocked(onTimerChanged).mock.calls[0][0];
}

let unsubscribe: Mock<() => void>;

beforeEach(() => {
  vi.resetAllMocks();
  unsubscribe = vi.fn<() => void>();
  vi.mocked(onTimerChanged).mockReturnValue(unsubscribe);
  vi.mocked(getActiveTimer).mockResolvedValue(noTimer);
});

describe('useActiveTimer', () => {
  it('carrega o timer ativo ao montar', async () => {
    vi.mocked(getActiveTimer).mockResolvedValue(running);

    const { result } = renderHook(() => useActiveTimer());
    expect(result.current.timer).toBeNull();

    await flush();

    expect(getActiveTimer).toHaveBeenCalledTimes(1);
    expect(result.current.timer).toEqual(running);
    expect(result.current.error).toBeNull();
    expect(result.current.busy).toBe(false);
  });

  it('atualiza quando chega o evento timer:changed', async () => {
    const { result } = await renderLoaded(running);
    const onChanged = timerChangedCallback();

    act(() => onChanged(paused));

    expect(result.current.timer).toEqual(paused);
  });

  it('expõe a mensagem de erro de um comando', async () => {
    const { result } = await renderLoaded(running);
    vi.mocked(startTimer).mockRejectedValue(new Error('Código de card inválido. Use o formato PROJ-123.'));

    await act(() => result.current.start('PROJ'));

    expect(result.current.error).toBe('Código de card inválido. Use o formato PROJ-123.');
    expect(result.current.timer).toEqual(running);
    expect(result.current.busy).toBe(false);
  });

  it('limpa o erro após um comando bem-sucedido', async () => {
    const { result } = await renderLoaded(running);
    vi.mocked(startTimer).mockRejectedValue(new Error('Código de card inválido. Use o formato PROJ-123.'));
    vi.mocked(pauseTimer).mockResolvedValue(paused);

    await act(() => result.current.start('PROJ'));
    expect(result.current.error).not.toBeNull();

    await act(() => result.current.pause());

    expect(result.current.error).toBeNull();
    expect(result.current.timer).toEqual(paused);
  });

  it('cancela a inscrição ao desmontar', async () => {
    const { unmount } = await renderLoaded(running);
    expect(onTimerChanged).toHaveBeenCalledTimes(1);
    expect(unsubscribe).not.toHaveBeenCalled();

    unmount();

    expect(unsubscribe).toHaveBeenCalledTimes(1);
  });

  it('comandos chamam a api e guardam o timer devolvido', async () => {
    const { result } = await renderLoaded(noTimer);
    vi.mocked(startTimer).mockResolvedValue(running);
    vi.mocked(pauseTimer).mockResolvedValue(paused);
    vi.mocked(resumeTimer).mockResolvedValue(running);

    await act(() => result.current.start('PROJ-1'));
    expect(startTimer).toHaveBeenCalledWith('PROJ-1');
    expect(result.current.timer).toEqual(running);

    await act(() => result.current.pause());
    expect(pauseTimer).toHaveBeenCalledTimes(1);
    expect(result.current.timer).toEqual(paused);

    await act(() => result.current.resume());
    expect(resumeTimer).toHaveBeenCalledTimes(1);
    expect(result.current.timer).toEqual(running);
  });

  it('finish guarda o timer finalizado para mostrar o total', async () => {
    const { result } = await renderLoaded(running);
    vi.mocked(finishTimer).mockResolvedValue(finished);

    await act(() => result.current.finish());

    expect(finishTimer).toHaveBeenCalledTimes(1);
    expect(result.current.timer).toEqual(finished);
  });

  it('busy fica true enquanto o comando está em andamento', async () => {
    const { result } = await renderLoaded(running);
    const reply = deferred<ActiveTimer>();
    vi.mocked(pauseTimer).mockReturnValue(reply.promise);

    let command!: Promise<void>;
    act(() => {
      command = result.current.pause();
    });
    expect(result.current.busy).toBe(true);

    await act(async () => {
      reply.resolve(paused);
      await command;
    });

    expect(result.current.busy).toBe(false);
    expect(result.current.timer).toEqual(paused);
  });

  it('busy volta a false quando o comando falha', async () => {
    const { result } = await renderLoaded(running);
    const reply = deferred<ActiveTimer>();
    vi.mocked(finishTimer).mockReturnValue(reply.promise);

    let command!: Promise<void>;
    act(() => {
      command = result.current.finish();
    });
    expect(result.current.busy).toBe(true);

    await act(async () => {
      reply.reject(new Error('Nenhum timer ativo.'));
      await command;
    });

    expect(result.current.busy).toBe(false);
    expect(result.current.error).toBe('Nenhum timer ativo.');
  });

  it('expõe o erro quando o carregamento inicial falha', async () => {
    vi.mocked(getActiveTimer).mockRejectedValue(new Error('Erro inesperado. Detalhes no log.'));

    const { result } = renderHook(() => useActiveTimer());
    await flush();

    expect(result.current.timer).toBeNull();
    expect(result.current.error).toBe('Erro inesperado. Detalhes no log.');
  });

  it('refresh recarrega o timer ativo', async () => {
    const { result } = await renderLoaded(running);
    vi.mocked(getActiveTimer).mockResolvedValue(paused);

    await act(() => result.current.refresh());

    expect(getActiveTimer).toHaveBeenCalledTimes(2);
    expect(result.current.timer).toEqual(paused);
  });

  it('um evento que chega durante o carregamento prevalece sobre a resposta antiga', async () => {
    const load = deferred<ActiveTimer>();
    vi.mocked(getActiveTimer).mockReturnValue(load.promise);

    const { result } = renderHook(() => useActiveTimer());
    const onChanged = timerChangedCallback();
    act(() => onChanged(paused));

    await act(async () => {
      load.resolve(running);
      await load.promise;
    });

    expect(result.current.timer).toEqual(paused);
  });

  it('comandos não rejeitam: o erro fica no estado', async () => {
    const { result } = await renderLoaded(running);
    vi.mocked(resumeTimer).mockRejectedValue(new Error('Nenhum timer pausado.'));

    let outcome: unknown = 'pending';
    await act(async () => {
      outcome = await result.current.resume().then(
        () => 'resolved',
        () => 'rejected',
      );
    });

    expect(outcome).toBe('resolved');
    expect(result.current.error).toBe('Nenhum timer pausado.');
  });
});
