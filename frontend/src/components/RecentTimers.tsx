import { useEffect, useId, useState } from 'react';
import { getRecentTimers, onTimerChanged } from '../api/timer';
import type { RecentTimer } from '../api/types';
import { formatFinishedAt, formatHuman } from '../lib/format';
import { ArrowRightIcon, CardIcon } from './Icons';

export interface RecentTimersProps {
  /** Opens the full summary (the Resumo tab). */
  onSeeAll(): void;
}

/** How many finished timers the section shows. */
const RECENT_LIMIT = 3;

// The api layer rejects with Error; anything else is shown as text.
function messageOf(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

/**
 * RecentTimers lists the latest finished timers, below the timer card. It
 * fetches on open and on timer:changed, which every finish emits.
 */
export function RecentTimers({ onSeeAll }: RecentTimersProps) {
  const headingId = useId();
  const [timers, setTimers] = useState<RecentTimer[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [reloads, setReloads] = useState(0);

  useEffect(() => onTimerChanged(() => setReloads((n) => n + 1)), []);

  useEffect(() => {
    // Only the reply of the latest fetch is shown.
    let latest = true;
    getRecentTimers(RECENT_LIMIT).then(
      (data) => {
        if (latest) {
          setTimers(data);
          setError(null);
        }
      },
      (e: unknown) => {
        if (latest) {
          setTimers(null);
          setError(messageOf(e));
        }
      },
    );
    return () => {
      latest = false;
    };
  }, [reloads]);

  const now = new Date();

  return (
    <section className="recent" aria-labelledby={headingId}>
      <div className="section-head">
        <h2 id={headingId}>Últimos apontamentos</h2>
        <button type="button" className="link see-all" onClick={onSeeAll}>
          Ver resumo <ArrowRightIcon />
        </button>
      </div>

      {error !== null && (
        <p className="list-error" role="alert">
          {error}
        </p>
      )}

      {error === null &&
        timers !== null &&
        (timers.length === 0 ? (
          <div className="rows">
            <p className="rows-empty">Nenhum apontamento finalizado ainda.</p>
          </div>
        ) : (
          // The list is what scrolls when the window is short, so it takes
          // keyboard focus to be scrolled with the arrows.
          <ul className="rows row-list recent-list" tabIndex={0} aria-labelledby={headingId}>
            {timers.map((t) => (
              <li key={t.timerId} className="row">
                <span className="iconbox">
                  <CardIcon />
                </span>
                <div className="row-info">
                  <p className="row-name">{t.cardKey}</p>
                  <p className="row-sub">{formatFinishedAt(t.finishedAt, now)}</p>
                </div>
                <span className="row-duration">{formatHuman(t.seconds)}</span>
              </li>
            ))}
          </ul>
        ))}
    </section>
  );
}
