// Pure helpers behind the live compression panel. Samples come from
// transfer:progress events; adaptive fields are cumulative totals.

export interface Sample {
  /** ms timestamp */
  t: number;
  /** cumulative raw (file) bytes through adaptive compression; 0 when not in use */
  raw: number;
  /** cumulative bytes those raw bytes became on the wire */
  wire: number;
  /** cumulative bytes done (raw when adaptive, else the progress counter) */
  done: number;
  /** raw bytes per codec name, cumulative */
  mix: Record<string, number>;
}

export const SAMPLE_CAP = 120;
export const RATE_WINDOW_MS = 3000;

/** Codec display order: plain first, then fast → strong. */
export const CODEC_ORDER = ["stored", "s2", "huffman", "zstd", "zstd-best"];

/**
 * Append a sample, keeping at most SAMPLE_CAP. A sample closer than minGapMs
 * to the previous one replaces it instead, so bursts of progress events never
 * create near-zero intervals (which would read as huge rate spikes).
 */
export function pushSample(ring: Sample[], s: Sample, minGapMs = 0): Sample[] {
  const last = ring[ring.length - 1];
  if (last && minGapMs > 0 && s.t - last.t < minGapMs && ring.length > 1) {
    const next = ring.slice(0, -1);
    next.push(s);
    return next;
  }
  if (last && minGapMs > 0 && s.t - last.t < minGapMs) {
    return ring; // keep the first sample as the interval anchor
  }
  const next = ring.length >= SAMPLE_CAP ? ring.slice(ring.length - SAMPLE_CAP + 1) : ring.slice();
  next.push(s);
  return next;
}

export interface Rates {
  /** file bytes per second delivered */
  effectiveBps: number;
  /** bytes per second actually put on the wire (adaptive only, else = effective) */
  wireBps: number;
  /** raw/wire over the window; null without adaptive data */
  speedup: number | null;
  /** share of raw bytes not sent, cumulative, 0..100; null without adaptive data */
  savedPct: number | null;
}

export function deriveRates(samples: Sample[]): Rates {
  const none: Rates = { effectiveBps: 0, wireBps: 0, speedup: null, savedPct: null };
  if (samples.length === 0) return none;
  const last = samples[samples.length - 1];
  const savedPct = last.raw > 0 ? Math.max(0, Math.round((1 - last.wire / last.raw) * 100)) : null;
  if (samples.length < 2) return { ...none, savedPct };
  // newest sample at or before the window start, else the oldest one
  let first = samples[0];
  for (const s of samples) {
    if (s.t <= last.t - RATE_WINDOW_MS) first = s;
    else break;
  }
  const dt = (last.t - first.t) / 1000;
  if (dt <= 0) return { ...none, savedPct };
  const dDone = Math.max(0, last.done - first.done);
  const dRaw = last.raw - first.raw;
  const dWire = last.wire - first.wire;
  const effectiveBps = dDone / dt;
  if (last.raw <= 0 || dRaw <= 0 || dWire <= 0) {
    return { effectiveBps, wireBps: effectiveBps, speedup: null, savedPct };
  }
  return { effectiveBps, wireBps: dWire / dt, speedup: dRaw / dWire, savedPct };
}

export interface CodecShare {
  codec: string;
  share: number;
}

export function codecShares(mix: Record<string, number> | undefined | null): CodecShare[] {
  if (!mix) return [];
  const entries = Object.entries(mix).filter(([, v]) => v > 0);
  const total = entries.reduce((a, [, v]) => a + v, 0);
  if (total <= 0) return [];
  const rank = (c: string) => {
    const i = CODEC_ORDER.indexOf(c);
    return i < 0 ? CODEC_ORDER.length : i;
  };
  return entries
    .sort((a, b) => rank(a[0]) - rank(b[0]) || a[0].localeCompare(b[0]))
    .map(([codec, v]) => ({ codec, share: v / total }));
}

/** Per-interval codec mix between two cumulative samples (for the timeline strip). */
export function mixDelta(prev: Sample | undefined, cur: Sample): Record<string, number> {
  const out: Record<string, number> = {};
  for (const [k, v] of Object.entries(cur.mix)) {
    const d = v - (prev?.mix[k] ?? 0);
    if (d > 0) out[k] = d;
  }
  return out;
}

export function formatRate(bps: number): string {
  if (!isFinite(bps) || bps <= 0) return "0 B/s";
  const units = ["B/s", "KB/s", "MB/s", "GB/s"];
  let i = 0;
  let v = bps;
  while (v >= 1000 && i < units.length - 1) {
    v /= 1000;
    i++;
  }
  return `${v >= 100 ? Math.round(v) : v.toFixed(1)} ${units[i]}`;
}
