// Pure helpers behind the Monitor tab's saved-runs analytics.
import type { RunRecord } from "./api";

export const BASELINE = "croc gốc";

const key = (r: RunRecord) =>
  `${r.fileName}|${r.sizeBytes}|${Math.floor((r.rateLimitMbps ?? 0) + 0.5)}|${r.side}`;

/**
 * run id → (mean time of the croc-gốc runs of the same file, size and
 * bandwidth) ÷ (the run's time). Runs without such a baseline are absent.
 * Mirrors speedups() in runexport.go so the report and the screen agree.
 */
export function speedupMap(runs: RunRecord[]): Map<string, number> {
  const sum = new Map<string, number>();
  const n = new Map<string, number>();
  for (const r of runs) {
    if (r.techniqueName === BASELINE && r.durationMs > 0 && r.status === "completed") {
      sum.set(key(r), (sum.get(key(r)) ?? 0) + r.durationMs);
      n.set(key(r), (n.get(key(r)) ?? 0) + 1);
    }
  }
  const out = new Map<string, number>();
  for (const r of runs) {
    const k = key(r);
    const c = n.get(k) ?? 0;
    if (c > 0 && r.durationMs > 0 && r.status === "completed") {
      out.set(r.id, sum.get(k)! / c / r.durationMs);
    }
  }
  return out;
}

export interface Kpis {
  count: number;
  completed: number;
  totalBytes: number;
  avgSavedPct: number | null;
  avgSpeedup: number | null;
}

export function kpis(runs: RunRecord[]): Kpis {
  const done = runs.filter((r) => r.status === "completed");
  const withWire = done.filter((r) => r.wireBytes > 0);
  const sp = speedupMap(runs);
  const gains = runs
    .filter((r) => r.techniqueName !== BASELINE && sp.has(r.id))
    .map((r) => sp.get(r.id)!);
  const avg = (xs: number[]) => (xs.length ? xs.reduce((a, b) => a + b, 0) / xs.length : null);
  return {
    count: runs.length,
    completed: done.length,
    totalBytes: done.reduce((a, r) => a + r.sizeBytes, 0), // a failed run moved no data
    avgSavedPct: avg(withWire.map((r) => r.savedPct)),
    avgSpeedup: avg(gains),
  };
}

export interface RunFilter {
  q: string;
  technique: string;
  source: string;
}

export function filterRuns(runs: RunRecord[], f: RunFilter): RunRecord[] {
  const q = f.q.trim().toLowerCase();
  return runs.filter(
    (r) =>
      (!q || r.fileName.toLowerCase().includes(q) || (r.note ?? "").toLowerCase().includes(q)) &&
      (!f.technique || r.techniqueName === f.technique) &&
      (!f.source || r.source === f.source)
  );
}

export type SortKey = "startedAt" | "durationMs" | "mbps" | "wireBytes" | "savedPct" | "sizeBytes";

export function sortRuns(runs: RunRecord[], by: SortKey, dir: "asc" | "desc"): RunRecord[] {
  const val = (r: RunRecord) => (by === "startedAt" ? Date.parse(r.startedAt) : (r[by] as number));
  const s = [...runs].sort((a, b) => val(a) - val(b));
  return dir === "asc" ? s : s.reverse();
}

/** runs to chart: the selection, else the newest `limit`, oldest first */
export function pickForCharts(
  runs: RunRecord[],
  selected: Set<string>,
  limit: number
): RunRecord[] {
  if (selected.size > 0) {
    return sortRuns(
      runs.filter((r) => selected.has(r.id)),
      "startedAt",
      "asc"
    ).slice(0, limit);
  }
  // without a choice, chart the latest runs that finished with data
  const usable = runs.filter((r) => r.status === "completed" && r.durationMs > 0);
  return sortRuns(usable, "startedAt", "desc").slice(0, limit).reverse();
}
