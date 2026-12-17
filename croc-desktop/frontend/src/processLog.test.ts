import { describe, expect, it } from "vitest";
import { ChunkRecord, Decision, ProcessStep } from "./api";
import { buildLog, chunkRuns, costRows, decisionToItem, filterLog, MAX_LOG_ITEMS } from "./processLog";

const dec = (p: Partial<Decision>): Decision => ({ seq: 1, chunk: 5, kind: "switch", ...p });

describe("costRows", () => {
  it("lists raw and codecs, cheapest first and marked", () => {
    const rows = costRows(dec({ costs: { zstd: 8.7e-8, s2: 1.025e-7 }, storedCost: 2e-7 }));
    expect(rows.map((r) => r.label)).toEqual(["zstd", "s2", "gửi thô"]);
    expect(rows.map((r) => r.best ?? false)).toEqual([true, false, false]);
    expect(rows[0].value).toBe("87 ms/MB");
  });
});

describe("decisionToItem", () => {
  it("maps a switch to a codec row with the cost table", () => {
    const it2 = decisionToItem(dec({ from: "s2", to: "zstd", costs: { zstd: 8.7e-8 }, storedCost: 2e-7, link: 5e6 }));
    expect(it2.category).toBe("codec");
    expect(it2.title).toContain("zstd");
    expect(it2.detail).toContain("5.0 MB/s");
    expect(it2.rows?.length).toBe(2);
    expect(it2.meta).toBe("#5");
  });
  it("maps entropy runs to the entropy category", () => {
    const it2 = decisionToItem(dec({ kind: "entropy", count: 7, entropy: 7.95 }));
    expect(it2.category).toBe("entropy");
    expect(it2.title).toContain("7 chunk");
    expect(it2.detail).toContain("7.95");
  });
  it("marks a useless probe as a warning", () => {
    expect(decisionToItem(dec({ kind: "probe-result", to: "s2", gain: false })).level).toBe("warn");
    expect(decisionToItem(dec({ kind: "probe-result", to: "s2", gain: true })).level).toBe("ok");
  });
  it("never throws on an unknown kind", () => {
    expect(decisionToItem(dec({ kind: "future" })).title).toBe("future");
  });
});

describe("buildLog", () => {
  const step = (phase: ProcessStep["phase"], title: string): ProcessStep => ({ phase, title });
  it("orders analysis, pipeline steps, then decisions", () => {
    const log = buildLog([step("analyze", "A")], [step("repack", "R")], [dec({ seq: 2 })]);
    expect(log.map((i) => i.category)).toEqual(["analyze", "repack", "codec"]);
  });
  it("treats restore steps as repack", () => {
    expect(buildLog([], [step("restore", "X")], [])[0].category).toBe("repack");
  });
  it("keeps only the newest items beyond the cap", () => {
    const many = Array.from({ length: MAX_LOG_ITEMS + 20 }, (_, i) => dec({ seq: i + 1 }));
    const log = buildLog([], [], many);
    expect(log.length).toBe(MAX_LOG_ITEMS);
    expect(log[log.length - 1].id).toBe(`d${MAX_LOG_ITEMS + 20}`);
  });
});

describe("filterLog", () => {
  it("filters by category and passes all through", () => {
    const log = buildLog([{ phase: "analyze", title: "A" }], [], [dec({ kind: "entropy", seq: 3 })]);
    expect(filterLog(log, "all").length).toBe(2);
    expect(filterLog(log, "entropy").length).toBe(1);
    expect(filterLog(log, "repack").length).toBe(0);
  });
});

describe("controller evidence rows", () => {
  const costs = { zstd: 8.7e-8, s2: 1.025e-7 };
  it("logs the first chunk as start", () => {
    const i = decisionToItem(dec({ kind: "start", to: "s2" }));
    expect(i.category).toBe("codec");
    expect(i.title).toContain("s2");
  });
  it("shows the cost table for measure, probe and refresh", () => {
    for (const kind of ["measure", "probe", "refresh"]) {
      const i = decisionToItem(dec({ kind, to: "s2", from: "zstd", costs, storedCost: 2e-7 }));
      expect(i.rows?.length, kind).toBe(3);
    }
  });
});

describe("measure results and per-chunk runs", () => {
  it("shows what a sample chunk measured", () => {
    const i = decisionToItem(dec({ kind: "measure-result", to: "zstd", ratio: 0.34, speed: 300e6, costs: { zstd: 8.7e-8 }, storedCost: 2e-7 }));
    expect(i.detail).toContain("34%");
    expect(i.detail).toContain("300 MB/s");
    expect(i.rows?.length).toBe(2);
    expect(decisionToItem(dec({ kind: "refresh-result", to: "s2", ratio: 0.5, speed: 1e9 })).title).toContain("Số đo mới");
  });
  const ck = (seq: number, codec: string, entropy = 5): ChunkRecord => ({
    seq, conn: 0, pos: seq * 32768, codec, raw: 32768, wire: codec === "stored" ? 32768 : 10000,
    entropy, compressUs: 1000, sendUs: 2000, decodeUs: 0, atNanos: 0,
  });
  it("folds consecutive chunks of one codec into a row", () => {
    const runs = chunkRuns([ck(1, "s2"), ck(2, "s2"), ck(3, "zstd"), ck(4, "stored", 7.95)]);
    expect(runs.map((r) => r.title)).toEqual(["Chunk #1–#2 dùng s2", "Chunk #3 dùng zstd", "Chunk #4 dùng stored"]);
    expect(runs[0].category).toBe("chunk");
    expect(runs[0].rows?.[0]).toEqual({ label: "Số chunk", value: "2" });
    expect(filterLog(buildLog([], [], [], [ck(1, "s2")]), "chunk").length).toBe(1);
  });
});
