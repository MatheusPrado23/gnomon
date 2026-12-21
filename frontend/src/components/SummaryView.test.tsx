import { afterEach, beforeEach, describe, expect, it, vi, type Mock } from 'vitest';
import { act, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { getDailySummary, getSummary, onTimerChanged } from '../api/timer';
import type { ActiveTimer, DailySummaryView, SummaryView as SummaryData } from '../api/types';
import { SummaryView } from './SummaryView';

// RN-12 / RN-13: time per card in the chosen period; the backend computes it.

vi.mock('../api/timer', () => ({
  getSummary: vi.fn(),
  getDailySummary: vi.fn(),
  onTimerChanged: vi.fn(),
}));

const emptyView: SummaryData = { from: 1_765_843_200, to: 1_765_929_600, totalSeconds: 0, cards: [] };

const noDays: DailySummaryView = { from: 1_765_843_200, to: 1_765_929_600, days: [] };

const twoCards: SummaryData = {
  from: 1_765_843_200,
  to: 1_765_929_600,
  totalSeconds: 6600,
  // Backend order (time desc), not alphabetical: the view keeps it.
  cards: [
    { cardKey: 'PROJ-9', seconds: 3900 },
    { cardKey: 'PROJ-1', seconds: 2700 },
  ],
};

const anyTimer: ActiveTimer = {
  active: true,
  timerId: 1,
  cardKey: 'PROJ-1',
  status: 'running',
  elapsedSeconds: 10,
  runningSince: 1_765_900_000,
  lastEndReason: '',
};

function deferred<T>() {
  let resolve!: (value: T) => void;
  const promise = new Promise<T>((res) => {
    resolve = res;
  });
  return { promise, resolve };
}

async function flush() {
  await act(async () => {});
}

let unsubscribe: Mock<() => void>;

beforeEach(() => {
  vi.resetAllMocks();
  unsubscribe = vi.fn<() => void>();
  vi.mocked(onTimerChanged).mockReturnValue(unsubscribe);
  vi.mocked(getSummary).mockResolvedValue(emptyView);
  vi.mocked(getDailySummary).mockResolvedValue(noDays);
});

afterEach(() => {
  vi.useRealTimers();
});

async function renderSummary() {
  const view = render(<SummaryView />);
  await flush();
  return { ...view, user: userEvent.setup() };
}

const periodSelect = () => screen.getByLabelText('Período');

describe('SummaryView', () => {
  it('carrega o resumo de hoje ao abrir', async () => {
    await renderSummary();

    expect(getSummary).toHaveBeenCalledTimes(1);
    expect(getSummary).toHaveBeenCalledWith({ period: 'today', from: '', to: '' });
    expect(periodSelect()).toHaveValue('today');
  });

  it('oferece os períodos Hoje, Semana, Mês, Tudo e Personalizado', async () => {
    await renderSummary();

    const options = within(periodSelect())
      .getAllByRole('option')
      .map((o) => [o.textContent, (o as HTMLOptionElement).value]);
    expect(options).toEqual([
      ['Hoje', 'today'],
      ['Semana', 'week'],
      ['Mês', 'month'],
      ['Tudo', 'all'],
      ['Personalizado', 'custom'],
    ]);
  });

  it('troca o período e recarrega', async () => {
    const { user } = await renderSummary();

    await user.selectOptions(periodSelect(), 'Semana');
    await flush();

    expect(getSummary).toHaveBeenCalledTimes(2);
    expect(getSummary).toHaveBeenLastCalledWith({ period: 'week', from: '', to: '' });
  });

  it('período personalizado envia as datas', async () => {
    const { user } = await renderSummary();

    await user.selectOptions(periodSelect(), 'Personalizado');
    // Nothing is fetched until the dates are applied.
    expect(getSummary).toHaveBeenCalledTimes(1);
    expect(screen.getByRole('button', { name: 'Aplicar' })).toBeDisabled();

    await user.type(screen.getByLabelText('De'), '2026-12-01');
    await user.type(screen.getByLabelText('Até'), '2026-12-17');
    await user.click(screen.getByRole('button', { name: 'Aplicar' }));
    await flush();

    expect(getSummary).toHaveBeenCalledTimes(2);
    expect(getSummary).toHaveBeenLastCalledWith({ period: 'custom', from: '2026-12-01', to: '2026-12-17' });
  });

  it('esconde as datas fora do período personalizado', async () => {
    const { user } = await renderSummary();
    expect(screen.queryByLabelText('De')).not.toBeInTheDocument();

    await user.selectOptions(periodSelect(), 'Personalizado');
    expect(screen.getByLabelText('De')).toHaveAttribute('type', 'date');
    expect(screen.getByLabelText('Até')).toHaveAttribute('type', 'date');

    await user.selectOptions(periodSelect(), 'Mês');
    expect(screen.queryByLabelText('De')).not.toBeInTheDocument();
  });

  it('mostra total e linhas por card', async () => {
    vi.mocked(getSummary).mockResolvedValue(twoCards);

    await renderSummary();

    expect(screen.getByRole('columnheader', { name: 'Card' })).toBeInTheDocument();
    expect(screen.getByRole('columnheader', { name: 'Tempo' })).toBeInTheDocument();
    const rows = screen.getAllByRole('row').slice(1); // without the header
    expect(rows.map((r) => r.textContent)).toEqual(['PROJ-91h 05m', 'PROJ-145m', 'Total1h 50m']);
    expect(within(rows[0]).getByRole('cell', { name: 'PROJ-9' })).toBeInTheDocument();
    expect(within(rows[0]).getByRole('cell', { name: '1h 05m' })).toBeInTheDocument();
    expect(within(rows[2]).getByText('Total')).toBeInTheDocument();
    expect(within(rows[2]).getByText('1h 50m')).toBeInTheDocument();
  });

  it('recarrega quando o timer muda', async () => {
    const { user } = await renderSummary();
    await user.selectOptions(periodSelect(), 'Semana');
    await flush();
    expect(onTimerChanged).toHaveBeenCalledTimes(1);
    const onChanged = vi.mocked(onTimerChanged).mock.calls[0][0];

    act(() => onChanged(anyTimer));
    await flush();

    expect(getSummary).toHaveBeenCalledTimes(3);
    expect(getSummary).toHaveBeenLastCalledWith({ period: 'week', from: '', to: '' });
  });

  it('Atualizar recarrega o período atual', async () => {
    const { user } = await renderSummary();

    await user.click(screen.getByRole('button', { name: 'Atualizar' }));
    await flush();

    expect(getSummary).toHaveBeenCalledTimes(2);
    expect(getSummary).toHaveBeenLastCalledWith({ period: 'today', from: '', to: '' });
  });

  it('mostra estado vazio', async () => {
    vi.mocked(getSummary).mockResolvedValue(emptyView);

    await renderSummary();

    expect(screen.getByText('Nenhum tempo registrado no período.')).toBeInTheDocument();
    expect(screen.queryByRole('table')).not.toBeInTheDocument();
  });

  it('exibe o erro em um alerta', async () => {
    vi.mocked(getSummary).mockRejectedValue(new Error('Período inválido.'));

    await renderSummary();

    expect(screen.getByRole('alert')).toHaveTextContent('Período inválido.');
    expect(screen.queryByRole('table')).not.toBeInTheDocument();
  });

  it('limpa o erro quando uma nova busca dá certo', async () => {
    vi.mocked(getSummary).mockRejectedValueOnce(new Error('Período inválido.'));
    const { user } = await renderSummary();
    expect(screen.getByRole('alert')).toBeInTheDocument();

    vi.mocked(getSummary).mockResolvedValue(twoCards);
    await user.click(screen.getByRole('button', { name: 'Atualizar' }));
    await flush();

    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
    expect(screen.getByRole('table')).toBeInTheDocument();
  });

  it('ignora a resposta atrasada de um período anterior', async () => {
    const today = deferred<SummaryData>();
    vi.mocked(getSummary).mockReturnValueOnce(today.promise).mockResolvedValueOnce(emptyView);
    const { user } = await renderSummary();

    await user.selectOptions(periodSelect(), 'Semana');
    await flush();
    await act(async () => {
      today.resolve(twoCards);
      await today.promise;
    });

    expect(screen.queryByText('PROJ-9')).not.toBeInTheDocument();
    expect(screen.getByText('Nenhum tempo registrado no período.')).toBeInTheDocument();
  });

  it('cancela a inscrição ao desmontar', async () => {
    const { unmount } = await renderSummary();
    expect(unsubscribe).not.toHaveBeenCalled();

    unmount();

    expect(unsubscribe).toHaveBeenCalledTimes(1);
  });

  // New layout: total box and the time per local day (docs/tarefas/T28).

  it('destaca o total do período e a quantidade de cards', async () => {
    vi.mocked(getSummary).mockResolvedValue(twoCards);

    await renderSummary();

    expect(screen.getByText('Tempo total no período')).toBeInTheDocument();
    expect(screen.getByText('2 cards')).toBeInTheDocument();
    // In the total box and in the footer of the table.
    expect(screen.getAllByText('1h 50m')).toHaveLength(2);
  });

  it('conta 1 card no singular e mostra 0 cards sem tempo', async () => {
    vi.mocked(getSummary)
      .mockResolvedValueOnce({ ...twoCards, totalSeconds: 2700, cards: [{ cardKey: 'PROJ-1', seconds: 2700 }] })
      .mockResolvedValueOnce(emptyView);
    const { user } = await renderSummary();

    expect(screen.getByText('1 card')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Atualizar' }));
    await flush();

    expect(screen.getByText('0m')).toBeInTheDocument();
    expect(screen.getByText('0 cards')).toBeInTheDocument();
  });

  it('busca os apontamentos por dia do mesmo período', async () => {
    const { user } = await renderSummary();
    const lastSummaryRequest = () => vi.mocked(getSummary).mock.lastCall?.[0];

    await user.selectOptions(periodSelect(), 'Semana');
    await flush();
    expect(getDailySummary).toHaveBeenCalledTimes(1);
    expect(getDailySummary).toHaveBeenLastCalledWith({ period: 'week', from: '', to: '' });
    expect(getDailySummary).toHaveBeenLastCalledWith(lastSummaryRequest());

    await user.click(screen.getByRole('button', { name: 'Atualizar' }));
    await flush();
    expect(getDailySummary).toHaveBeenCalledTimes(2);
    expect(getDailySummary).toHaveBeenLastCalledWith(lastSummaryRequest());

    const onChanged = vi.mocked(onTimerChanged).mock.calls[0][0];
    act(() => onChanged(anyTimer));
    await flush();
    expect(getDailySummary).toHaveBeenCalledTimes(3);
    expect(getDailySummary).toHaveBeenLastCalledWith({ period: 'week', from: '', to: '' });
    expect(getDailySummary).toHaveBeenLastCalledWith(lastSummaryRequest());
  });

  it('Aplicar busca os apontamentos por dia do período personalizado', async () => {
    const { user } = await renderSummary();

    await user.selectOptions(periodSelect(), 'Personalizado');
    await user.type(screen.getByLabelText('De'), '2026-12-01');
    await user.type(screen.getByLabelText('Até'), '2026-12-17');
    await user.click(screen.getByRole('button', { name: 'Aplicar' }));
    await flush();

    expect(getDailySummary).toHaveBeenCalledTimes(1);
    expect(getDailySummary).toHaveBeenCalledWith({ period: 'custom', from: '2026-12-01', to: '2026-12-17' });
  });

  it('no período Hoje não busca os apontamentos por dia', async () => {
    const { user } = await renderSummary();

    await user.click(screen.getByRole('button', { name: 'Atualizar' }));
    await flush();

    expect(getSummary).toHaveBeenCalledTimes(2);
    expect(getDailySummary).not.toHaveBeenCalled();
    expect(screen.queryByRole('heading', { name: 'Apontamentos por dia' })).not.toBeInTheDocument();
  });

  it('mostra os apontamentos agrupados por dia', async () => {
    vi.useFakeTimers({ toFake: ['Date'] });
    vi.setSystemTime(new Date(2026, 11, 18, 12, 0));
    vi.mocked(getSummary).mockResolvedValue(twoCards);
    vi.mocked(getDailySummary).mockResolvedValue({
      ...noDays,
      days: [
        {
          date: '2026-12-18',
          totalSeconds: 5400,
          cards: [
            { cardKey: 'PROJ-9', seconds: 3600 },
            { cardKey: 'PROJ-1', seconds: 1800 },
          ],
        },
        {
          date: '2026-12-15',
          totalSeconds: 1800,
          cards: [
            { cardKey: 'PROJ-1', seconds: 1200 },
            { cardKey: 'ABC-2', seconds: 600 },
          ],
        },
      ],
    });
    const { user } = await renderSummary();

    await user.selectOptions(periodSelect(), 'Semana');
    await flush();

    expect(screen.getByRole('heading', { name: 'Apontamentos por dia' })).toBeInTheDocument();

    const today = screen.getByRole('region', { name: 'Hoje' });
    expect(within(today).getByRole('heading', { name: 'Hoje' })).toBeInTheDocument();
    expect(within(today).getByText('1h 30m')).toBeInTheDocument();
    expect(within(today).getAllByRole('listitem').map((li) => li.textContent)).toEqual(['PROJ-91h', 'PROJ-130m']);

    const older = screen.getByRole('region', { name: 'ter., 15 de dez. de 2026' });
    expect(within(older).getByText('30m')).toBeInTheDocument();
    expect(within(older).getAllByRole('listitem').map((li) => li.textContent)).toEqual(['PROJ-120m', 'ABC-210m']);
  });

  it('exibe o erro do resumo por dia em um alerta', async () => {
    vi.mocked(getSummary).mockResolvedValue(twoCards);
    vi.mocked(getDailySummary).mockRejectedValue(new Error('Erro inesperado. Detalhes no log.'));
    const { user } = await renderSummary();

    await user.selectOptions(periodSelect(), 'Semana');
    await flush();

    const alerts = screen.getAllByRole('alert');
    expect(alerts).toHaveLength(1);
    expect(alerts[0]).toHaveTextContent('Erro inesperado. Detalhes no log.');
  });

  it('com as duas buscas falhando mostra um só alerta, que some na busca seguinte', async () => {
    vi.mocked(getSummary).mockResolvedValueOnce(emptyView).mockRejectedValueOnce(new Error('Período inválido.'));
    vi.mocked(getDailySummary).mockRejectedValueOnce(new Error('Erro inesperado. Detalhes no log.'));
    const { user } = await renderSummary();

    await user.selectOptions(periodSelect(), 'Semana');
    await flush();

    const alerts = screen.getAllByRole('alert');
    expect(alerts).toHaveLength(1);
    expect(alerts[0]).toHaveTextContent('Período inválido.');

    await user.click(screen.getByRole('button', { name: 'Atualizar' }));
    await flush();

    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });
});
