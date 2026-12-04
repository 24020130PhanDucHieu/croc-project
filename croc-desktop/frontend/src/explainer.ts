// Model behind the "How it works" page: every parameter comes from the
// backend (code), every piece of evidence from bench/results (via
// benchdata/summary.json) or from the live monitor. Nothing is typed by hand.
import type { ControllerFacts, ProtocolFacts, RecordedBenchmarks } from "./api";
import type { MonitorState } from "./monitor";
import { finalSpeedups } from "./benchmark";

export interface Item {
  /** i18n key of the label */
  labelKey: string;
  value: string;
  source: "code" | "measured" | "live";
  /** file the value comes from */
  ref?: string;
}

export interface Section {
  id: string;
  /** i18n keys: exp.<id>.title / .what / .why */
  params: Item[];
  evidence: Item[];
  /** i18n key explaining why there is no numeric evidence */
  noteKey?: string;
  formula?: string;
  /** papers behind the technique */
  refs: string[];
  /** Monitor panel that shows it live */
  panel: string;
  active: boolean;
}

const x2 = (v: number) => `${v.toFixed(2)}×`;

export function buildSections(
  facts: ProtocolFacts,
  ctl: ControllerFacts,
  rec: RecordedBenchmarks | null,
  m: MonitorState
): Section[] {
  const c = ctl.config;
  const live = m.chunks.length > 0;
  const finals = rec ? finalSpeedups(rec.final) : [];
  const best = [...finals].sort((a, b) => b.speedup - a.speedup)[0];
  const incompressible = finals.filter((r) => r.kind === "random" || r.kind === "zip");
  const lit = (tech: string) =>
    (rec?.literature ?? [])
      .filter((r) => r.technique === tech)
      .sort((a, b) => b.speedup - a.speedup);
  const backoff = lit("backoff-entropy")[0];
  const zbest = lit("zstd-best")[0];
  const relay = rec?.relay ?? [];
  const relayRow = (mode: string) => relay.find((r) => r.mode === mode);
  const counted = (kind: string) => m.decisions.filter((d) => d.kind === kind).length;
  const code = (labelKey: string, value: string): Item => ({ labelKey, value, source: "code" });

  const sections: Section[] = [
    {
      id: "chunking",
      params: [
        code("exp.p.chunk", `${facts.chunkBytes / 1024} KiB`),
        code("exp.p.position", `${facts.positionBytes} B`),
        code("exp.p.header", `${facts.frameHeaderBytes} B`),
        code("exp.p.codecs", facts.codecs.join(", ")),
      ],
      evidence: live
        ? [{ labelKey: "exp.e.chunksSeen", value: String(m.lastChunkSeq), source: "live" }]
        : [],
      noteKey: live ? undefined : "exp.n.structural",
      formula: "frame = [codec 1 B][vị trí 8 B][≤ 32 KiB dữ liệu] → AES-256-GCM",
      refs: [],
      panel: "chunks",
      active: live,
    },
    {
      id: "security",
      params: [
        code("exp.p.pake", facts.pake),
        code("exp.p.kdf", facts.kdf),
        code("exp.p.keyConfirm", facts.keyConfirm),
        code("exp.p.cipher", `${facts.cipher} (${facts.keyBits} bit)`),
      ],
      evidence:
        live && m.security?.keyBits
          ? [
              {
                labelKey: "exp.e.keyLive",
                value: `${m.security.keyBits} bit · ${m.security.curve}`,
                source: "live",
              },
            ]
          : [],
      noteKey: "exp.n.security",
      refs: [],
      panel: "security",
      active: live,
    },
    {
      id: "relay",
      params: [code("exp.p.connections", `1 + ${facts.dataConnections}`)],
      evidence: ["buggy", "fixed"]
        .map((mode) => relayRow(mode))
        .filter((r): r is NonNullable<typeof r> => !!r)
        .map((r) => ({
          labelKey: `exp.e.relay.${r.mode}`,
          value: `${r.failures}/${r.runs}`,
          source: "measured" as const,
          ref: r.sources.join(", "),
        })),
      noteKey: relay.length ? undefined : "exp.n.noData",
      refs: [],
      panel: "conns",
      active: live,
    },
    {
      id: "controller",
      params: [
        code("exp.p.alpha", String(c.Alpha)),
        code("exp.p.maxLink", `${(c.MaxLinkRate / 1e9).toFixed(1)} GB/s`),
        code("exp.p.candidates", ctl.candidates.join(", ")),
      ],
      evidence: best
        ? [
            {
              labelKey: "exp.e.bestSpeedup",
              value: `${x2(best.speedup)} (${best.kind}, ${best.rateMbps} Mbps)`,
              source: "measured",
              ref: "bench/results/table.md",
            },
          ]
        : [],
      noteKey: best ? undefined : "exp.n.noData",
      formula: "chi phí(k) = 1/tốc độ_k + tỉ lệ_k / link   so với   chi phí(gửi thô) = 1/link",
      refs: ["ACE (Krintz & Sucu, 2006)"],
      panel: "controller",
      active: !!m.controller,
    },
    {
      id: "backoff",
      params: [
        code("exp.p.probeEvery", String(c.ProbeEvery)),
        code("exp.p.backoffMax", `×${c.ProbeBackoffMax}`),
        code("exp.p.entropySkip", `${c.EntropySkip} bit/B`),
      ],
      evidence: [
        ...(backoff
          ? [
              {
                labelKey: "exp.e.litBest",
                value: `${x2(backoff.speedup)} (${backoff.kind}, ${backoff.rateMbps} Mbps)`,
                source: "measured" as const,
                ref: `bench/results/${backoff.source}`,
              },
            ]
          : []),
        ...(live
          ? [
              {
                labelKey: "exp.e.liveCounts",
                value: `probe ${counted("probe")} · entropy ${counted("entropy")}`,
                source: "live" as const,
              },
            ]
          : []),
      ],
      noteKey: backoff ? undefined : "exp.n.noData",
      formula:
        "probe sau ProbeEvery × hệ số chunk gửi thô; hệ số ×2 sau mỗi probe vô ích (≤ trần), về 1 khi nén có lợi",
      refs: ["ACE (Krintz & Sucu, 2006)", "Dolev et al., 2016"],
      panel: "decisions",
      active: !!m.controller,
    },
    {
      id: "adaptivity",
      params: [
        code("exp.p.ratioJump", String(c.RatioJump)),
        code("exp.p.refreshEvery", String(c.RefreshEvery)),
        code("exp.p.alpha", String(c.Alpha)),
      ],
      evidence: live
        ? [
            {
              labelKey: "exp.e.liveCounts",
              value: `jump ${counted("jump")} · refresh ${counted("refresh")} · link ${counted("link")}`,
              source: "live",
            },
          ]
        : [],
      noteKey: live ? undefined : "exp.n.liveOnly",
      refs: [],
      panel: "decisions",
      active: !!m.controller,
    },
    {
      id: "zstdbest",
      params: [code("exp.p.features", facts.features.join(" + "))],
      evidence: zbest
        ? [
            {
              labelKey: "exp.e.litBest",
              value: `${x2(zbest.speedup)} (${zbest.kind}, ${zbest.rateMbps} Mbps)`,
              source: "measured",
              ref: `bench/results/${zbest.source}`,
            },
          ]
        : [],
      noteKey: zbest ? undefined : "exp.n.noData",
      refs: ["Peñaranda et al., MDPI Sensors 2024", "Dolev et al., 2016"],
      panel: "security",
      active: !!m.features["zstd-best (v2)"],
    },
    {
      id: "fallback",
      params: [code("exp.p.features", facts.features[0])],
      evidence: incompressible.length
        ? [
            {
              labelKey: "exp.e.noLoss",
              value: `${x2(Math.min(...incompressible.map((r) => r.speedup)))} – ${x2(
                Math.max(...incompressible.map((r) => r.speedup))
              )}`,
              source: "measured",
              ref: "bench/results/table.md",
            },
          ]
        : [],
      noteKey: incompressible.length ? undefined : "exp.n.noData",
      refs: [],
      panel: "security",
      active: live && !m.features["adaptive-chunk-compression"],
    },
  ];
  return sections;
}
