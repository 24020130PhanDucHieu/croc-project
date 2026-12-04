import { describe, expect, it } from "vitest";
import { compareRun, finalSpeedups, groupByKind } from "./benchmark";
import type { BenchResult, RecordedFinalRow } from "./api";

const row = (
  kind: string,
  rateMbps: number,
  stock: number,
  adaptive: number
): RecordedFinalRow => ({
  kind,
  rateMbps,
  stockMBps: stock,
  noCompressMBps: 0,
  adaptiveMBps: adaptive,
  wireRatio: 0.5,
  reps: "3 / 3",
});

const res = (
  variant: "legacy" | "adaptive",
  seconds: number,
  wire: number,
  ok = true
): BenchResult => ({
  variant,
  seconds,
  sizeBytes: 8e6,
  wireBytes: wire,
  mbps: 8 / seconds,
  hashOk: ok,
  kind: "text",
  rateMbps: 10,
});

describe("finalSpeedups", () => {
  it("divides adaptive by stock MB/s", () => {
    const out = finalSpeedups([row("text", 50, 10.02, 16.66)]);
    expect(out[0].speedup).toBeCloseTo(1.66, 2);
  });
  it("prefers the table's own speedup column", () => {
    expect(finalSpeedups([{ ...row("text", 1, 0.21, 0.28), speedup: 1.36 }])[0].speedup).toBe(1.36);
  });
  it("skips rows with no stock throughput", () => {
    expect(finalSpeedups([row("text", 50, 0, 3)])).toEqual([]);
  });
});

describe("groupByKind", () => {
  it("groups in a fixed dataset order with ascending rates", () => {
    const g = groupByKind(
      finalSpeedups([row("random", 10, 1, 1), row("text", 50, 1, 2), row("text", 1, 1, 1.3)])
    );
    expect(g.map((x) => x.kind)).toEqual(["text", "random"]);
    expect(g[0].rows.map((r) => r.rateMbps)).toEqual([1, 50]);
  });
});

describe("compareRun", () => {
  it("returns null until both variants finished", () => {
    expect(compareRun([res("legacy", 4, 8e6)])).toBeNull();
    expect(compareRun([])).toBeNull();
  });
  it("computes speedup and saved bytes", () => {
    const c = compareRun([res("legacy", 4, 8e6), res("adaptive", 2, 3e6)]);
    expect(c?.speedup).toBeCloseTo(2);
    expect(c?.savedPct).toBe(63);
    expect(c?.bothHashOk).toBe(true);
  });
  it("flags any hash mismatch", () => {
    expect(compareRun([res("legacy", 4, 8e6), res("adaptive", 2, 3e6, false)])?.bothHashOk).toBe(
      false
    );
  });
});
