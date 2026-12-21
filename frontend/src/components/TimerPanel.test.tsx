import { describe, expect, it, vi } from 'vitest';
import { render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import type { ActiveTimer } from '../api/types';
import { TimerPanel, type TimerPanelProps } from './TimerPanel';

const running: ActiveTimer = {
  active: true,
  timerId: 1,
  cardKey: 'PROJ-1',
  status: 'running',
  elapsedSeconds: 65,
  runningSince: 1_766_000_000,
  lastEndReason: '',
};

function pausedBy(lastEndReason: string): ActiveTimer {
  return { ...running, status: 'paused', runningSince: 0, lastEndReason };
}

const finished: ActiveTimer = {
  ...running,
  active: false,
  status: 'finished',
  runningSince: 0,
  elapsedSeconds: 3900,
  lastEndReason: 'finish',
};

function renderPanel(overrides: Partial<TimerPanelProps> = {}) {
  const props: TimerPanelProps = {
    timer: null,
    elapsed: 0,
    error: null,
    busy: false,
    onStart: vi.fn<(cardKey: string) => void>(),
    onPause: vi.fn<() => void>(),
    onResume: vi.fn<() => void>(),
    onFinish: vi.fn<() => void>(),
    ...overrides,
  };
  const view = render(<TimerPanel {...props} />);
  return { ...view, props, user: userEvent.setup() };
}

const cardInput = () => screen.getByLabelText('Card do Jira');
const button = (name: string) => screen.getByRole('button', { name });
const queryButton = (name: string) => screen.queryByRole('button', { name });

describe('TimerPanel', () => {
  it('desabilita Iniciar enquanto o código do card é inválido', async () => {
    const { user } = renderPanel();

    expect(button('Iniciar')).toBeDisabled();

    await user.type(cardInput(), 'PROJ');
    expect(button('Iniciar')).toBeDisabled();

    await user.clear(cardInput());
    await user.type(cardInput(), 'proj-1');
    expect(button('Iniciar')).toBeEnabled();
  });

  it('desabilita Iniciar enquanto um comando está em andamento', async () => {
    const { user } = renderPanel({ busy: true });

    await user.type(cardInput(), 'PROJ-1');

    expect(button('Iniciar')).toBeDisabled();
  });

  it('inicia o timer com o código normalizado', async () => {
    const { props, user } = renderPanel();

    await user.type(cardInput(), ' proj-7 {Enter}');

    expect(props.onStart).toHaveBeenCalledTimes(1);
    expect(props.onStart).toHaveBeenCalledWith('PROJ-7');
  });

  it('o botão Iniciar também inicia o timer', async () => {
    const { props, user } = renderPanel();

    await user.type(cardInput(), 'proj-7');
    await user.click(button('Iniciar'));

    expect(props.onStart).toHaveBeenCalledWith('PROJ-7');
  });

  it('Enter com código inválido não inicia', async () => {
    const { props, user } = renderPanel();

    await user.type(cardInput(), 'PROJ{Enter}');

    expect(props.onStart).not.toHaveBeenCalled();
  });

  it('mostra card, tempo e ações quando rodando', async () => {
    const { props, user } = renderPanel({ timer: running, elapsed: 65 });

    expect(screen.getByText('PROJ-1')).toBeInTheDocument();
    expect(screen.getByText('00:01:05')).toBeInTheDocument();
    expect(screen.getByText('Rodando')).toBeInTheDocument();
    expect(queryButton('Retomar')).not.toBeInTheDocument();

    await user.click(button('Pausar'));
    expect(props.onPause).toHaveBeenCalledTimes(1);

    await user.click(button('Finalizar'));
    expect(props.onFinish).toHaveBeenCalledTimes(1);
  });

  it('mostra o tempo recebido em elapsed, não o da resposta', () => {
    renderPanel({ timer: running, elapsed: 3661 });

    expect(screen.getByText('01:01:01')).toBeInTheDocument();
  });

  it('mostra Retomar e o motivo quando pausado', async () => {
    const { props, user } = renderPanel({ timer: pausedBy('idle'), elapsed: 65 });

    expect(screen.getByText('Pausado')).toBeInTheDocument();
    expect(screen.getByText(/por inatividade/)).toBeInTheDocument();
    expect(queryButton('Pausar')).not.toBeInTheDocument();
    expect(button('Finalizar')).toBeInTheDocument();

    await user.click(button('Retomar'));
    expect(props.onResume).toHaveBeenCalledTimes(1);
  });

  it('mostra o motivo de cada tipo de pausa automática', () => {
    const cases: Array<[string, RegExp]> = [
      ['recovery', /o app foi encerrado inesperadamente/],
      ['shutdown', /o app foi fechado/],
    ];

    for (const [reason, text] of cases) {
      const { unmount } = render(
        <TimerPanel
          timer={pausedBy(reason)}
          elapsed={65}
          error={null}
          busy={false}
          onStart={vi.fn()}
          onPause={vi.fn()}
          onResume={vi.fn()}
          onFinish={vi.fn()}
        />,
      );
      expect(screen.getByText(text), reason).toBeInTheDocument();
      unmount();
    }
  });

  it('pausa manual não mostra motivo', () => {
    renderPanel({ timer: pausedBy('pause'), elapsed: 65 });

    expect(screen.getByText('Pausado')).toBeInTheDocument();
    expect(screen.queryByText(/inatividade|encerrado|fechado/)).not.toBeInTheDocument();
  });

  it('pede confirmação antes de trocar de card com timer ativo', async () => {
    const { props, user } = renderPanel({ timer: running, elapsed: 65 });
    const question = 'Iniciar PROJ-2 vai finalizar PROJ-1.';

    await user.type(cardInput(), 'proj-2');
    await user.click(button('Iniciar'));

    expect(screen.getByText(question)).toBeInTheDocument();
    expect(props.onStart).not.toHaveBeenCalled();

    await user.click(button('Cancelar'));
    expect(screen.queryByText(question)).not.toBeInTheDocument();
    expect(props.onStart).not.toHaveBeenCalled();

    await user.click(button('Iniciar'));
    await user.click(button('Confirmar'));

    expect(props.onStart).toHaveBeenCalledTimes(1);
    expect(props.onStart).toHaveBeenCalledWith('PROJ-2');
    expect(screen.queryByText(question)).not.toBeInTheDocument();
  });

  it('pede confirmação também com o timer pausado em outro card', async () => {
    const { props, user } = renderPanel({ timer: pausedBy('pause'), elapsed: 65 });

    await user.type(cardInput(), 'PROJ-2{Enter}');

    expect(screen.getByText('Iniciar PROJ-2 vai finalizar PROJ-1.')).toBeInTheDocument();
    expect(props.onStart).not.toHaveBeenCalled();
  });

  it('iniciar o mesmo card pausado chama onStart direto', async () => {
    const { props, user } = renderPanel({ timer: pausedBy('idle'), elapsed: 65 });

    await user.type(cardInput(), 'proj-1{Enter}');

    expect(screen.queryByRole('button', { name: 'Confirmar' })).not.toBeInTheDocument();
    expect(props.onStart).toHaveBeenCalledWith('PROJ-1');
  });

  it('não pede confirmação quando o último timer já foi finalizado', async () => {
    const { props, user } = renderPanel({ timer: finished, elapsed: 3900 });

    await user.type(cardInput(), 'proj-2{Enter}');

    expect(props.onStart).toHaveBeenCalledWith('PROJ-2');
  });

  it('mostra o total ao finalizar', () => {
    renderPanel({ timer: finished, elapsed: 3900 });

    expect(screen.getByText('PROJ-1 finalizado: 1h 05m')).toBeInTheDocument();
    expect(queryButton('Pausar')).not.toBeInTheDocument();
    expect(queryButton('Retomar')).not.toBeInTheDocument();
    expect(queryButton('Finalizar')).not.toBeInTheDocument();
  });

  it('sem timer não mostra ações do timer', () => {
    renderPanel({ timer: null });

    expect(queryButton('Pausar')).not.toBeInTheDocument();
    expect(queryButton('Retomar')).not.toBeInTheDocument();
    expect(queryButton('Finalizar')).not.toBeInTheDocument();
  });

  it('desabilita as ações do timer enquanto um comando está em andamento', () => {
    renderPanel({ timer: running, elapsed: 65, busy: true });

    expect(button('Pausar')).toBeDisabled();
    expect(button('Finalizar')).toBeDisabled();
  });

  it('exibe erros em um alerta', () => {
    renderPanel({ error: 'Código de card inválido. Use o formato PROJ-123.' });

    expect(screen.getByRole('alert')).toHaveTextContent('Código de card inválido. Use o formato PROJ-123.');
  });

  it('não mostra alerta sem erro', () => {
    renderPanel({ error: null });

    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  // Timer card of the new layout (docs/tarefas/T26).

  it('mostra Pronto e o relógio zerado sem timer', () => {
    renderPanel({ timer: null });

    expect(screen.getByText('Nenhum card em andamento')).toBeInTheDocument();
    expect(screen.getByText('Pronto')).toBeInTheDocument();
    expect(screen.getByRole('timer')).toHaveTextContent('00:00:00');
    expect(screen.getByText('Tempo decorrido')).toBeInTheDocument();
  });

  it('mostra Finalizado e o tempo total no cartão do timer finalizado', () => {
    renderPanel({ timer: finished, elapsed: 3900 });

    expect(screen.getByText('PROJ-1')).toBeInTheDocument();
    expect(screen.getByText('Finalizado')).toBeInTheDocument();
    expect(screen.getByRole('timer')).toHaveTextContent('01:05:00');
  });

  it('mostra a dica do formulário conforme o estado', () => {
    const noActive = 'Informe o card para iniciar uma atividade.';
    const withActive = 'Iniciar outro card finaliza PROJ-1.';
    const cases: Array<[string, ActiveTimer | null, string]> = [
      ['sem timer', null, noActive],
      ['finalizado', finished, noActive],
      ['rodando', running, withActive],
      ['pausado', pausedBy('pause'), withActive],
    ];

    for (const [name, timer, text] of cases) {
      const { unmount } = renderPanel({ timer, elapsed: 65 });

      const hint = screen.getByText(text);
      expect(hint, name).toHaveAttribute('aria-live', 'polite');
      expect(hint, name).not.toHaveAttribute('role');
      unmount();
    }
  });

  it('explica o motivo da pausa na legenda do tempo', () => {
    const cases: Array<[string, string]> = [
      ['idle', 'Pausado por inatividade'],
      ['recovery', 'Pausado porque o app foi encerrado inesperadamente'],
      ['shutdown', 'Pausado porque o app foi fechado'],
      ['pause', 'Tempo decorrido'],
    ];

    for (const [reason, caption] of cases) {
      const { unmount } = renderPanel({ timer: pausedBy(reason), elapsed: 65 });

      expect(screen.getByText('Pausado'), reason).toBeInTheDocument();
      expect(screen.getByText(caption), reason).toBeInTheDocument();
      unmount();
    }
  });

  it('a confirmação de troca substitui a dica', async () => {
    const { user } = renderPanel({ timer: running, elapsed: 65 });
    const hint = 'Iniciar outro card finaliza PROJ-1.';
    const question = 'Iniciar PROJ-2 vai finalizar PROJ-1.';
    expect(screen.getByText(hint)).toBeInTheDocument();

    await user.type(cardInput(), 'proj-2{Enter}');

    expect(screen.getByText(question)).toBeInTheDocument();
    expect(screen.queryByText(hint)).not.toBeInTheDocument();

    await user.click(button('Cancelar'));

    expect(screen.getByText(hint)).toBeInTheDocument();
    expect(screen.queryByText(question)).not.toBeInTheDocument();
  });

  it('Iniciar e Confirmar são ações principais e Cancelar é link', async () => {
    const { user } = renderPanel({ timer: running, elapsed: 65 });
    expect(button('Iniciar')).toHaveClass('primary');

    await user.type(cardInput(), 'proj-2{Enter}');

    expect(button('Confirmar')).toHaveClass('primary');
    expect(button('Cancelar')).toHaveClass('link');
  });

  it('o mostrador acompanha os segundos do minuto', () => {
    const { container } = renderPanel({ timer: running, elapsed: 75 }); // 15 s into the minute

    const arc = container.querySelector('.dial-arc');
    const [dash] = (arc?.getAttribute('stroke-dasharray') ?? '').split(' ').map(Number);
    expect(dash).toBeCloseTo((2 * Math.PI * 27) / 4, 1);
  });
});
