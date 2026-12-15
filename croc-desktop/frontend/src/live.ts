// Pure helpers behind the live lab shown in the Send and Receive tabs.
import type { ChunkRecord, Technique } from "./api";

export function etaSeconds(done: number, total: number, rate: number): number | null {
  if (!(rate > 0) || !(total > 0) || done >= total) return null;
  return (total - done) / rate;
}

export function formatEta(sec: number | null): string {
  if (sec === null || !isFinite(sec)) return "—";
  if (sec >= 3600) return `hơn ${Math.floor(sec / 3600)} giờ`;
  if (sec >= 60) return `${Math.floor(sec / 60)} phút ${Math.round(sec % 60)} giây`;
  return `${Math.round(sec)} giây`;
}

/** newest chunks first, optionally one codec only, at most `limit` rows */
export function visibleChunks(chunks: ChunkRecord[], codec: string, limit: number): ChunkRecord[] {
  const out: ChunkRecord[] = [];
  for (let i = chunks.length - 1; i >= 0 && out.length < limit; i--) {
    if (!codec || chunks[i].codec === codec) out.push(chunks[i]);
  }
  return out;
}

export const TECHNIQUE_KEYS: (keyof Technique)[] = [
  "adaptive",
  "entropySkip",
  "backoff",
  "zstdBest",
  "pipeline",
];

export function techniqueChips(t: Technique): { key: keyof Technique; on: boolean }[] {
  return TECHNIQUE_KEYS.map((key) => ({ key, on: Boolean(t[key]) }));
}
