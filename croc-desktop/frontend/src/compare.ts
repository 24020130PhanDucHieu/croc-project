// Ranks the runs of the Send tab's technique comparison.
import type { CompareResult } from "./api";

export interface RankedRun extends CompareResult {
  /** baseline seconds ÷ this run's seconds */
  speedup: number;
  /** wire bytes saved against the baseline, 0..100 */
  savedPct: number;
  /** fastest run whose hash matched */
  best: boolean;
}

export function rankRuns(runs: CompareResult[], baselinePreset: string): RankedRun[] {
  if (runs.length === 0) return [];
  const base = runs.find((r) => r.preset === baselinePreset) ?? runs[0];
  const rows = runs.map((r) => ({
    ...r,
    speedup: r.seconds > 0 ? base.seconds / r.seconds : 0,
    savedPct:
      base.wireBytes > 0 ? Math.max(0, Math.round((1 - r.wireBytes / base.wireBytes) * 100)) : 0,
    best: false,
  }));
  const verified = rows.filter((r) => r.hashOk && r.seconds > 0);
  if (verified.length > 0) {
    const fastest = verified.reduce((a, b) => (b.seconds < a.seconds ? b : a));
    rows.forEach((r) => (r.best = r === fastest));
  }
  return rows;
}
