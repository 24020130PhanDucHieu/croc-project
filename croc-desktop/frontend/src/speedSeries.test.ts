import { describe, expect, it } from "vitest";
import { speedSeries } from "./speedSeries";
import type { Sample } from "./compression";

const s = (t: number, done: number, raw: number, wire: number): Sample => ({
  t,
  done,
  raw,
  wire,
  mix: {},
});

describe("speedSeries", () => {
  it("computes per-interval rates", () => {
    const out = speedSeries([s(0, 0, 0, 0), s(1000, 10e6, 10e6, 4e6)]);
    expect(out).toHaveLength(1);
    expect(out[0].effective).toBeCloseTo(10e6);
    expect(out[0].wire).toBeCloseTo(4e6);
  });
  it("uses effective rate as wire rate without adaptive data", () => {
    const out = speedSeries([s(0, 0, 0, 0), s(500, 1e6, 0, 0)]);
    expect(out[0].wire).toBeCloseTo(out[0].effective);
  });
  it("skips equal or backwards timestamps and never goes negative", () => {
    const out = speedSeries([
      s(0, 0, 0, 0),
      s(0, 5, 5, 5),
      s(1000, 4, 4, 4),
      s(2000, 1e6, 1e6, 5e5),
    ]);
    for (const p of out) {
      expect(p.effective).toBeGreaterThanOrEqual(0);
      expect(Number.isFinite(p.effective)).toBe(true);
    }
  });
  it("is empty for fewer than two samples", () => {
    expect(speedSeries([])).toEqual([]);
    expect(speedSeries([s(0, 1, 1, 1)])).toEqual([]);
  });
});
