// Pure helpers behind the Dashboard view.
import type { HistoryItem, RecordedFinalRow } from "./api";
import { finalSpeedups, SpeedupRow } from "./benchmark";

/** the n recorded cells where adaptive beat stock croc by the most */
export function bestSpeedups(rows: RecordedFinalRow[], n: number): SpeedupRow[] {
  return finalSpeedups(rows)
    .sort((a, b) => b.speedup - a.speedup)
    .slice(0, Math.max(0, n));
}

export interface HistoryTotals {
  transfers: number;
  bytes: number;
  /** raw − wire summed over transfers that used adaptive compression */
  savedBytes: number;
  /** savedBytes ÷ raw bytes of those transfers, 0..100; null when none */
  avgSavedPct: number | null;
}

export function historyTotals(items: HistoryItem[]): HistoryTotals {
  let transfers = 0;
  let bytes = 0;
  let savedBytes = 0;
  let compressedRaw = 0;
  for (const it of items) {
    if (it.status !== "completed") continue;
    transfers++;
    const c = it.compression;
    const raw = c && c.rawBytes > 0 ? c.rawBytes : 0;
    bytes += raw > 0 ? raw : (it.totalSize ?? 0);
    if (c && raw > 0 && c.wireBytes > 0) {
      savedBytes += Math.max(0, raw - c.wireBytes);
      compressedRaw += raw;
    }
  }
  return {
    transfers,
    bytes,
    savedBytes,
    avgSavedPct: compressedRaw > 0 ? Math.round((savedBytes / compressedRaw) * 100) : null,
  };
}

/** transfer states after which the recent-transfers list must be reloaded */
export function reloadOnState(state: string): boolean {
  return state === "cancelled";
}
