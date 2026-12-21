import { useId, useState, type FormEvent } from 'react';
import type { ActiveTimer } from '../api/types';
import { normalizeCardKey } from '../lib/cardKey';
import { formatClock, formatHuman } from '../lib/format';
import { CheckIcon, DialIcon, PauseIcon, PlayIcon } from './Icons';

export interface TimerPanelProps {
  timer: ActiveTimer | null;
  /** Live elapsed time of the active timer, in seconds (useElapsed). */
  elapsed: number;
  error: string | null;
  busy: boolean;
  onStart(cardKey: string): void;
  onPause(): void;
  onResume(): void;
  onFinish(): void;
}

/** State shown by the timer card. */
type CardState = 'ready' | 'running' | 'paused' | 'finished';

const STATUS_TEXT: Record<CardState, string> = {
  ready: 'Pronto',
  running: 'Rodando',
  paused: 'Pausado',
  finished: 'Finalizado',
};

const ELAPSED_CAPTION = 'Tempo decorrido';

// Captions of automatic pauses (RN-08, RN-10, RN-11). A manual pause needs
// no explanation.
const PAUSE_CAPTIONS: Record<string, string> = {
  idle: 'Pausado por inatividade',
  recovery: 'Pausado porque o app foi encerrado inesperadamente',
  shutdown: 'Pausado porque o app foi fechado',
};

/**
 * TimerPanel shows the start form and the timer card with its actions. It
 * only renders props and keeps the form state; the caller runs the commands
 * (useActiveTimer).
 */
export function TimerPanel({
  timer,
  elapsed,
  error,
  busy,
  onStart,
  onPause,
  onResume,
  onFinish,
}: TimerPanelProps) {
  const inputId = useId();
  const [input, setInput] = useState('');
  // Card waiting for confirmation before it finishes the active one (RN-03).
  const [pendingSwitch, setPendingSwitch] = useState<string | null>(null);

  const cardKey = normalizeCardKey(input);
  const active = timer?.active ? timer : null;
  const finished = timer !== null && !timer.active && timer.status === 'finished' ? timer : null;
  const switchTo = pendingSwitch !== null && active !== null && active.cardKey !== pendingSwitch ? pendingSwitch : null;

  let state: CardState = 'ready';
  if (active !== null) {
    state = active.status === 'running' ? 'running' : 'paused';
  } else if (finished !== null) {
    state = 'finished';
  }

  const seconds = state === 'ready' ? 0 : elapsed;
  let caption = ELAPSED_CAPTION;
  if (finished !== null) {
    caption = `${finished.cardKey} finalizado: ${formatHuman(finished.elapsedSeconds)}`;
  } else if (state === 'paused' && active !== null) {
    caption = PAUSE_CAPTIONS[active.lastEndReason] ?? ELAPSED_CAPTION;
  }

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (cardKey === null || busy) {
      return;
    }
    // The same card is started directly: the backend resumes it (RN-04).
    if (active !== null && active.cardKey !== cardKey) {
      setPendingSwitch(cardKey);
      return;
    }
    setPendingSwitch(null);
    onStart(cardKey);
  }

  function confirmSwitch() {
    if (switchTo === null) {
      return;
    }
    setPendingSwitch(null);
    onStart(switchTo);
  }

  return (
    <section className="timer-panel" aria-label="Timer">
      <form className="start-form" onSubmit={handleSubmit}>
        <label className="field-label" htmlFor={inputId}>
          Card do Jira
        </label>
        <div className="field">
          <input
            id={inputId}
            type="text"
            value={input}
            placeholder="Ex. PROJ-123"
            autoComplete="off"
            spellCheck={false}
            onChange={(e) => {
              setInput(e.target.value);
              setPendingSwitch(null);
            }}
          />
          <button type="submit" className="primary" disabled={cardKey === null || busy}>
            Iniciar
          </button>
        </div>

        {switchTo !== null && active !== null ? (
          <div className="switch-confirm">
            <p>{`Iniciar ${switchTo} vai finalizar ${active.cardKey}.`}</p>
            <div className="switch-actions">
              <button type="button" className="primary" onClick={confirmSwitch} disabled={busy}>
                Confirmar
              </button>
              <button type="button" className="link" onClick={() => setPendingSwitch(null)}>
                Cancelar
              </button>
            </div>
          </div>
        ) : (
          <p className="hint" aria-live="polite">
            {active !== null
              ? `Iniciar outro card finaliza ${active.cardKey}.`
              : 'Informe o card para iniciar uma atividade.'}
          </p>
        )}
      </form>

      {error !== null && (
        <p className="form-error" role="alert">
          {error}
        </p>
      )}

      <div className={`timer-card is-${state}`}>
        <div className="timer-top">
          <span className="timer-issue">{(active ?? finished)?.cardKey ?? 'Nenhum card em andamento'}</span>
          <span className="timer-status">
            <span className="status-dot" />
            <span>{STATUS_TEXT[state]}</span>
          </span>
        </div>

        <div className="timer-area">
          <div>
            <p className="timer-time" role="timer">
              {formatClock(seconds)}
            </p>
            <p className="timer-caption">{caption}</p>
          </div>
          <span className="timer-dial">
            <DialIcon progress={(Math.floor(seconds) % 60) / 60} />
          </span>
        </div>

        {active !== null && (
          <div className="timer-actions">
            {active.status === 'running' ? (
              <button type="button" className="timer-action" onClick={onPause} disabled={busy}>
                <PauseIcon /> Pausar
              </button>
            ) : (
              <button type="button" className="timer-action" onClick={onResume} disabled={busy}>
                <PlayIcon /> Retomar
              </button>
            )}
            <button type="button" className="timer-action finish" onClick={onFinish} disabled={busy}>
              <CheckIcon /> Finalizar
            </button>
          </div>
        )}
      </div>
    </section>
  );
}
