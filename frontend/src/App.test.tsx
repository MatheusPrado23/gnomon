import { beforeEach, describe, expect, it, vi } from 'vitest';
import { act, render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import App from './App';
import {
  getActiveTimer,
  getDailySummary,
  getRecentTimers,
  getSummary,
  onIdlePaused,
  onTimerChanged,
  resumeTimer,
} from './api/timer';
import type { ActiveTimer, SummaryView } from './api/types';

vi.mock('./api/timer', () => ({
  getActiveTimer: vi.fn(),
  startTimer: vi.fn(),
  pauseTimer: vi.fn(),
  resumeTimer: vi.fn(),
  finishTimer: vi.fn(),
  getSummary: vi.fn(),
  getDailySummary: vi.fn(),
  getRecentTimers: vi.fn(),
  onTimerChanged: vi.fn(),
  onIdlePaused: vi.fn(),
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

const pausedByIdle: ActiveTimer = {
  active: true,
  timerId: 1,
  cardKey: 'PROJ-1',
  status: 'paused',
  elapsedSeconds: 600,
  runningSince: 0,
  lastEndReason: 'idle',
};

const emptySummary: SummaryView = { from: 0, to: 0, totalSeconds: 0, cards: [] };

beforeEach(() => {
  vi.resetAllMocks();
  vi.mocked(getActiveTimer).mockResolvedValue(noTimer);
  vi.mocked(getSummary).mockResolvedValue(emptySummary);
  vi.mocked(getRecentTimers).mockResolvedValue([]);
  vi.mocked(getDailySummary).mockResolvedValue({ from: 0, to: 0, days: [] });
  vi.mocked(onTimerChanged).mockReturnValue(() => {});
  vi.mocked(onIdlePaused).mockReturnValue(() => {});
});

async function renderApp() {
  render(<App />);
  await act(async () => {});
  return userEvent.setup();
}

describe('App', () => {
  it('exibe o título Gnomon', async () => {
    await renderApp();

    expect(screen.getByRole('heading', { name: 'Gnomon' })).toBeInTheDocument();
  });

  it('exibe a marca com o subtítulo Controle de tempo', async () => {
    await renderApp();

    expect(screen.getByRole('heading', { name: 'Gnomon' })).toBeInTheDocument();
    expect(screen.getByText('Controle de tempo')).toBeInTheDocument();
  });

  it('o aviso de inatividade aparece nas duas abas', async () => {
    const user = await renderApp();
    const onIdle = vi.mocked(onIdlePaused).mock.calls[0][0];

    act(() => onIdle({ cardKey: 'PROJ-1', pausedAt: 1_766_000_000, idleSeconds: 300 }));
    expect(screen.getByRole('status')).toHaveTextContent('PROJ-1');

    await user.click(screen.getByRole('tab', { name: 'Resumo' }));
    await act(async () => {});

    expect(screen.getByRole('status')).toHaveTextContent('PROJ-1');
  });

  it('abre na aba Timer com o campo Card do Jira', async () => {
    await renderApp();

    expect(screen.getByRole('tab', { name: 'Timer' })).toHaveAttribute('aria-selected', 'true');
    expect(screen.getByRole('tab', { name: 'Resumo' })).toHaveAttribute('aria-selected', 'false');
    expect(screen.getByLabelText('Card do Jira')).toBeInTheDocument();
  });

  it('alterna entre Timer e Resumo', async () => {
    const user = await renderApp();

    await user.click(screen.getByRole('tab', { name: 'Resumo' }));
    await act(async () => {});

    expect(screen.getByLabelText('Período')).toBeInTheDocument();
    expect(screen.queryByLabelText('Card do Jira')).not.toBeInTheDocument();
    expect(screen.getByRole('tab', { name: 'Resumo' })).toHaveAttribute('aria-selected', 'true');
    expect(getSummary).toHaveBeenCalled();

    await user.click(screen.getByRole('tab', { name: 'Timer' }));

    expect(screen.getByLabelText('Card do Jira')).toBeInTheDocument();
    expect(screen.queryByLabelText('Período')).not.toBeInTheDocument();
  });

  it('Ver resumo abre a aba Resumo', async () => {
    const user = await renderApp();

    await user.click(screen.getByRole('button', { name: 'Ver resumo' }));
    await act(async () => {});

    expect(screen.getByRole('tab', { name: 'Resumo' })).toHaveAttribute('aria-selected', 'true');
    expect(screen.getByLabelText('Período')).toBeInTheDocument();
  });

  // T29: styles.css keeps the timer card fixed and scrolls only the latest
  // timers in this panel; jsdom has no layout, so the hook is the class.
  it('só o painel da aba Timer usa o layout de lista rolável', async () => {
    const user = await renderApp();

    expect(screen.getByRole('tabpanel')).toHaveClass('tab-panel', 'tab-panel-timer');

    await user.click(screen.getByRole('tab', { name: 'Resumo' }));
    await act(async () => {});

    expect(screen.getByRole('tabpanel')).toHaveClass('tab-panel');
    expect(screen.getByRole('tabpanel')).not.toHaveClass('tab-panel-timer');
  });

  it('mostra o timer ativo carregado do backend', async () => {
    vi.mocked(getActiveTimer).mockResolvedValue(pausedByIdle);

    await renderApp();

    expect(screen.getByText('PROJ-1')).toBeInTheDocument();
    expect(screen.getByText('00:10:00')).toBeInTheDocument();
  });

  it('Retomar no aviso de inatividade retoma o timer', async () => {
    vi.mocked(resumeTimer).mockResolvedValue({ ...pausedByIdle, status: 'running', lastEndReason: 'idle' });
    const user = await renderApp();
    expect(onIdlePaused).toHaveBeenCalledTimes(1);
    const onIdle = vi.mocked(onIdlePaused).mock.calls[0][0];

    act(() => onIdle({ cardKey: 'PROJ-1', pausedAt: 1_766_000_000, idleSeconds: 300 }));
    const banner = screen.getByRole('status');
    await user.click(within(banner).getByRole('button', { name: 'Retomar' }));
    await act(async () => {});

    expect(resumeTimer).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
  });
});
