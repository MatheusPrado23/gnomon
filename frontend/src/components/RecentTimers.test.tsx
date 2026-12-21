import { afterEach, beforeEach, describe, expect, it, vi, type Mock } from 'vitest';
import { act, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { getRecentTimers, onTimerChanged } from '../api/timer';
import type { ActiveTimer, RecentTimer } from '../api/types';
import { RecentTimers } from './RecentTimers';

vi.mock('../api/timer', () => ({
  getRecentTimers: vi.fn(),
  onTimerChanged: vi.fn(),
}));

const unix = (d: Date) => Math.floor(d.getTime() / 1000);

// "Now" is fixed at noon of 2026-12-16 in the machine's zone; only Date is
// faked, so promises and user events run as usual.
const now = new Date(2026, 11, 16, 12, 0);

const timers: RecentTimer[] = [
  { timerId: 9, cardKey: 'PROJ-2', finishedAt: unix(new Date(2026, 11, 16, 11, 30)), seconds: 3900 },
  { timerId: 4, cardKey: 'BID-123', finishedAt: unix(new Date(2026, 11, 15, 17, 0)), seconds: 720 },
];

const finishedTimer: ActiveTimer = {
  active: false,
  timerId: 10,
  cardKey: 'PROJ-3',
  status: 'finished',
  elapsedSeconds: 600,
  runningSince: 0,
  lastEndReason: 'finish',
};

let unsubscribe: Mock<() => void>;

beforeEach(() => {
  vi.resetAllMocks();
  vi.useFakeTimers({ toFake: ['Date'] });
  vi.setSystemTime(now);
  unsubscribe = vi.fn<() => void>();
  vi.mocked(onTimerChanged).mockReturnValue(unsubscribe);
  vi.mocked(getRecentTimers).mockResolvedValue(timers);
});

afterEach(() => {
  vi.useRealTimers();
});

async function renderRecent() {
  const onSeeAll = vi.fn<() => void>();
  const view = render(<RecentTimers onSeeAll={onSeeAll} />);
  await act(async () => {});
  return { ...view, onSeeAll, user: userEvent.setup() };
}

function timerChanged() {
  expect(onTimerChanged).toHaveBeenCalledTimes(1);
  return vi.mocked(onTimerChanged).mock.calls[0][0];
}

describe('RecentTimers', () => {
  it('carrega os três últimos apontamentos ao abrir', async () => {
    await renderRecent();

    expect(getRecentTimers).toHaveBeenCalledTimes(1);
    expect(getRecentTimers).toHaveBeenCalledWith(3);
  });

  it('mostra card, data e duração de cada apontamento', async () => {
    await renderRecent();

    expect(screen.getByRole('heading', { name: 'Últimos apontamentos' })).toBeInTheDocument();
    const items = within(screen.getByRole('list')).getAllByRole('listitem');
    expect(items).toHaveLength(2);
    expect(within(items[0]).getByText('PROJ-2')).toBeInTheDocument();
    expect(within(items[0]).getByText('Hoje, 11:30')).toBeInTheDocument();
    expect(within(items[0]).getByText('1h 05m')).toBeInTheDocument();
    expect(within(items[1]).getByText('BID-123')).toBeInTheDocument();
    expect(within(items[1]).getByText('Ontem, 17:00')).toBeInTheDocument();
    expect(within(items[1]).getByText('12m')).toBeInTheDocument();
  });

  it('mostra estado vazio', async () => {
    vi.mocked(getRecentTimers).mockResolvedValue([]);

    await renderRecent();

    expect(screen.getByText('Nenhum apontamento finalizado ainda.')).toBeInTheDocument();
    expect(screen.queryByRole('listitem')).not.toBeInTheDocument();
  });

  it('recarrega quando o timer muda', async () => {
    await renderRecent();
    const callback = timerChanged();
    vi.mocked(getRecentTimers).mockResolvedValue([timers[1]]);

    await act(async () => callback(finishedTimer));

    expect(getRecentTimers).toHaveBeenCalledTimes(2);
    expect(getRecentTimers).toHaveBeenLastCalledWith(3);
    expect(screen.queryByText('PROJ-2')).not.toBeInTheDocument();
    expect(screen.getByText('BID-123')).toBeInTheDocument();
  });

  it('só mostra a resposta da busca mais recente', async () => {
    let resolveFirst: (value: RecentTimer[]) => void = () => {};
    vi.mocked(getRecentTimers)
      .mockReturnValueOnce(new Promise((resolve) => (resolveFirst = resolve)))
      .mockResolvedValueOnce([timers[1]]);
    await renderRecent();

    await act(async () => timerChanged()(finishedTimer));
    await act(async () => resolveFirst(timers));

    expect(screen.getByText('BID-123')).toBeInTheDocument();
    expect(screen.queryByText('PROJ-2')).not.toBeInTheDocument();
  });

  it('exibe o erro em um alerta', async () => {
    vi.mocked(getRecentTimers).mockRejectedValue(new Error('Erro inesperado. Detalhes no log.'));

    await renderRecent();

    expect(screen.getByRole('alert')).toHaveTextContent('Erro inesperado. Detalhes no log.');
    expect(screen.queryByRole('list')).not.toBeInTheDocument();
  });

  it('cancela a inscrição ao desmontar', async () => {
    const { unmount } = await renderRecent();
    expect(unsubscribe).not.toHaveBeenCalled();

    unmount();

    expect(unsubscribe).toHaveBeenCalledTimes(1);
  });

  it('Ver resumo chama onSeeAll', async () => {
    const { onSeeAll, user } = await renderRecent();

    await user.click(screen.getByRole('button', { name: 'Ver resumo' }));

    expect(onSeeAll).toHaveBeenCalledTimes(1);
  });

  // T29: the list is the part of the Timer tab that scrolls.
  it('a lista recebe foco pelo teclado para rolar', async () => {
    const { user } = await renderRecent();

    await user.tab();
    expect(screen.getByRole('button', { name: 'Ver resumo' })).toHaveFocus();

    await user.tab();
    expect(screen.getByRole('list', { name: 'Últimos apontamentos' })).toHaveFocus();
  });

  it('o estado vazio não cria parada de foco na lista', async () => {
    vi.mocked(getRecentTimers).mockResolvedValue([]);
    const { user } = await renderRecent();

    await user.tab();
    await user.tab();

    expect(screen.queryByRole('list')).not.toBeInTheDocument();
    expect(document.body).toHaveFocus();
  });

  it('a lista não usa status nem tabela', async () => {
    await renderRecent();

    expect(screen.queryByRole('status')).not.toBeInTheDocument();
    expect(screen.queryByRole('table')).not.toBeInTheDocument();
  });
});
