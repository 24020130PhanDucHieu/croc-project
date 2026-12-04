import { describe, expect, it } from "vitest";
import { bestSpeedups, historyTotals } from "./dashboard";
import type { HistoryItem, RecordedFinalRow } from "./api";

const row = (kind: string, rateMbps: number, speedup: number): RecordedFinalRow => ({
  kind,
  rateMbps,
  stockMBps: 1,
  noCompressMBps: 1,
  adaptiveMBps: speedup,
  speedup,
  wireRatio: 0.5,
  reps: "3 / 3",
});

describe("bestSpeedups", () => {
  it("returns the top n by speedup", () => {
    const out = bestSpeedups(
      [row("text", 1, 1.36), row("log", 50, 3.76), row("text", 500, 2.79)],
      2
    );
    expect(out.map((r) => `${r.kind}/${r.rateMbps}`)).toEqual(["log/50", "text/500"]);
  });
  it("handles empty input", () => {
    expect(bestSpeedups([], 3)).toEqual([]);
  });
});

const item = (
  status: HistoryItem["status"],
  raw: number,
  wire: number,
  size = raw
): HistoryItem => ({
  id: String(Math.random()),
  time: "2026-12-03T00:00:00Z",
  direction: "send",
  status,
  totalSize: size,
  compression:
    raw > 0 ? { rawBytes: raw, wireBytes: wire, durationMs: 1000, bytesPerSec: raw } : null,
});

describe("historyTotals", () => {
  it("sums completed transfers and saved bytes", () => {
    const t = historyTotals([
      item("completed", 100, 40),
      item("completed", 100, 60),
      item("error", 999, 1),
    ]);
    expect(t.transfers).toBe(2);
    expect(t.bytes).toBe(200);
    expect(t.savedBytes).toBe(100);
    expect(t.avgSavedPct).toBe(50);
  });
  it("has null average without compression data", () => {
    const t = historyTotals([item("completed", 0, 0, 500)]);
    expect(t.bytes).toBe(500);
    expect(t.savedBytes).toBe(0);
    expect(t.avgSavedPct).toBeNull();
  });
});
