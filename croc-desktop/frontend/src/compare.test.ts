import { describe, expect, it } from "vitest";
import { rankRuns } from "./compare";
import type { CompareResult } from "./api";

const r = (preset: string, seconds: number, wire: number, ok = true): CompareResult => ({
  preset,
  label: preset,
  variant: preset,
  seconds,
  sizeBytes: 8e6,
  wireBytes: wire,
  mbps: 8 / seconds,
  hashOk: ok,
  kind: "text",
  rateMbps: 10,
});

describe("rankRuns", () => {
  it("scores every run against the baseline preset", () => {
    const rows = rankRuns(
      [r("croc-goc", 8, 8e6), r("toi-uu", 4, 3e6), r("chi-s2", 5, 5e6)],
      "croc-goc"
    );
    expect(rows.map((x) => x.speedup.toFixed(2))).toEqual(["1.00", "2.00", "1.60"]);
    expect(rows.find((x) => x.best)?.preset).toBe("toi-uu");
    expect(rows[1].savedPct).toBe(63);
  });
  it("falls back to the first run when the baseline is missing", () => {
    const rows = rankRuns([r("a", 10, 10), r("b", 5, 5)], "croc-goc");
    expect(rows[1].speedup).toBeCloseTo(2);
  });
  it("never ranks a run whose hash did not match as best", () => {
    const rows = rankRuns([r("croc-goc", 8, 8e6), r("toi-uu", 1, 1e6, false)], "croc-goc");
    expect(rows[1].hashOk).toBe(false);
    expect(rows.find((x) => x.best)?.preset).toBe("croc-goc");
  });
  it("is empty for no results", () => {
    expect(rankRuns([], "croc-goc")).toEqual([]);
  });
});
