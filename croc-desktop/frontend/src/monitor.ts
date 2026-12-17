// Accumulates monitor:snapshot events into the state the Monitor tab draws.
import type {
  ChunkRecord,
  ConnStats,
  Decision,
  Explanation,
  MonitorEvent,
  SecurityInfo,
  Stage,
  Technique,
} from "./api";

export const MAX_CHUNKS = 2000;
export const MAX_DECISIONS = 1000;
export const MAX_SERIES = 240; // 60 s at 250 ms

export interface CostPoint {
  t: number; // elapsed ms
  stored: number;
  costs: Record<string, number>;
  best: string;
}

export interface ConnPoint {
  t: number;
  bps: number[]; // per connection index
}

export interface MonitorState {
  active: boolean;
  final: boolean;
  side: string;
  elapsedMs: number;
  conns: ConnStats[];
  connSeries: ConnPoint[];
  chunks: ChunkRecord[];
  lastChunkSeq: number;
  missedChunks: number;
  decisions: Decision[];
  lastDecisionSeq: number;
  stages: Stage[];
  controller: Explanation | null;
  costSeries: CostPoint[];
  security: SecurityInfo | null;
  features: Record<string, boolean>;
  chunkSize: number;
  techniques: Technique | null;
}

export function emptyMonitor(): MonitorState {
  return {
    active: false,
    final: false,
    side: "",
    elapsedMs: 0,
    conns: [],
    connSeries: [],
    chunks: [],
    lastChunkSeq: 0,
    missedChunks: 0,
    decisions: [],
    lastDecisionSeq: 0,
    stages: [],
    controller: null,
    costSeries: [],
    security: null,
    features: {},
    chunkSize: 0,
    techniques: null,
  };
}

const tail = <T>(xs: T[], n: number) => (xs.length > n ? xs.slice(xs.length - n) : xs);

export function mergeSnapshot(prev: MonitorState, ev: MonitorEvent): MonitorState {
  // the poller restarts its clock for every transfer
  const base = ev.elapsedMs < prev.elapsedMs ? emptyMonitor() : prev;
  const chunksIn = ev.chunks ?? [];
  const fresh = chunksIn.filter((c) => c.seq > base.lastChunkSeq);
  let missed = base.missedChunks;
  if (fresh.length > 0) {
    const gap = fresh[0].seq - base.lastChunkSeq - 1;
    if (gap > 0) missed += gap;
  }
  const lastChunkSeq = fresh.length ? fresh[fresh.length - 1].seq : base.lastChunkSeq;

  // a merged entropy run keeps its seq while its count grows: replace it in place
  let kept = base.decisions;
  const decisionsIn: Decision[] = [];
  for (const d of ev.decisions ?? []) {
    if (d.seq > base.lastDecisionSeq) decisionsIn.push(d);
    else if (d.seq === base.lastDecisionSeq && d.kind === "entropy") {
      const last = kept[kept.length - 1];
      if (last && last.seq === d.seq) kept = [...kept.slice(0, -1), d];
    }
  }
  const lastDecisionSeq = decisionsIn.length
    ? decisionsIn[decisionsIn.length - 1].seq
    : base.lastDecisionSeq;

  const conns = ev.conns ?? [];
  let connSeries = base.connSeries;
  const dt = (ev.elapsedMs - base.elapsedMs) / 1000;
  if (base.conns.length > 0 && dt > 0) {
    const bps = conns.map((c) => {
      const before = base.conns.find((p) => p.index === c.index);
      return Math.max(0, c.bytes - (before?.bytes ?? 0)) / dt;
    });
    connSeries = tail([...connSeries, { t: ev.elapsedMs, bps }], MAX_SERIES);
  }

  let costSeries = base.costSeries;
  const ctl = ev.controller ?? null;
  if (ctl && ctl.link > 0) {
    const costs: Record<string, number> = {};
    for (const c of ctl.candidates ?? []) if (c.measured && c.cost > 0) costs[c.codec] = c.cost;
    costSeries = tail(
      [...costSeries, { t: ev.elapsedMs, stored: ctl.storedCost, costs, best: ctl.best }],
      MAX_SERIES
    );
  }

  return {
    active: !ev.final,
    final: ev.final,
    side: ev.side || base.side,
    elapsedMs: ev.elapsedMs,
    conns,
    connSeries,
    chunks: tail([...base.chunks, ...fresh], MAX_CHUNKS),
    lastChunkSeq,
    missedChunks: missed,
    decisions: tail([...kept, ...decisionsIn], MAX_DECISIONS),
    lastDecisionSeq,
    stages: ev.stages ?? base.stages,
    controller: ctl ?? base.controller,
    costSeries,
    security: ev.security ?? base.security,
    features: ev.features ?? base.features,
    chunkSize: ev.chunkSize || base.chunkSize,
    techniques: ev.techniques ?? base.techniques,
  };
}

export interface Histograms {
  entropy: number[]; // 16 bins of 0.5 bit over [0, 8]
  ratio: number[]; // 11 bins: wire/raw 0.0–0.1 … ≥ 1.0
  unmeasured: number;
}

export function histograms(chunks: ChunkRecord[]): Histograms {
  const entropy = new Array(16).fill(0);
  const ratio = new Array(11).fill(0);
  let unmeasured = 0;
  for (const c of chunks) {
    if (c.entropy < 0) unmeasured++;
    else entropy[Math.min(15, Math.floor(c.entropy * 2))]++;
    if (c.raw > 0) ratio[Math.min(10, Math.floor((c.wire / c.raw) * 10))]++;
  }
  return { entropy, ratio, unmeasured };
}

const rate = (bps = 0) =>
  bps >= 1e6
    ? `${(bps / 1e6).toFixed(2)} MB/s`
    : bps >= 1e3
      ? `${(bps / 1e3).toFixed(1)} KB/s`
      : `${bps.toFixed(0)} B/s`;

/** "zstd 0.410 µs/B · s2 0.620 µs/B", cheapest first */
export function formatCosts(costs: Record<string, number> = {}): string {
  return Object.entries(costs)
    .sort((a, b) => a[1] - b[1])
    .map(([k, v]) => `${k} ${(v * 1e6).toFixed(3)} µs/B`)
    .join(" · ");
}

/** one log line per decision, same wording as the Go log (monitor.go) */
export function formatDecision(d: Decision): string {
  switch (d.kind) {
    case "switch":
      return `[switch] #${d.chunk} ${d.from || "bắt đầu"} → ${d.to} · gửi thô ${((d.storedCost ?? 0) * 1e6).toFixed(3)} µs/B · ${formatCosts(d.costs)} · link ${rate(d.link)}`;
    case "start":
      return `[start] #${d.chunk} chưa có số đo link: chunk đầu dùng ${d.to}`;
    case "measure":
      return `[measure] #${d.chunk} đo lần đầu codec ${d.to}`;
    case "measure-result":
    case "refresh-result":
      return `[${d.kind}] #${d.chunk} ${d.to}: tỉ lệ nén ${(d.ratio ?? 0).toFixed(2)} · tốc độ nén ${((d.speed ?? 0) / 1e6).toFixed(0)} MB/s · ${formatCosts(d.costs)}`;
    case "probe":
      return `[probe] #${d.chunk} thử codec ${d.to} khi đang gửi thô (chu kỳ ×${d.probeMult ?? 1})`;
    case "probe-result":
      return `[probe-result] #${d.chunk} ${d.to}: ${d.gain ? "nén có lợi → quay lại nén" : "không có lợi → thử thưa dần"} · chu kỳ kế tiếp ×${d.probeMult ?? 1} · ${formatCosts(d.costs)}`;
    case "entropy":
      return `[entropy] #${d.chunk} ${d.count ?? 1} chunk gửi thô, không thử nén · entropy trung bình ${(d.entropy ?? 0).toFixed(3)} bit/B`;
    case "jump":
      return `[jump] #${d.chunk} ${d.to} tỉ lệ nén ${(d.oldRatio ?? 0).toFixed(2)} → ${(d.newRatio ?? 0).toFixed(2)}: dữ liệu đã đổi, đo lại các codec khác`;
    case "refresh":
      return `[refresh] #${d.chunk} đo lại codec ${d.to} (đang chọn ${d.from})`;
    case "link": {
      const change = d.prevLink ? ((d.link ?? 0) / d.prevLink - 1) * 100 : 0;
      return `[link] #${d.chunk} ước lượng ${rate(d.prevLink)} → ${rate(d.link)} (${change >= 0 ? "+" : ""}${change.toFixed(0)}%)`;
    }
    default:
      return `[${d.kind}] #${d.chunk}`;
  }
}
