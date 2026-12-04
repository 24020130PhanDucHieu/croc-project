// Model behind the transfer topology view. croc reports totals only, so the
// per-lane split is a visual model of those totals, not per-connection data.
import { Sample, codecShares, deriveRates, mixDelta } from "./compression";
import type { Phase } from "./useTransfer";

export type LaneState = "idle" | "connecting" | "active" | "done" | "error";

export interface LaneModel {
  state: LaneState;
  rawBps: number;
  wireBps: number;
  /** wire ÷ raw bytes so far, in (0, 1]; 1 without adaptive data */
  narrowing: number;
  /** packets per second on each data lane, 0..12 */
  packetsPerSec: number;
  /** codec of each of the next 10 packets, weighted by the last interval */
  colors: string[];
}

export const PACKET_SLOTS = 10;

function stateOf(phase: Phase): LaneState {
  switch (phase) {
    case "connecting":
    case "waiting":
      return "connecting";
    case "transferring":
      return "active";
    case "done":
      return "done";
    case "error":
      return "error";
    default:
      return "idle";
  }
}

/** spread n slots over codec shares by largest remainder */
function allot(mix: Record<string, number>, n: number): string[] {
  const shares = codecShares(mix);
  if (shares.length === 0) return [];
  const exact = shares.map((s) => ({ codec: s.codec, x: s.share * n }));
  const counts = exact.map((e) => Math.floor(e.x));
  let left = n - counts.reduce((a, b) => a + b, 0);
  const order = exact.map((e, i) => ({ i, r: e.x - Math.floor(e.x) })).sort((a, b) => b.r - a.r);
  for (let k = 0; left > 0; k = (k + 1) % order.length, left--) counts[order[k].i]++;
  return exact.flatMap((e, i) => Array<string>(counts[i]).fill(e.codec));
}

export function laneModel(samples: Sample[], phase: Phase): LaneModel {
  const state = stateOf(phase);
  const rates = deriveRates(samples);
  const last = samples[samples.length - 1];
  const adaptive = !!last && last.raw > 0 && last.wire > 0;
  const narrowing = adaptive ? Math.min(1, Math.max(0.05, last.wire / last.raw)) : 1;
  const rawBps = rates.effectiveBps;
  const packetsPerSec = rawBps > 0 ? Math.min(12, Math.max(1, Math.log10(rawBps / 1e4) * 3)) : 0;
  const colors =
    adaptive && samples.length >= 2
      ? allot(mixDelta(samples[samples.length - 2], last), PACKET_SLOTS)
      : [];
  return { state, rawBps, wireBps: rates.wireBps, narrowing, packetsPerSec, colors };
}

/** whether the packet animation should spend frames right now */
export function shouldAnimate(o: {
  active: boolean;
  pps: number;
  hidden: boolean;
  onScreen: boolean;
  reduced: boolean;
}): boolean {
  return o.active && o.pps > 0 && !o.hidden && o.onScreen && !o.reduced;
}
