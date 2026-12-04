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
