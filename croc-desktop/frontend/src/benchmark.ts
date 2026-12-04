// Pure helpers behind the Benchmark tab.
import type { BenchResult, RecordedFinalRow } from "./api";

export const DATASET_ORDER = ["text", "log", "mixed", "alt", "random", "zip"];

export interface SpeedupRow {
  kind: string;
  rateMbps: number;
  speedup: number;
  stockMBps: number;
  adaptiveMBps: number;
  wireRatio: number;
  reps: string;
}

/** adaptive ÷ stock croc throughput per recorded cell */
export function finalSpeedups(rows: RecordedFinalRow[]): SpeedupRow[] {
  return rows
    .filter((r) => r.stockMBps > 0)
    .map((r) => ({
      kind: r.kind,
      rateMbps: r.rateMbps,
      speedup: r.speedup ?? r.adaptiveMBps / r.stockMBps,
      stockMBps: r.stockMBps,
      adaptiveMBps: r.adaptiveMBps,
      wireRatio: r.wireRatio,
      reps: r.reps,
    }));
}

export function groupByKind<T extends { kind: string; rateMbps: number }>(
  rows: T[]
): { kind: string; rows: T[] }[] {
  const rank = (k: string) => {
    const i = DATASET_ORDER.indexOf(k);
    return i < 0 ? DATASET_ORDER.length : i;
  };
  const kinds = [...new Set(rows.map((r) => r.kind))].sort((a, b) => rank(a) - rank(b));
  return kinds.map((kind) => ({
    kind,
    rows: rows.filter((r) => r.kind === kind).sort((a, b) => a.rateMbps - b.rateMbps),
  }));
}

export interface RunComparison {
  /** legacy seconds ÷ adaptive seconds */
  speedup: number;
  /** wire bytes adaptive saved relative to legacy, 0..100 */
  savedPct: number;
  bothHashOk: boolean;
  legacy: BenchResult;
  adaptive: BenchResult;
}

export function compareRun(results: BenchResult[]): RunComparison | null {
  const legacy = results.find((r) => r.variant === "legacy");
  const adaptive = results.find((r) => r.variant === "adaptive");
  if (!legacy || !adaptive || adaptive.seconds <= 0 || legacy.wireBytes <= 0) return null;
  return {
    speedup: legacy.seconds / adaptive.seconds,
    savedPct: Math.max(0, Math.round((1 - adaptive.wireBytes / legacy.wireBytes) * 100)),
    bothHashOk: legacy.hashOk && adaptive.hashOk,
    legacy,
    adaptive,
  };
}
