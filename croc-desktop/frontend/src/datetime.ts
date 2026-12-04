import { getLanguage } from "./i18n";

/**
 * One date and time format for the whole app (day, month, year, 24-hour
 * clock) in the app's language rather than the browser's, so History and the
 * saved runs never disagree. `compact` uses a two-digit year for dense tables.
 */
export function formatWhen(
  time: string | number | Date,
  lang: string = getLanguage(),
  compact = false
): string {
  const d = new Date(time);
  if (Number.isNaN(d.getTime())) return "—";
  return new Intl.DateTimeFormat(lang, {
    day: "2-digit",
    month: "2-digit",
    year: compact ? "2-digit" : "numeric",
    hour: "2-digit",
    minute: "2-digit",
    hour12: false,
  }).format(d);
}
