import { describe, expect, it } from "vitest";
import { buildSections } from "./explainer";
import { emptyMonitor } from "./monitor";
import summary from "../../benchdata/summary.json";
import type { ControllerFacts, ProtocolFacts, RecordedBenchmarks } from "./api";

const facts: ProtocolFacts = {
  chunkBytes: 32768,
  positionBytes: 8,
  frameHeaderBytes: 1,
  dataConnections: 4,
  pake: "PAKE",
  kdf: "HKDF-SHA256 over the PAKE transcript",
  keyConfirm: "HMAC-SHA256",
  cipher: "AES-256-GCM",
  keyBits: 256,
  codecs: ["stored", "s2", "huffman", "zstd", "zstd-best"],
  features: ["adaptive-chunk-compression-v1", "adaptive-chunk-compression-v2"],
  maxLinkRate: 2e9,
};
const ctl: ControllerFacts = {
  candidates: ["s2", "zstd", "huffman", "zstd-best"],
  config: {
    Candidates: [2, 3, 1],
    ProbeEvery: 8,
    RefreshEvery: 64,
    RatioJump: 0.3,
    Alpha: 0.2,
    MaxLinkRate: 2e9,
    EntropySkip: 7.9,
    ProbeBackoffMax: 8,
    Pipeline: false,
  },
};

describe("buildSections", () => {
  const sections = buildSections(facts, ctl, summary as RecordedBenchmarks, emptyMonitor());

  it("covers every technique", () => {
    expect(sections.map((s) => s.id)).toEqual([
      "chunking",
      "security",
      "relay",
      "controller",
      "backoff",
      "adaptivity",
      "zstdbest",
      "fallback",
    ]);
  });

  it("takes every parameter from the backend and backs every section with evidence or a note", () => {
    for (const s of sections) {
      expect(s.params.length, s.id).toBeGreaterThan(0);
      expect(
        s.params.every((p) => p.source === "code"),
        s.id
      ).toBe(true);
      expect(s.evidence.length > 0 || !!s.noteKey, s.id).toBe(true);
    }
  });

  it("uses the measured numbers, not typed ones", () => {
    const relay = sections.find((s) => s.id === "relay")!;
    expect(relay.evidence.map((e) => e.value).join(" ")).toContain("22/200");
    const ctlSec = sections.find((s) => s.id === "controller")!;
    expect(ctlSec.evidence[0].value).toContain("3.76×");
    const p = sections.find((s) => s.id === "backoff")!.params.map((x) => x.value);
    expect(p).toContain("7.9 bit/B");
  });

  it("marks sections active from a live monitor", () => {
    const m = { ...emptyMonitor(), active: true, chunks: [{} as never], controller: {} as never };
    const live = buildSections(facts, ctl, summary as RecordedBenchmarks, m);
    expect(live.find((s) => s.id === "controller")!.active).toBe(true);
    expect(sections.find((s) => s.id === "controller")!.active).toBe(false);
  });
});
