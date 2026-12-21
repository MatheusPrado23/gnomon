// Pure formatting of durations and dates. Durations are whole seconds
// (docs/arquitetura.md §2); anything that is not a finite, non-negative
// number is shown as zero. Dates are shown in the machine's local zone.

function wholeSeconds(seconds: number): number {
  if (!Number.isFinite(seconds) || seconds < 0) {
    return 0;
  }
  return Math.floor(seconds);
}

function pad2(n: number): string {
  return String(n).padStart(2, '0');
}

/** formatClock renders seconds as HH:MM:SS, with at least two hour digits. */
export function formatClock(seconds: number): string {
  const total = wholeSeconds(seconds);
  const hours = Math.floor(total / 3600);
  const minutes = Math.floor((total % 3600) / 60);
  const secs = total % 60;
  return `${pad2(hours)}:${pad2(minutes)}:${pad2(secs)}`;
}

/**
 * formatHuman renders seconds as hours and minutes, rounding down to the
 * minute: 0m, 45m, 1h, 1h 05m, 12h 30m.
 */
export function formatHuman(seconds: number): string {
  const totalMinutes = Math.floor(wholeSeconds(seconds) / 60);
  const hours = Math.floor(totalMinutes / 60);
  const minutes = totalMinutes % 60;
  if (hours === 0) {
    return `${minutes}m`;
  }
  if (minutes === 0) {
    return `${hours}h`;
  }
  return `${hours}h ${pad2(minutes)}m`;
}

const timeOfDay = new Intl.DateTimeFormat('pt-BR', { hour: '2-digit', minute: '2-digit' });
const dayAndMonth = new Intl.DateTimeFormat('pt-BR', { day: '2-digit', month: 'short' });
const dayMonthAndYear = new Intl.DateTimeFormat('pt-BR', { day: '2-digit', month: 'short', year: 'numeric' });

function sameDay(a: Date, b: Date): boolean {
  return a.getFullYear() === b.getFullYear() && a.getMonth() === b.getMonth() && a.getDate() === b.getDate();
}

/**
 * formatFinishedAt renders the instant at (Unix seconds) relative to the
 * calendar day of now, in the local zone: "Hoje, 14:32", "Ontem, 09:05",
 * "17 de dez., 16:00" or, in another year, "17 de dez. de 2025, 16:00".
 */
export function formatFinishedAt(at: number, now: Date): string {
  const date = new Date(at * 1000);
  const time = timeOfDay.format(date);
  if (sameDay(date, now)) {
    return `Hoje, ${time}`;
  }
  if (sameDay(date, new Date(now.getFullYear(), now.getMonth(), now.getDate() - 1))) {
    return `Ontem, ${time}`;
  }
  const day = date.getFullYear() === now.getFullYear() ? dayAndMonth.format(date) : dayMonthAndYear.format(date);
  return `${day}, ${time}`;
}

const longDay = new Intl.DateTimeFormat('pt-BR', { weekday: 'short', day: '2-digit', month: 'short', year: 'numeric' });

/**
 * formatDayLabel names a local calendar day given as YYYY-MM-DD: "Hoje",
 * "Ontem" or "sex., 18 de dez. de 2026". Text that is not such a date is
 * returned as it came.
 */
export function formatDayLabel(date: string, now: Date): string {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(date);
  if (match === null) {
    return date;
  }
  // new Date('YYYY-MM-DD') would be midnight UTC; the day is a local one.
  const day = new Date(Number(match[1]), Number(match[2]) - 1, Number(match[3]));
  if (sameDay(day, now)) {
    return 'Hoje';
  }
  if (sameDay(day, new Date(now.getFullYear(), now.getMonth(), now.getDate() - 1))) {
    return 'Ontem';
  }
  return longDay.format(day);
}
