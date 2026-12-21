import { useEffect, useId, useState, type ChangeEvent } from 'react';
import { getDailySummary, getSummary, onTimerChanged } from '../api/timer';
import type { DayTotal, SummaryPeriod, SummaryRequest, SummaryView as SummaryData } from '../api/types';
import { formatDayLabel, formatHuman } from '../lib/format';
import { CardIcon, RefreshIcon } from './Icons';

const PERIODS: ReadonlyArray<{ value: SummaryPeriod; label: string }> = [
  { value: 'today', label: 'Hoje' },
  { value: 'week', label: 'Semana' },
  { value: 'month', label: 'Mês' },
  { value: 'all', label: 'Tudo' },
  { value: 'custom', label: 'Personalizado' },
];

// The api layer rejects with Error; anything else is shown as text.
function messageOf(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

function cardCount(n: number): string {
  return n === 1 ? '1 card' : `${n} cards`;
}

/** What one fetch brought: the summary and, outside "Hoje", the days. */
interface Fetched {
  summary: SummaryData | null;
  days: DayTotal[] | null;
  error: string | null;
}

/**
 * fetchAll asks for the summary and, when the period spans more than today,
 * for the time per day. A failed summary hides everything; a failed day
 * list hides only the days. The first error, summary first, is reported.
 */
async function fetchAll(request: SummaryRequest): Promise<Fetched> {
  const [summary, daily] = await Promise.allSettled([
    getSummary(request),
    request.period === 'today' ? Promise.resolve(null) : getDailySummary(request),
  ]);
  if (summary.status === 'rejected') {
    return { summary: null, days: null, error: messageOf(summary.reason) };
  }
  if (daily.status === 'rejected') {
    return { summary: summary.value, days: null, error: messageOf(daily.reason) };
  }
  return { summary: summary.value, days: daily.value?.days ?? null, error: null };
}

/**
 * SummaryView shows the time per card in a period (RN-12, RN-13) and, outside
 * "Hoje", the same time split by local day. It fetches on open, when the
 * period changes, on "Atualizar" and on timer:changed. A custom period is
 * fetched only when its dates are applied.
 */
export function SummaryView() {
  const ids = useId();
  const [period, setPeriod] = useState<SummaryPeriod>('today');
  const [from, setFrom] = useState('');
  const [to, setTo] = useState('');
  // request is the period being shown; reloads asks to fetch it again.
  const [request, setRequest] = useState<SummaryRequest>({ period: 'today', from: '', to: '' });
  const [reloads, setReloads] = useState(0);
  const [fetched, setFetched] = useState<Fetched>({ summary: null, days: null, error: null });

  useEffect(() => onTimerChanged(() => setReloads((n) => n + 1)), []);

  useEffect(() => {
    // Only the replies of the latest fetch are shown.
    let latest = true;
    void fetchAll(request).then((result) => {
      if (latest) {
        setFetched(result);
      }
    });
    return () => {
      latest = false;
    };
  }, [request, reloads]);

  function changePeriod(event: ChangeEvent<HTMLSelectElement>) {
    const next = event.target.value as SummaryPeriod;
    setPeriod(next);
    if (next !== 'custom') {
      setRequest({ period: next, from: '', to: '' });
    }
  }

  const { summary, days, error } = fetched;
  const now = new Date();

  return (
    <section className="summary" aria-label="Resumo">
      <div className="filter">
        <label htmlFor={`${ids}-period`}>Período</label>
        <select id={`${ids}-period`} value={period} onChange={changePeriod}>
          {PERIODS.map((p) => (
            <option key={p.value} value={p.value}>
              {p.label}
            </option>
          ))}
        </select>
        <button type="button" className="link refresh" onClick={() => setReloads((n) => n + 1)}>
          <RefreshIcon /> Atualizar
        </button>
      </div>

      {period === 'custom' && (
        <div className="custom-range">
          <div className="date-field">
            <label className="field-label" htmlFor={`${ids}-from`}>
              De
            </label>
            <input id={`${ids}-from`} type="date" value={from} onChange={(e) => setFrom(e.target.value)} />
          </div>
          <div className="date-field">
            <label className="field-label" htmlFor={`${ids}-to`}>
              Até
            </label>
            <input id={`${ids}-to`} type="date" value={to} onChange={(e) => setTo(e.target.value)} />
          </div>
          <button
            type="button"
            className="primary"
            disabled={from === '' || to === ''}
            onClick={() => setRequest({ period: 'custom', from, to })}
          >
            Aplicar
          </button>
        </div>
      )}

      {error !== null && (
        <p className="list-error" role="alert">
          {error}
        </p>
      )}

      {summary !== null && (
        <>
          <div className="total">
            <p className="eyebrow">Tempo total no período</p>
            <p className="total-value">{formatHuman(summary.totalSeconds)}</p>
            <p className="total-count">{cardCount(summary.cards.length)}</p>
          </div>

          <div className="section-head">
            <h2>Tempo por card</h2>
          </div>
          {summary.cards.length === 0 ? (
            <div className="rows">
              <p className="rows-empty">Nenhum tempo registrado no período.</p>
            </div>
          ) : (
            <div className="rows">
              <table className="card-table">
                {/* Hidden by its text only, so the table keeps its layout
                    and its headers for screen readers. */}
                <thead>
                  <tr>
                    <th scope="col">
                      <span className="visually-hidden">Card</span>
                    </th>
                    <th scope="col">
                      <span className="visually-hidden">Tempo</span>
                    </th>
                  </tr>
                </thead>
                <tbody>
                  {summary.cards.map((card) => (
                    <tr key={card.cardKey}>
                      <td>
                        <span className="card-cell">
                          <span className="iconbox">
                            <CardIcon />
                          </span>
                          <span className="row-name">{card.cardKey}</span>
                        </span>
                      </td>
                      <td className="row-duration">{formatHuman(card.seconds)}</td>
                    </tr>
                  ))}
                </tbody>
                <tfoot>
                  <tr>
                    <th scope="row">Total</th>
                    <td className="row-duration">{formatHuman(summary.totalSeconds)}</td>
                  </tr>
                </tfoot>
              </table>
            </div>
          )}

          {days !== null && days.length > 0 && (
            <>
              <div className="section-head">
                <h2>Apontamentos por dia</h2>
              </div>
              {days.map((day) => (
                <DayGroup key={day.date} day={day} label={formatDayLabel(day.date, now)} />
              ))}
            </>
          )}
        </>
      )}
    </section>
  );
}

function DayGroup({ day, label }: { day: DayTotal; label: string }) {
  const headingId = useId();
  return (
    <section className="day-group" aria-labelledby={headingId}>
      <div className="day-head">
        <h3 id={headingId}>{label}</h3>
        <span className="day-total">{formatHuman(day.totalSeconds)}</span>
      </div>
      <ul className="rows row-list">
        {day.cards.map((card) => (
          <li key={card.cardKey} className="row">
            <span className="iconbox">
              <CardIcon />
            </span>
            <span className="row-name">{card.cardKey}</span>
            <span className="row-duration">{formatHuman(card.seconds)}</span>
          </li>
        ))}
      </ul>
    </section>
  );
}
