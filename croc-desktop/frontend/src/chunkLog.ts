import * as AppBindings from "../bindings/croc-desktop/app";
import type { ChunkLogPageResult, ChunkLogRow, DecisionLogPageResult } from "../bindings/croc-desktop/models";
import type { Decision } from "./api";

export const CHUNK_PAGE_SIZE = 100;
export const DECISION_PAGE_SIZE = 50;
export const TERMINAL_PAGE_SIZE = 200;

/** chunk-log row plus the fields the controller log adds (decision in force, why it was measured) */
export type ChunkRow = ChunkLogRow & { decisionSeq?: number; tag?: string };

export interface TerminalLine {
  seq: number;
  atMs: number;
  kind: string;
  chunk: number;
  text: string;
}
export interface TerminalPage {
  total: number;
  filtered: number;
  offset: number;
  lines: TerminalLine[];
  dropped: number;
  truncated: boolean;
  active: boolean;
}
export interface DecisionLookup {
  found: boolean;
  decision?: Decision;
}

/** Elapsed time as HH:MM:SS.mmm, the same shape as the exported .log file (atMs = ms since the transfer began) */
export function fmtClock(atMs: number): string {
  const t = Math.max(0, Math.trunc(atMs));
  const p = (n: number, w = 2) => String(n).padStart(w, "0");
  return `${p(Math.floor(t / 3600000))}:${p(Math.floor(t / 60000) % 60)}:${p(Math.floor(t / 1000) % 60)}.${p(t % 1000, 3)}`;
}

/** wire/raw as a whole percent ("100%" = no gain) */
export function ratioPct(raw: number, wire: number): string {
  return raw > 0 ? `${Math.round((wire / raw) * 100)}%` : "-";
}

/** microseconds as "850 µs", "12.4 ms" or "1.20 s" */
export function fmtMicros(us: number): string {
  if (!Number.isFinite(us) || us <= 0) return "0 µs";
  if (us < 1000) return `${Math.round(us)} µs`;
  if (us < 1e6) return `${(us / 1000).toFixed(us < 10000 ? 2 : 1)} ms`;
  return `${(us / 1e6).toFixed(2)} s`;
}

const KIND_COLORS: Record<string, string> = {
  start: "#9ca3af",
  switch: "#60a5fa",
  measure: "#fbbf24",
  "measure-result": "#fcd34d",
  probe: "#fb923c",
  "probe-result": "#fdba74",
  refresh: "#2dd4bf",
  "refresh-result": "#5eead4",
  link: "#4ade80",
  entropy: "#c4b5fd",
  jump: "#fca5a5",
};
/** terminal text colour for a decision kind (all readable on the graphite background) */
export function kindColor(kind: string): string {
  return KIND_COLORS[kind] ?? "#d1d5db";
}

const TAG_KEYS: Record<string, string> = { measure: "clog.tag.measure", probe: "clog.tag.probe", refresh: "clog.tag.refresh", entropy: "clog.tag.entropy" };
/** i18n key of a chunk tag, or "" when untagged/unknown */
export function tagKey(tag?: string): string {
  return (tag && TAG_KEYS[tag]) || "";
}

export const CHUNK_CODECS = ["s2", "zstd", "huffman", "zstd-best", "stored"];
export const DECISION_KINDS = [
  "start",
  "switch",
  "measure",
  "measure-result",
  "probe",
  "probe-result",
  "entropy",
  "jump",
  "refresh",
  "refresh-result",
  "link",
];

/** Number of pages needed for `n` rows (at least one, so an empty log still has page 1). */
export function pageCount(n: number, size: number): number {
  return Math.max(1, Math.ceil(n / Math.max(1, size)));
}

/** Clamps a 0-based page index into [0, pages-1]. */
export function clampPage(page: number, pages: number): number {
  if (!Number.isFinite(page)) return 0;
  return Math.min(Math.max(0, Math.trunc(page)), Math.max(0, pages - 1));
}

/** The page to show once a result's filtered count is known: the last page
 *  while following, otherwise the requested page clamped into range. */
export function resolvePage(page: number, filtered: number, size: number, follow: boolean): number {
  const pages = pageCount(filtered, size);
  return follow ? pages - 1 : clampPage(page, pages);
}

// Preview/e2e hook: lets the browser-only preview serve pages without a backend.
type Mock = {
  chunkPage?: (offset: number, limit: number, codec: string) => ChunkLogPageResult;
  decisionPage?: (offset: number, limit: number, kind: string) => DecisionLogPageResult;
  decisionBySeq?: (seq: number) => DecisionLookup;
  terminalPage?: (offset: number, limit: number, kind: string, query: string) => TerminalPage;
};
const mock = (): Mock | undefined =>
  typeof window === "undefined" ? undefined : (window as unknown as { __crocLogMock?: Mock }).__crocLogMock;

export async function fetchChunkPage(offset: number, limit: number, codec: string): Promise<ChunkLogPageResult> {
  const m = mock()?.chunkPage;
  return m ? m(offset, limit, codec) : AppBindings.ChunkLogPage(offset, limit, codec);
}

export async function fetchDecisionPage(
  offset: number,
  limit: number,
  kind: string
): Promise<DecisionLogPageResult> {
  const m = mock()?.decisionPage;
  return m ? m(offset, limit, kind) : AppBindings.DecisionLogPage(offset, limit, kind);
}

export const exportChunkLog = (): Promise<string> => AppBindings.ExportChunkLog();

export async function fetchDecisionBySeq(seq: number): Promise<DecisionLookup> {
  const m = mock()?.decisionBySeq;
  if (m) return m(seq);
  const r = await AppBindings.DecisionBySeq(seq);
  return { found: Boolean(r.found), decision: r.decision as unknown as Decision };
}

export async function fetchTerminalPage(offset: number, limit: number, kind: string, query: string): Promise<TerminalPage> {
  const m = mock()?.terminalPage;
  if (m) return m(offset, limit, kind, query);
  return (await AppBindings.DecisionTerminalPage(offset, limit, kind, query)) as unknown as TerminalPage;
}

export const exportDecisionLog = (): Promise<string> => AppBindings.ExportDecisionLog();
