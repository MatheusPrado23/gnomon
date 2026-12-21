import { useEffect, useState } from 'react';
import { onIdlePaused } from '../api/timer';
import type { IdlePausedEvent } from '../api/types';
import { PauseCircleIcon } from './Icons';

export interface IdleBannerProps {
  /** Resumes the timer; errors are the caller's (useActiveTimer.resume never rejects). */
  onResume(): Promise<void> | void;
}

const timeFormat = new Intl.DateTimeFormat('pt-BR', { hour: '2-digit', minute: '2-digit' });

function idleMessage(event: IdlePausedEvent): string {
  const at = timeFormat.format(new Date(event.pausedAt * 1000));
  const minutes = Math.round(event.idleSeconds / 60);
  const notCounted = minutes === 1 ? '1 min não foi contado.' : `${minutes} min não foram contados.`;
  return `Timer de ${event.cardKey} pausado por inatividade às ${at}. ${notCounted}`;
}

/**
 * IdleBanner shows the persistent notice of an idle pause (RN-08) until the
 * user resumes or dismisses it. A new idle pause replaces the notice.
 */
export function IdleBanner({ onResume }: IdleBannerProps) {
  const [event, setEvent] = useState<IdlePausedEvent | null>(null);

  useEffect(() => onIdlePaused(setEvent), []);

  if (event === null) {
    return null;
  }

  function resume() {
    setEvent(null);
    void onResume();
  }

  return (
    <div className="idle-banner" role="status">
      <div className="idle-icon">
        <PauseCircleIcon size={18} />
      </div>
      <div className="idle-body">
        <p className="idle-message">{idleMessage(event)}</p>
        <div className="idle-actions">
          <button type="button" className="primary" onClick={resume}>
            Retomar
          </button>
          <button type="button" className="link" onClick={() => setEvent(null)}>
            Dispensar
          </button>
        </div>
      </div>
    </div>
  );
}
