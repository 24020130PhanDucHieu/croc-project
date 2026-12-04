import { describe, expect, it } from "vitest";
import { emptyMonitor, formatDecision, histograms, mergeSnapshot } from "./monitor";
import type { ChunkRecord, MonitorEvent } from "./api";

const chunk = (
  seq: number,
  codec = "zstd",
  entropy = 4.5,
  raw = 1000,
  wire = 400
): ChunkRecord => ({
  seq,
  conn: seq % 4,
  pos: seq * 1000,
  codec,
  raw,
  wire,
  entropy,
  compressUs: 10,
  sendUs: 20,
  decodeUs: 0,
  atNanos: seq * 1e6,
});

const ev = (
  elapsedMs: number,
  chunks: ChunkRecord[],
  extra: Partial<MonitorEvent> = {}
): MonitorEvent => ({
  side: "send",
  conns: [
    { index: 0, bytes: elapsedMs * 1000, chunks: chunks.length, sendNanos: 0, lastNanos: 0 },
    { index: 1, bytes: elapsedMs * 500, chunks: 0, sendNanos: 0, lastNanos: 0 },
  ],
  chunks,
  lastChunkSeq: chunks.length ? chunks[chunks.length - 1].seq : 0,
  droppedChunks: 0,
  stages: [],
  decisions: [],
  droppedDecisions: 0,
  security: {
    pake: "",
    curve: "p256",
    kdf: "",
    keyConfirm: "",
    cipher: "AES-256-GCM",
    keyBits: 256,
    hash: "xxhash",
  },
  features: {},
  chunkSize: 32768,
  elapsedMs,
  final: false,
  ...extra,
});

describe("mergeSnapshot", () => {
  it("appends new chunks once and ignores duplicates", () => {
    let s = mergeSnapshot(emptyMonitor(), ev(250, [chunk(1), chunk(2)]));
    s = mergeSnapshot(s, ev(500, [chunk(2), chunk(3)]));
    expect(s.chunks.map((c) => c.seq)).toEqual([1, 2, 3]);
    expect(s.missedChunks).toBe(0);
  });
  it("counts chunks that were never seen as missed", () => {
    let s = mergeSnapshot(emptyMonitor(), ev(250, [chunk(1)]));
    s = mergeSnapshot(s, ev(500, [chunk(10), chunk(11)]));
    expect(s.missedChunks).toBe(8);
  });
  it("tolerates null slices from Go", () => {
    const s = mergeSnapshot(emptyMonitor(), {
      ...ev(250, []),
      chunks: null as never,
      decisions: null as never,
      stages: null as never,
    });
    expect(s.chunks).toEqual([]);
    expect(s.active).toBe(true);
  });
  it("derives per-connection rates from byte deltas", () => {
    let s = mergeSnapshot(emptyMonitor(), ev(1000, []));
    s = mergeSnapshot(s, ev(2000, []));
    const last = s.connSeries[s.connSeries.length - 1];
    expect(last.bps[0]).toBeCloseTo(1e6); // +1 000 000 bytes in 1 s
    expect(last.bps[1]).toBeCloseTo(5e5);
  });
  it("records the controller cost series and resets on a new transfer", () => {
    const controller = {
      seq: 1,
      link: 1.25e6,
      storedCost: 8e-7,
      candidates: [
        { codec: "zstd", ratio: 0.3, speed: 3e8, cost: 4e-7, measured: true },
        { codec: "s2", ratio: 0.5, speed: 1e9, cost: 0, measured: false },
      ],
      best: "zstd",
      probeMult: 1,
      storedRun: 0,
      config: {} as never,
    };
    let s = mergeSnapshot(emptyMonitor(), ev(250, [chunk(1)], { controller }));
    expect(s.costSeries).toHaveLength(1);
    expect(s.costSeries[0].costs).toEqual({ zstd: 4e-7 });
    s = mergeSnapshot(s, ev(100, [chunk(1)])); // elapsed went backwards: new transfer
    expect(s.chunks.map((c) => c.seq)).toEqual([1]);
    expect(s.costSeries).toHaveLength(0);
  });
  it("caps the chunk list", () => {
    const many = Array.from({ length: 2500 }, (_, i) => chunk(i + 1));
    const s = mergeSnapshot(emptyMonitor(), ev(250, many));
    expect(s.chunks).toHaveLength(2000);
    expect(s.chunks[0].seq).toBe(501);
  });
});

describe("merged entropy event", () => {
  it("is replaced in place when its count grows", () => {
    const e = (count: number): MonitorEvent =>
      ev(250, [], { decisions: [{ seq: 5, chunk: 33, kind: "entropy", count, entropy: 7.99 }] });
    let s = mergeSnapshot(emptyMonitor(), e(3));
    s = mergeSnapshot(s, { ...e(100), elapsedMs: 500 });
    expect(s.decisions).toHaveLength(1);
    expect(s.decisions[0].count).toBe(100);
  });
});

describe("histograms", () => {
  it("bins entropy and wire/raw ratio, counting unmeasured entropy apart", () => {
    const h = histograms([
      chunk(1, "zstd", 0.2),
      chunk(2, "stored", 7.99, 1000, 1000),
      chunk(3, "none", -1),
    ]);
    expect(h.entropy[0]).toBe(1);
    expect(h.entropy[15]).toBe(1);
    expect(h.unmeasured).toBe(1);
    expect(h.ratio[4]).toBe(2); // 0.4
    expect(h.ratio[10]).toBe(1); // 1.0
  });
});

describe("formatDecision", () => {
  it("explains a switch with every cost", () => {
    const line = formatDecision({
      seq: 1,
      chunk: 212,
      kind: "switch",
      from: "stored",
      to: "zstd",
      costs: { zstd: 4.1e-7, s2: 6.2e-7 },
      storedCost: 8e-7,
      link: 1.25e6,
    });
    expect(line).toMatch(/^\[switch\] #212 stored → zstd/);
    expect(line).toContain("zstd 0.410 µs/B");
    expect(line).toContain("s2 0.620 µs/B");
  });
  it("summarises merged entropy skips", () => {
    expect(
      formatDecision({ seq: 2, chunk: 600, kind: "entropy", count: 72, entropy: 7.991 })
    ).toContain("72 chunk");
  });
});
