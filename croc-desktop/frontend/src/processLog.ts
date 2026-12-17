// Pure helpers behind the process log: turn analysis steps, repack steps and the
// controller's live decisions into one list of rows the UI can filter and expand.
import { ChunkRecord, Decision, ProcessStep, ProcessStepRow } from "./api";

export type LogCategory = "analyze" | "repack" | "codec" | "entropy" | "chunk";
export type LogLevel = "ok" | "warn" | "info";

export interface LogItem {
  id: string;
  category: LogCategory;
  level: LogLevel;
  title: string;
  detail?: string;
  rows?: ProcessStepRow[];
  /** short right-hand label, e.g. "#128" */
  meta?: string;
}

export const LOG_FILTERS: ("all" | LogCategory)[] = ["all", "analyze", "repack", "codec", "entropy", "chunk"];
export const MAX_CHUNK_RUNS = 120;
export const MAX_LOG_ITEMS = 300;

const NS_PER_MB = 1e9; // cost is seconds per raw byte; show milliseconds per MB

const costMs = (c: number) => `${(c * NS_PER_MB).toFixed(0)} ms/MB`;
const rate = (bps = 0) => (bps > 0 ? `${(bps / 1e6).toFixed(1)} MB/s` : "chưa biết");

export function stepToItem(s: ProcessStep, id: string): LogItem {
  return {
    id,
    category: s.phase === "analyze" ? "analyze" : "repack",
    level: s.level ?? "info",
    title: s.title,
    detail: s.detail,
    rows: s.rows,
  };
}

/** the cost table behind a decision: sending raw and every measured codec, cheapest marked */
export function costRows(d: Decision): ProcessStepRow[] {
  const entries: [string, number][] = Object.entries(d.costs ?? {});
  if (d.storedCost) entries.push(["gửi thô", d.storedCost]);
  entries.sort((a, b) => a[1] - b[1]);
  return entries.map(([k, v], i) => ({ label: k, value: costMs(v), best: i === 0 }));
}

export function decisionToItem(d: Decision): LogItem {
  const meta = `#${d.chunk}`;
  const id = `d${d.seq}`;
  const base = { id, meta };
  switch (d.kind) {
    case "switch":
      return {
        ...base,
        category: "codec",
        level: "ok",
        title: `Chọn ${d.to} cho các chunk tiếp theo`,
        detail: `${d.from || "bắt đầu"} → ${d.to} · link ${rate(d.link)} · chi phí thấp nhất theo bảng`,
        rows: costRows(d),
      };
    case "start":
      return { ...base, category: "codec", level: "info", title: `Chunk đầu tiên dùng ${d.to}`, detail: "Chưa có số đo tốc độ link, nên chọn S2: nhanh và hầu như luôn có lợi. Link được đo từ chunk này." };
    case "measure":
      return { ...base, category: "codec", level: "info", title: `Đo lần đầu codec ${d.to}`, detail: "Dùng một chunk để biết tốc độ và tỉ lệ nén thật của codec này. Mở ra để xem các codec đã có số đo.", rows: costRows(d) };
    case "measure-result":
    case "refresh-result": {
      const refresh = d.kind === "refresh-result";
      return {
        ...base,
        category: "codec",
        level: "ok",
        title: `${refresh ? "Số đo mới" : "Kết quả đo"} của ${d.to}`,
        detail: `Một chunk mẫu: tỉ lệ nén ${((d.ratio ?? 0) * 100).toFixed(0)}%, tốc độ nén ${((d.speed ?? 0) / 1e6).toFixed(0)} MB/s. Mở ra để xem bảng chi phí sau cập nhật.`,
        rows: costRows(d),
      };
    }
    case "probe":
      return { ...base, category: "codec", level: "info", title: `Thử nén bằng ${d.to} khi đang gửi thô`, detail: `Chu kỳ thử ×${d.probeMult ?? 1}. Mở ra để xem bảng chi phí lúc thử.`, rows: costRows(d) };
    case "probe-result":
      return {
        ...base,
        category: "codec",
        level: d.gain ? "ok" : "warn",
        title: d.gain ? `${d.to}: nén có lợi, quay lại nén` : `${d.to}: không có lợi, thử thưa dần`,
        detail: `Chu kỳ thử kế tiếp ×${d.probeMult ?? 1}`,
        rows: costRows(d),
      };
    case "entropy":
      return {
        ...base,
        category: "entropy",
        level: "info",
        title: `${d.count ?? 1} chunk gửi thô, không thử nén`,
        detail: `Entropy trung bình ${(d.entropy ?? 0).toFixed(2)} bit/byte, từ 7,9 trở lên là dữ liệu đã nén hoặc ngẫu nhiên.`,
      };
    case "jump":
      return {
        ...base,
        category: "codec",
        level: "warn",
        title: "Dữ liệu đổi tính chất: đo lại các codec",
        detail: `${d.to}: tỉ lệ nén ${((d.oldRatio ?? 0) * 100).toFixed(0)}% → ${((d.newRatio ?? 0) * 100).toFixed(0)}%`,
        rows: costRows(d),
      };
    case "refresh":
      return { ...base, category: "codec", level: "info", title: `Làm mới số đo codec ${d.to}`, detail: `Đang dùng ${d.from}; đo lại để số liệu không cũ. Mở ra để xem bảng chi phí lúc làm mới.`, rows: costRows(d) };
    case "link": {
      const change = d.prevLink ? ((d.link ?? 0) / d.prevLink - 1) * 100 : 0;
      return {
        ...base,
        category: "codec",
        level: "info",
        title: "Tốc độ link đổi",
        detail: `${rate(d.prevLink)} → ${rate(d.link)} (${change >= 0 ? "+" : ""}${change.toFixed(0)}%)`,
      };
    }
    default:
      return { ...base, category: "codec", level: "info", title: d.kind };
  }
}

const kb = (n: number) => (n >= 1048576 ? `${(n / 1048576).toFixed(2)} MB` : `${(n / 1024).toFixed(1)} KB`);

/**
 * Consecutive chunks that used the same codec, folded into one row each: the
 * per-chunk evidence (which chunk used which codec, its entropy, sizes, timings).
 */
export function chunkRuns(chunks: ChunkRecord[] = []): LogItem[] {
  const sorted = [...chunks].sort((a, b) => a.seq - b.seq);
  const runs: ChunkRecord[][] = [];
  for (const c of sorted) {
    const last = runs[runs.length - 1];
    if (last && last[0].codec === c.codec) last.push(c);
    else runs.push([c]);
  }
  return runs.slice(-MAX_CHUNK_RUNS).map((run) => {
    const first = run[0];
    const end = run[run.length - 1];
    const raw = run.reduce((s, c) => s + c.raw, 0);
    const wire = run.reduce((s, c) => s + c.wire, 0);
    const measured = run.filter((c) => c.entropy >= 0);
    const avg = (f: (c: ChunkRecord) => number, list = run) => (list.length ? list.reduce((s, c) => s + f(c), 0) / list.length : 0);
    const stored = first.codec === "stored";
    const rows: ProcessStepRow[] = [
      { label: "Số chunk", value: String(run.length) },
      { label: "Dữ liệu gốc", value: kb(raw) },
      { label: "Sau khi nén", value: `${kb(wire)} (${raw > 0 ? ((wire / raw) * 100).toFixed(0) : "0"}%)` },
      { label: "Entropy trung bình", value: measured.length ? `${avg((c) => c.entropy, measured).toFixed(2)} bit/byte` : "không đo" },
      { label: "Thời gian nén / chunk", value: `${(avg((c) => c.compressUs) / 1000).toFixed(2)} ms` },
      { label: "Thời gian gửi / chunk", value: `${(avg((c) => c.sendUs) / 1000).toFixed(2)} ms` },
    ];
    return {
      id: `c${first.seq}`,
      category: "chunk" as const,
      level: stored ? ("info" as const) : ("ok" as const),
      title: `Chunk #${first.seq}${run.length > 1 ? `–#${end.seq}` : ""} dùng ${first.codec}`,
      detail: `${run.length} chunk · ${kb(raw)} → ${kb(wire)}`,
      rows,
      meta: `#${first.seq}`,
    };
  });
}

/** analysis steps, then pipeline steps, then live decisions, capped to the newest MAX_LOG_ITEMS */
export function buildLog(
  analysis: ProcessStep[] = [],
  live: ProcessStep[] = [],
  decisions: Decision[] = [],
  chunks: ChunkRecord[] = []
): LogItem[] {
  const items: LogItem[] = [
    ...analysis.map((s, i) => stepToItem(s, `a${i}`)),
    ...live.map((s, i) => stepToItem(s, `p${i}`)),
    ...decisions.map(decisionToItem),
    ...chunkRuns(chunks),
  ];
  return items.length > MAX_LOG_ITEMS ? items.slice(items.length - MAX_LOG_ITEMS) : items;
}

export function filterLog(items: LogItem[], filter: "all" | LogCategory): LogItem[] {
  return filter === "all" ? items : items.filter((i) => i.category === filter);
}
