// Per-interval throughput series for the live speed chart.
import type { Sample } from "./compression";

export interface SpeedPoint {
  t: number;
  /** file bytes delivered per second */
  effective: number;
  /** bytes put on the wire per second (= effective without adaptive data) */
  wire: number;
}

export function speedSeries(samples: Sample[]): SpeedPoint[] {
  const out: SpeedPoint[] = [];
  for (let i = 1; i < samples.length; i++) {
    const a = samples[i - 1];
    const b = samples[i];
    const dt = (b.t - a.t) / 1000;
    if (!(dt > 0)) continue;
    const effective = Math.max(0, b.done - a.done) / dt;
    const adaptive = b.raw > 0 && b.raw - a.raw > 0;
    const wire = adaptive ? Math.max(0, b.wire - a.wire) / dt : effective;
    out.push({ t: b.t, effective, wire });
  }
  return out;
}
