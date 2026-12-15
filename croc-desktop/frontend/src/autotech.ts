import type { TechniqueAdvice } from "./api";

/** Where a change to the technique set came from. */
export type TechSource = "advice" | "manual" | "preset";

/**
 * Automatic mode stays on only while the advice itself drives the switches:
 * the moment the user picks a preset or flips a switch, they are in charge.
 */
export function nextAuto(auto: boolean, source: TechSource): boolean {
  return source === "advice" ? auto : false;
}

/**
 * Fetches advice for a list of files. A slow answer for an earlier list must
 * never overwrite the answer for the current one, so only the newest request
 * is applied; `apply(null)` means "no advice" (no files, or analysis failed,
 * in which case the switches are left as they are).
 */
export function createAdviceLoader(fetchAdvice: (paths: string[]) => Promise<TechniqueAdvice>) {
  let latest = 0;
  return {
    load(paths: string[], apply: (advice: TechniqueAdvice | null) => void) {
      const mine = ++latest;
      if (paths.length === 0) {
        apply(null);
        return;
      }
      fetchAdvice(paths).then(
        (a) => mine === latest && apply(a),
        () => mine === latest && apply(null)
      );
    },
    /** drop whatever is still in flight (component unmounted, auto switched off) */
    cancel() {
      latest++;
    },
  };
}

export interface SendEstimate {
  rawBytes: number;
  wireBytes: number;
  savedPct: number;
  /** seconds to send at the measured link speed; null when the link is unknown */
  seconds: number | null;
  rawSeconds: number | null;
}

/** Before/after figures for the Send tab, from the sample the analysis took. */
export function estimateSend(a: TechniqueAdvice | null | undefined): SendEstimate | null {
  const raw = a?.totalBytes ?? 0;
  if (!a || raw <= 0 || a.class === "unknown" || a.class === "tiny") return null;
  const ratio = Math.min(1, Math.max(0, a.sampleRatio));
  const wire = Math.round(raw * ratio);
  const link = a.linkMBps > 0 ? a.linkMBps * 1e6 : 0;
  return {
    rawBytes: raw,
    wireBytes: wire,
    savedPct: Math.round((1 - ratio) * 100),
    seconds: link ? wire / link : null,
    rawSeconds: link ? raw / link : null,
  };
}

const ONE_MB = 1 << 20;

/** Formats estimated smart-repack wire savings, hiding values below 1 MB. */
export function formatRepackSaving(savingBytes: number | null | undefined): string | null {
  if (!savingBytes || savingBytes < ONE_MB) return null;
  return `~${Math.round(savingBytes / ONE_MB)} MB`;
}
