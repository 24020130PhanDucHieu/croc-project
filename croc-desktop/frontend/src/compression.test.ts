import { describe, expect, it } from "vitest";
import { codecShares, deriveRates, pushSample, Sample } from "./compression";

const s = (t: number, raw: number, wire: number, done = raw): Sample => ({
  t,
  raw,
  wire,
  done,
  mix: {},
});

describe("deriveRates", () => {
  it("computes speedup from raw/wire growth over the window", () => {
    const r = deriveRates([s(0, 0, 0), s(1000, 10e6, 4e6)]);
    expect(r.speedup).toBeCloseTo(2.5);
    expect(r.effectiveBps).toBeCloseTo(10e6);
    expect(r.wireBps).toBeCloseTo(4e6);
    expect(r.savedPct).toBe(60);
  });
  it("uses only the last 3 s window", () => {
    const r = deriveRates([s(0, 0, 0), s(1000, 1e6, 1e6), s(5000, 41e6, 11e6)]);
    // window starts at the newest sample at or before t=2000: t=1000
    expect(r.speedup).toBeCloseTo(4);
  });
  it("returns null speedup without adaptive data", () => {
    const r = deriveRates([
      { t: 0, raw: 0, wire: 0, done: 0, mix: {} },
      { t: 1000, raw: 0, wire: 0, done: 5e6, mix: {} },
    ]);
    expect(r.speedup).toBeNull();
    expect(r.savedPct).toBeNull();
    expect(r.effectiveBps).toBeCloseTo(5e6);
  });
  it("handles fewer than two samples", () => {
    expect(deriveRates([]).effectiveBps).toBe(0);
    expect(deriveRates([s(0, 5, 2)]).speedup).toBeNull();
  });
});

describe("codecShares", () => {
  it("orders known codecs and sums to 1", () => {
    const sh = codecShares({ zstd: 30, stored: 10, s2: 60 });
    expect(sh.map((x) => x.codec)).toEqual(["stored", "s2", "zstd"]);
    expect(sh.reduce((a, b) => a + b.share, 0)).toBeCloseTo(1);
  });
  it("appends unknown codecs last and drops zeros", () => {
    const sh = codecShares({ mystery: 5, huffman: 5, s2: 0 });
    expect(sh.map((x) => x.codec)).toEqual(["huffman", "mystery"]);
  });
  it("is empty for no data", () => {
    expect(codecShares({})).toEqual([]);
    expect(codecShares(undefined)).toEqual([]);
  });
});

describe("pushSample", () => {
  it("caps the ring at 120 samples", () => {
    let ring: Sample[] = [];
    for (let i = 0; i < 130; i++) ring = pushSample(ring, s(i, i, i));
    expect(ring.length).toBe(120);
    expect(ring[0].t).toBe(10);
  });
});

describe("pushSample coalescing", () => {
  it("replaces the last sample when the new one is closer than minGapMs", () => {
    let ring: Sample[] = [];
    ring = pushSample(ring, s(0, 0, 0), 100);
    ring = pushSample(ring, s(1000, 10, 5), 100);
    ring = pushSample(ring, s(1001, 20, 9), 100);
    ring = pushSample(ring, s(1003, 30, 12), 100);
    expect(ring.map((x) => x.t)).toEqual([0, 1003]);
    expect(ring[1].raw).toBe(30);
  });
  it("never produces a zero-length interval for deriveRates", () => {
    let ring: Sample[] = [];
    for (let i = 0; i < 50; i++) ring = pushSample(ring, s(1000 + (i % 3), i * 1e5, i * 5e4), 100);
    const r = deriveRates(ring);
    expect(Number.isFinite(r.effectiveBps)).toBe(true);
  });
});
