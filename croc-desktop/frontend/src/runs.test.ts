import { describe, expect, it } from "vitest";
import { filterRuns, kpis, sortRuns, speedupMap, pickForCharts } from "./runs";
import type { RunRecord } from "./api";

const run = (id: string, over: Partial<RunRecord> = {}): RunRecord => ({
  id,
  startedAt: "2026-12-04T10:00:00Z",
  source: "truyền",
  side: "send",
  fileName: "log.txt",
  sizeBytes: 52e6,
  technique: { adaptive: true, entropySkip: true, backoff: true, zstdBest: true, pipeline: false },
  techniqueName: "Tối ưu (mặc định)",
  durationMs: 4000,
  mbps: 13,
  rawBytes: 52e6,
  wireBytes: 17e6,
  savedPct: 67,
  chunks: 1600,
  status: "completed",
  ...over,
});
const base = (id: string, ms = 8000, over: Partial<RunRecord> = {}) =>
  run(id, { techniqueName: "croc gốc", durationMs: ms, wireBytes: 34e6, savedPct: 35, ...over });

describe("speedupMap", () => {
  it("divides the mean croc-gốc time of the same file by the run's time", () => {
    const m = speedupMap([base("b1", 8000), base("b2", 10000), run("o1", { durationMs: 4500 })]);
    expect(m.get("o1")).toBeCloseTo(2);
    expect(m.get("b1")).toBeCloseTo(9000 / 8000);
  });
  it("only compares runs of the same file, size and bandwidth", () => {
    const m = speedupMap([
      base("b1"),
      run("o-other-file", { fileName: "other.txt" }),
      run("o-other-bw", { rateLimitMbps: 10 }),
    ]);
    expect(m.has("o-other-file")).toBe(false);
    expect(m.has("o-other-bw")).toBe(false);
  });
  it("ignores cancelled runs", () => {
    const m = speedupMap([base("b1"), run("c", { status: "cancelled" })]);
    expect(m.has("c")).toBe(false);
  });
});

describe("kpis", () => {
  it("summarises runs", () => {
    const k = kpis([base("b1"), run("o1"), run("x", { status: "error", wireBytes: 0 })]);
    expect(k.count).toBe(3);
    expect(k.completed).toBe(2);
    expect(k.totalBytes).toBe(104e6);
    expect(k.avgSavedPct).toBeCloseTo(51);
    expect(k.avgSpeedup).toBeCloseTo(2); // only the non-baseline run with a baseline
  });
  it("has nulls without data", () => {
    const k = kpis([]);
    expect(k.avgSavedPct).toBeNull();
    expect(k.avgSpeedup).toBeNull();
  });
});

describe("filterRuns / sortRuns / pickForCharts", () => {
  const rs = [
    run("a", { fileName: "Alpha.log" }),
    run("b", { fileName: "beta.txt", techniqueName: "croc gốc" }),
    run("c", { source: "so sánh" }),
  ];
  it("filters by text, technique and source", () => {
    expect(filterRuns(rs, { q: "alp", technique: "", source: "" }).map((r) => r.id)).toEqual(["a"]);
    expect(filterRuns(rs, { q: "", technique: "croc gốc", source: "" }).map((r) => r.id)).toEqual([
      "b",
    ]);
    expect(filterRuns(rs, { q: "", technique: "", source: "so sánh" }).map((r) => r.id)).toEqual([
      "c",
    ]);
  });
  it("sorts by a numeric key either way", () => {
    const x = [
      run("a", { durationMs: 3 }),
      run("b", { durationMs: 1 }),
      run("c", { durationMs: 2 }),
    ];
    expect(sortRuns(x, "durationMs", "asc").map((r) => r.id)).toEqual(["b", "c", "a"]);
    expect(sortRuns(x, "durationMs", "desc").map((r) => r.id)).toEqual(["a", "c", "b"]);
  });
  it("charts the selection, else the latest few, oldest first, capped", () => {
    const x = Array.from({ length: 12 }, (_, i) =>
      run(`r${i}`, { startedAt: `2026-12-04T10:${String(59 - i).padStart(2, "0")}:00Z` })
    );
    expect(pickForCharts(x, new Set(["r3", "r1"]), 8).map((r) => r.id)).toEqual(["r3", "r1"]);
    const latest = pickForCharts(x, new Set(), 8);
    expect(latest).toHaveLength(8);
    expect(latest[0].id).toBe("r7"); // oldest of the 8 newest
    const withCancelled = [
      ...x,
      run("zz", { status: "cancelled", durationMs: 0, startedAt: "2026-12-04T11:59:00Z" }),
    ];
    expect(pickForCharts(withCancelled, new Set(), 8).some((r) => r.id === "zz")).toBe(false);
  });
});
