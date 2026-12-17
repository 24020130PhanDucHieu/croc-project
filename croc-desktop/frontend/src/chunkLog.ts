import * as AppBindings from "../bindings/croc-desktop/app";
import type { ChunkLogPageResult, DecisionLogPageResult } from "../bindings/croc-desktop/models";

export const CHUNK_PAGE_SIZE = 100;
export const DECISION_PAGE_SIZE = 50;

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

// Preview/e2e hook: lets the browser-only preview serve pages without a backend.
type Mock = {
  chunkPage?: (offset: number, limit: number, codec: string) => ChunkLogPageResult;
  decisionPage?: (offset: number, limit: number, kind: string) => DecisionLogPageResult;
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
