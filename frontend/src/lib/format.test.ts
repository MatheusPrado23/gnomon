import { describe, expect, it } from 'vitest';
import { formatClock, formatDayLabel, formatFinishedAt, formatHuman } from './format';

describe('formatClock', () => {
  it('formatClock formata segundos como HH:MM:SS', () => {
    expect(formatClock(0)).toBe('00:00:00');
    expect(formatClock(59)).toBe('00:00:59');
    expect(formatClock(3661)).toBe('01:01:01');
  });

  it('formatClock aceita mais de 99 horas', () => {
    expect(formatClock(360000)).toBe('100:00:00');
  });

  it('formatClock trata negativos e NaN como zero', () => {
    expect(formatClock(-5)).toBe('00:00:00');
    expect(formatClock(Number.NaN)).toBe('00:00:00');
  });

  it('formatClock descarta frações de segundo', () => {
    expect(formatClock(59.9)).toBe('00:00:59');
    expect(formatClock(3599.999)).toBe('00:59:59');
  });

  it('formatClock trata infinito como zero', () => {
    expect(formatClock(Number.POSITIVE_INFINITY)).toBe('00:00:00');
    expect(formatClock(Number.NEGATIVE_INFINITY)).toBe('00:00:00');
  });
});

describe('formatHuman', () => {
  it('formatHuman arredonda para baixo em minutos', () => {
    expect(formatHuman(0)).toBe('0m');
    expect(formatHuman(59)).toBe('0m');
    expect(formatHuman(2759)).toBe('45m');
    expect(formatHuman(3900)).toBe('1h 05m');
    expect(formatHuman(45000)).toBe('12h 30m');
  });

  it('formatHuman omite minutos zerados em horas cheias', () => {
    expect(formatHuman(3600)).toBe('1h');
    expect(formatHuman(7200)).toBe('2h');
    expect(formatHuman(7259)).toBe('2h');
  });

  it('formatHuman trata negativos, NaN e infinito como zero', () => {
    expect(formatHuman(-60)).toBe('0m');
    expect(formatHuman(Number.NaN)).toBe('0m');
    expect(formatHuman(Number.POSITIVE_INFINITY)).toBe('0m');
  });
});

// Dates are built in the machine's zone, like the function reads them, so
// the tests do not depend on it.
describe('formatFinishedAt', () => {
  const unix = (d: Date) => Math.floor(d.getTime() / 1000);

  it('formatFinishedAt usa Hoje e Ontem nas datas próximas', () => {
    const now = new Date(2026, 11, 17, 10, 0);

    expect(formatFinishedAt(unix(new Date(2026, 11, 17, 9, 5)), now)).toBe('Hoje, 09:05');
    expect(formatFinishedAt(unix(new Date(2026, 11, 17, 0, 0)), now)).toBe('Hoje, 00:00');
    expect(formatFinishedAt(unix(new Date(2026, 11, 16, 14, 32)), now)).toBe('Ontem, 14:32');
    // Calendar days, not 24 h: minutes after midnight, 23:55 was yesterday…
    expect(formatFinishedAt(unix(new Date(2026, 11, 16, 23, 55)), new Date(2026, 11, 17, 0, 10))).toBe('Ontem, 23:55');
    // …and late at night, 00:30 of the day before is still yesterday.
    expect(formatFinishedAt(unix(new Date(2026, 11, 16, 0, 30)), new Date(2026, 11, 17, 23, 0))).toBe('Ontem, 00:30');
    // Yesterday across the turn of the year.
    expect(formatFinishedAt(unix(new Date(2025, 11, 31, 22, 0)), new Date(2026, 0, 1, 8, 0))).toBe('Ontem, 22:00');
  });

  it('formatFinishedAt mostra dia e mês nas datas antigas', () => {
    const now = new Date(2026, 11, 17, 10, 0);

    expect(formatFinishedAt(unix(new Date(2026, 11, 15, 16, 0)), now)).toBe('15 de dez., 16:00');
    expect(formatFinishedAt(unix(new Date(2026, 2, 5, 8, 30)), now)).toBe('05 de mar., 08:30');
    expect(formatFinishedAt(unix(new Date(2025, 11, 17, 16, 0)), now)).toBe('17 de dez. de 2025, 16:00');
    // Two calendar days ago, though less than 48 h.
    expect(formatFinishedAt(unix(new Date(2026, 11, 15, 23, 30)), new Date(2026, 11, 17, 0, 10))).toBe('15 de dez., 23:30');
  });
});

// YYYY-MM-DD is a local calendar day (docs/arquitetura.md §8, DayTotal.date).
describe('formatDayLabel', () => {
  const longDay = new Intl.DateTimeFormat('pt-BR', { weekday: 'short', day: '2-digit', month: 'short', year: 'numeric' });

  it('formatDayLabel usa Hoje e Ontem', () => {
    expect(formatDayLabel('2026-12-18', new Date(2026, 11, 18, 0, 0))).toBe('Hoje');
    expect(formatDayLabel('2026-12-18', new Date(2026, 11, 18, 23, 59))).toBe('Hoje');
    expect(formatDayLabel('2026-12-17', new Date(2026, 11, 18, 8, 0))).toBe('Ontem');
    // Turn of the month and of the year.
    expect(formatDayLabel('2026-02-28', new Date(2026, 2, 1, 8, 0))).toBe('Ontem');
    expect(formatDayLabel('2026-01-01', new Date(2026, 0, 1, 8, 0))).toBe('Hoje');
    expect(formatDayLabel('2025-12-31', new Date(2026, 0, 1, 8, 0))).toBe('Ontem');
  });

  it('formatDayLabel mostra dia da semana, dia, mês e ano nas outras datas', () => {
    const now = new Date(2026, 11, 18, 12, 0);

    expect(formatDayLabel('2026-12-15', now)).toBe('ter., 15 de dez. de 2026');
    expect(formatDayLabel('2026-12-16', now)).toBe(longDay.format(new Date(2026, 11, 16)));
    expect(formatDayLabel('2025-02-03', now)).toBe(longDay.format(new Date(2025, 1, 3)));
    // The day after now is not "Hoje" nor "Ontem".
    expect(formatDayLabel('2026-12-19', now)).toBe(longDay.format(new Date(2026, 11, 19)));
  });

  it('formatDayLabel devolve o texto recebido quando não é uma data', () => {
    const now = new Date(2026, 11, 18, 12, 0);

    expect(formatDayLabel('', now)).toBe('');
    expect(formatDayLabel('18/12/2026', now)).toBe('18/12/2026');
  });
});
