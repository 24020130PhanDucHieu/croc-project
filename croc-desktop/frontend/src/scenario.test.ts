import { describe, expect, it } from "vitest";
import type { ScenarioLink, ScenarioResult, ScenarioVariant } from "./api";
import {
  allHashOk,
  describeRate,
  estimateSeconds,
  isFolderKind,
  needsFolder,
  normalizeMix,
  scenarioRows,
} from "./scenario";

const res = (variant: string, seconds: number, wireBytes: number, hashOk = true): ScenarioResult => ({
  variant,
  seconds,
  sizeBytes: 1_000_000,
  wireBytes,
  mbps: 1 / seconds,
  hashOk,
  kind: "text",
  rateMbps: 10,
  link: "10m",
  files: 1,
  rttMs: 0,
});

const link = (over: Partial<ScenarioLink> = {}): ScenarioLink => ({
  id: "x",
  name: "x",
  desc: "",
  rateMbps: 10,
  rttMs: 0,
  ...over,
});

const variant = (id: string, bundle = false): ScenarioVariant => ({ id, name: id, desc: "", bundle });

describe("scenario helpers", () => {
  it("describes a rate, an unlimited link and a changing rate", () => {
    expect(describeRate(link())).toBe("10 Mbps");
    expect(describeRate(link({ rateMbps: 0 }))).toBe("∞");
    expect(
      describeRate(
        link({
          steps: [
            { atSec: 0, rateMbps: 50 },
            { atSec: 1, rateMbps: 2 },
            { atSec: 4, rateMbps: 50 },
          ],
        })
      )
    ).toBe("50 → 2 → 50 Mbps");
  });

  it("knows which datasets are folders and which variants need one", () => {
    expect(isFolderKind("manyfiles")).toBe(true);
    expect(isFolderKind("text")).toBe(false);
    expect(needsFolder(variant("b", true))).toBe(true);
    expect(needsFolder(variant("a"))).toBe(false);
  });

  it("measures speedup and savings against original croc", () => {
    const rows = scenarioRows([res("legacy", 10, 1000), res("adapt-v2", 4, 400)]);
    expect(rows[0].speedup).toBe(1);
    expect(rows[1].speedup).toBe(2.5);
    expect(rows[1].savedPct).toBe(60);
    expect(rows.map((r) => r.fastest)).toEqual([false, true]);
  });

  it("falls back to the first result when legacy did not run", () => {
    const rows = scenarioRows([res("adapt-v1", 5, 500), res("adapt-v2", 2.5, 500)]);
    expect(rows[0].speedup).toBe(1);
    expect(rows[1].speedup).toBe(2);
  });

  it("never reports negative savings and marks no winner for a single run", () => {
    const rows = scenarioRows([res("legacy", 1, 100), res("adapt-v2", 1.5, 120)]);
    expect(rows[1].savedPct).toBe(0);
    expect(scenarioRows([res("legacy", 1, 100)])[0].fastest).toBe(false);
    expect(scenarioRows([])).toEqual([]);
  });

  it("reports integrity only when every result matched", () => {
    expect(allHashOk([res("a", 1, 1), res("b", 1, 1)])).toBe(true);
    expect(allHashOk([res("a", 1, 1), res("b", 1, 1, false)])).toBe(false);
    expect(allHashOk([])).toBe(false);
  });

  it("estimates longer for slow links, latency and unbundled folders", () => {
    const fast = estimateSeconds(link({ rateMbps: 100 }), "text", 8, [variant("a")]);
    const slow = estimateSeconds(link({ rateMbps: 1 }), "text", 8, [variant("a")]);
    expect(slow).toBeGreaterThan(fast);
    const wan = link({ rateMbps: 20, rttMs: 100 });
    const perFile = estimateSeconds(wan, "manyfiles", 8, [variant("a")]);
    const bundled = estimateSeconds(wan, "manyfiles", 8, [variant("b", true)]);
    expect(perFile).toBeGreaterThan(bundled * 2);
    expect(estimateSeconds(wan, "text", 8, [variant("a"), variant("b")])).toBeGreaterThan(
      estimateSeconds(wan, "text", 8, [variant("a")])
    );
  });

  it("folds Croc-Adapt codec names onto the ones the bar knows", () => {
    expect(
      normalizeMix({ raw: 10, s2: 5, "zstd-fast": 1, "zstd-default": 2, "zstd-better": 3, "zstd-best": 4, huffman: 6 })
    ).toEqual({ stored: 10, s2: 5, zstd: 6, "zstd-best": 4, huffman: 6 });
    expect(normalizeMix(undefined)).toBeUndefined();
  });
});
