// Pure helpers behind the scenario benchmark (link emulation + engine variants).
import type { ScenarioLink, ScenarioResult, ScenarioVariant } from "./api";

/** Datasets that are a folder of many small files rather than one file. */
export function isFolderKind(kind: string): boolean {
  return kind === "manyfiles";
}

/** Variants that only change anything when a folder of many files is sent. */
export function needsFolder(v: ScenarioVariant): boolean {
  return v.bundle;
}

/** Link rate as text: "10 Mbps", "∞" when unlimited. */
export function describeRate(link: ScenarioLink): string {
  if (link.steps && link.steps.length > 1) {
    return link.steps.map((s) => s.rateMbps).join(" → ") + " Mbps";
  }
  return link.rateMbps > 0 ? `${link.rateMbps} Mbps` : "∞";
}

/**
 * A generous upper bound, in seconds, for running every chosen variant once.
 * Per-file protocol cost grows with the round-trip time, which is what makes
 * bundling matter, so folder datasets add it for the variants that do not bundle.
 */
export function estimateSeconds(
  link: ScenarioLink,
  kind: string,
  sizeMB: number,
  variants: ScenarioVariant[]
): number {
  const wire = link.rateMbps > 0 ? (sizeMB * 8) / Math.min(link.rateMbps, 1e6) : 0;
  const files = isFolderKind(kind) ? Math.round(sizeMB * 43) : 1;
  let total = 0;
  for (const v of variants) {
    const perFile = v.bundle ? 0 : 0.01 + link.rttMs * 0.0042;
    total += 4 + wire + (files > 1 ? files * perFile : 0) + link.rttMs * 0.04;
  }
  return Math.ceil(total);
}

export interface ScenarioRow {
  result: ScenarioResult;
  /** baseline seconds ÷ this seconds; 1 for the baseline itself */
  speedup: number;
  /** wire bytes saved relative to the baseline, 0..100 (never negative) */
  savedPct: number;
  fastest: boolean;
}

/**
 * Rows for the results table, in the order the variants ran. The baseline is
 * the original croc ("legacy") when it ran, otherwise the first result.
 */
export function scenarioRows(results: ScenarioResult[]): ScenarioRow[] {
  if (results.length === 0) return [];
  const base = results.find((r) => r.variant === "legacy") ?? results[0];
  const best = Math.min(...results.map((r) => (r.seconds > 0 ? r.seconds : Infinity)));
  return results.map((r) => ({
    result: r,
    speedup: r.seconds > 0 ? base.seconds / r.seconds : 0,
    savedPct:
      base.wireBytes > 0 ? Math.max(0, Math.round((1 - r.wireBytes / base.wireBytes) * 100)) : 0,
    fastest: results.length > 1 && r.seconds > 0 && r.seconds === best,
  }));
}

/** True when every result's received data matched the source. */
export function allHashOk(results: ScenarioResult[]): boolean {
  return results.length > 0 && results.every((r) => r.hashOk);
}

/**
 * Croc-Adapt names its codecs differently from the desktop's engine ("raw",
 * "zstd-fast"…): fold them onto the names the codec bar knows.
 */
export function normalizeMix(mix: Record<string, number> | undefined): Record<string, number> | undefined {
  if (!mix) return undefined;
  const out: Record<string, number> = {};
  for (const [name, n] of Object.entries(mix)) {
    const key =
      name === "raw"
        ? "stored"
        : name === "zstd-fast" || name === "zstd-default" || name === "zstd-better"
          ? "zstd"
          : name;
    out[key] = (out[key] ?? 0) + n;
  }
  return out;
}
