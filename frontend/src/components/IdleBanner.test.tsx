import { beforeEach, describe, expect, it, vi, type Mock } from 'vitest';
import { act, render, screen } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { onIdlePaused } from '../api/timer';
import type { IdlePausedEvent } from '../api/types';
import { IdleBanner } from './IdleBanner';

// RN-08: idle pauses show a persistent notice with the card, the pause time,
// the minutes not counted and a "Retomar" button.

vi.mock('../api/timer', () => ({
  onIdlePaused: vi.fn(),
}));

const pausedAt = 1_766_000_000;

const idleEvent: IdlePausedEvent = { cardKey: 'PROJ-1', pausedAt, idleSeconds: 310 };

// Same formatter as the component, so the test does not depend on the time
// zone of the machine.
function localTime(unixSeconds: number): string {
  return new Intl.DateTimeFormat('pt-BR', { hour: '2-digit', minute: '2-digit' }).format(new Date(unixSeconds * 1000));
}

let unsubscribe: Mock<() => void>;

beforeEach(() => {
  vi.resetAllMocks();
  unsubscribe = vi.fn<() => void>();
  vi.mocked(onIdlePaused).mockReturnValue(unsubscribe);
});

function renderBanner() {
  const onResume = vi.fn<() => Promise<void> | void>();
  const view = render(<IdleBanner onResume={onResume} />);
  return { ...view, onResume, user: userEvent.setup() };
}

function emitIdlePaused(event: IdlePausedEvent) {
  expect(onIdlePaused).toHaveBeenCalledTimes(1);
  const callback = vi.mocked(onIdlePaused).mock.calls[0][0];
  act(() => callback(event));
}

describe('IdleBanner', () => {
  it('não mostra nada sem evento', () => {
    renderBanner();

    expect(onIdlePaused).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
  });

  it('aparece quando chega o evento de inatividade', () => {
    renderBanner();

    emitIdlePaused(idleEvent);

    expect(screen.getByRole('status')).toHaveTextContent('PROJ-1');
  });

  it('mostra card, horário da pausa e minutos descontados', () => {
    renderBanner();

    emitIdlePaused(idleEvent);

    expect(screen.getByRole('status')).toHaveTextContent(
      `Timer de PROJ-1 pausado por inatividade às ${localTime(pausedAt)}. 5 min não foram contados.`,
    );
  });

  it('informa quantos minutos foram descontados', () => {
    renderBanner();

    emitIdlePaused({ ...idleEvent, idleSeconds: 310 });

    expect(screen.getByRole('status')).toHaveTextContent('5 min não foram contados.');
  });

  it('arredonda os minutos descontados', () => {
    renderBanner();

    emitIdlePaused({ ...idleEvent, idleSeconds: 330 });
    expect(screen.getByRole('status')).toHaveTextContent('6 min não foram contados.');

    const callback = vi.mocked(onIdlePaused).mock.calls[0][0];
    act(() => callback({ ...idleEvent, idleSeconds: 75 }));
    expect(screen.getByRole('status')).toHaveTextContent('1 min não foi contado.');
  });

  it('Retomar chama a retomada e esconde o aviso', async () => {
    const { onResume, user } = renderBanner();
    emitIdlePaused(idleEvent);

    await user.click(screen.getByRole('button', { name: 'Retomar' }));

    expect(onResume).toHaveBeenCalledTimes(1);
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
  });

  it('Retomar é a ação principal do aviso', () => {
    renderBanner();

    emitIdlePaused(idleEvent);

    expect(screen.getByRole('button', { name: 'Retomar' })).toHaveClass('primary');
    expect(screen.getByRole('button', { name: 'Dispensar' })).toHaveClass('link');
  });

  it('Dispensar esconde o aviso sem retomar', async () => {
    const { onResume, user } = renderBanner();
    emitIdlePaused(idleEvent);

    await user.click(screen.getByRole('button', { name: 'Dispensar' }));

    expect(onResume).not.toHaveBeenCalled();
    expect(screen.queryByRole('status')).not.toBeInTheDocument();
  });

  it('um novo evento substitui o aviso anterior', () => {
    renderBanner();
    emitIdlePaused(idleEvent);

    const callback = vi.mocked(onIdlePaused).mock.calls[0][0];
    act(() => callback({ cardKey: 'PROJ-2', pausedAt: pausedAt + 3600, idleSeconds: 600 }));

    const banners = screen.getAllByRole('status');
    expect(banners).toHaveLength(1);
    expect(banners[0]).toHaveTextContent('PROJ-2');
    expect(banners[0]).not.toHaveTextContent('PROJ-1');
    expect(banners[0]).toHaveTextContent('10 min não foram contados.');
  });

  it('volta a aparecer com um novo evento depois de dispensado', async () => {
    const { user } = renderBanner();
    emitIdlePaused(idleEvent);
    await user.click(screen.getByRole('button', { name: 'Dispensar' }));

    const callback = vi.mocked(onIdlePaused).mock.calls[0][0];
    act(() => callback({ ...idleEvent, cardKey: 'PROJ-3' }));

    expect(screen.getByRole('status')).toHaveTextContent('PROJ-3');
  });

  it('cancela a inscrição ao desmontar', () => {
    const { unmount } = renderBanner();
    expect(unsubscribe).not.toHaveBeenCalled();

    unmount();

    expect(unsubscribe).toHaveBeenCalledTimes(1);
  });
});
