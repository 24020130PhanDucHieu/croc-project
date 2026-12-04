import { describe, expect, it } from "vitest";
import { etaSeconds, formatEta, visibleChunks, techniqueChips, TECHNIQUE_KEYS } from "./live";
import type { ChunkRecord, Technique } from "./api";

const c = (seq: number, codec: string): ChunkRecord => ({
  seq,
  conn: 0,
  pos: 0,
  codec,
  raw: 1,
  wire: 1,
  entropy: 4,
  compressUs: 0,
  sendUs: 0,
  decodeUs: 0,
  atNanos: 0,
});

describe("etaSeconds", () => {
  it("divides remaining bytes by the rate", () => {
    expect(etaSeconds(40e6, 100e6, 10e6)).toBeCloseTo(6);
  });
  it("is null without a rate, total, or when done", () => {
    expect(etaSeconds(1, 10, 0)).toBeNull();
    expect(etaSeconds(1, 0, 5)).toBeNull();
    expect(etaSeconds(10, 10, 5)).toBeNull();
    expect(etaSeconds(1, 10, NaN)).toBeNull();
  });
});

describe("formatEta", () => {
  it("renders seconds, minutes and hours in Vietnamese", () => {
    expect(formatEta(7.2)).toBe("7 giây");
    expect(formatEta(65)).toBe("1 phút 5 giây");
    expect(formatEta(3 * 3600 + 120)).toBe("hơn 3 giờ");
    expect(formatEta(null)).toBe("—");
  });
});

describe("visibleChunks", () => {
  const rows = [c(1, "s2"), c(2, "zstd"), c(3, "s2"), c(4, "stored")];
  it("returns the newest first, capped", () => {
    expect(visibleChunks(rows, "", 2).map((r) => r.seq)).toEqual([4, 3]);
  });
  it("filters by codec before capping", () => {
    expect(visibleChunks(rows, "s2", 5).map((r) => r.seq)).toEqual([3, 1]);
  });
});

describe("techniqueChips", () => {
  it("lists every switch with its state", () => {
    const t: Technique = {
      adaptive: true,
      entropySkip: false,
      backoff: true,
      zstdBest: false,
      pipeline: true,
    };
    const chips = techniqueChips(t);
    expect(chips.map((x) => x.key)).toEqual(TECHNIQUE_KEYS);
    expect(chips.filter((x) => x.on).map((x) => x.key)).toEqual([
      "adaptive",
      "backoff",
      "pipeline",
    ]);
  });
});
