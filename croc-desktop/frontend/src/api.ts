// Typed wrappers around the Wails-bound Go backend and runtime events.
// Falls back gracefully in a plain browser (no Wails bridge), so the UI can
// be rendered standalone for design review.

import * as AppBindings from "../bindings/croc-desktop/app";
import { Events, Clipboard } from "@wailsio/runtime";

type WailsApp = {
  PickFiles(): Promise<string[]>;
  PickDirectory(): Promise<string>;
  PathsIsDir(paths: string[]): Promise<string[]>;
  GetDefaultDownloadDir(): Promise<string>;
  StartSend(paths: string[]): Promise<string>;
  StartSendText(text: string): Promise<string>;
  StartReceive(code: string, outDir: string): Promise<void>;
  NormalizeCode(input: string): Promise<string>;
  CancelTransfer(): Promise<void>;
  RespondAccept(accept: boolean): Promise<void>;
  RespondOverwrite(overwrite: boolean): Promise<void>;
  GetQrPng(text: string): Promise<string>;
  GetFileDataURL(path: string): Promise<string>;
  GetHistory(): Promise<HistoryItem[]>;
  ClearHistory(): Promise<void>;
  GetLogs(): Promise<LogEntry[]>;
  ClearLogs(): Promise<void>;
  IsTransferRunning(): Promise<boolean>;
  DecodeCodeFromFile(path: string): Promise<string>;
  DecodeCodeFromBase64(b64: string): Promise<string>;
  PickImage(): Promise<string>;
  GetSettings(): Promise<Settings>;
  SaveSettings(s: Settings): Promise<void>;
  GetAppInfo(): Promise<AppInfo>;
  StartRelay(ports: string[], password: string): Promise<void>;
  StopRelay(): Promise<void>;
  GetRelayState(): Promise<RelayState>;
  RunSpeedTest(): Promise<SpeedTestResult>;
  OpenFolder(path: string): Promise<void>;
  RunQuickBenchmark(kind: string, rateMbps: number, sizeMB: number): Promise<void>;
  CancelBenchmark(): Promise<void>;
  GetRecordedBenchmarks(): Promise<RecordedBenchmarks>;
  GetScenarios(): Promise<ScenarioCatalog>;
  RunScenario(linkID: string, kind: string, sizeMB: number, variantIDs: string[]): Promise<void>;
  StartSendWith(paths: string[], tech: Technique): Promise<string>;
  GetTechniquePresets(): Promise<TechniquePreset[]>;
  AnalyzeForTechnique(paths: string[]): Promise<TechniqueAdvice>;
  GetLastTechnique(): Promise<Technique>;
  RunCompare(
    paths: string[],
    kind: string,
    rateMbps: number,
    sizeMB: number,
    presetIds: string[]
  ): Promise<void>;
  GetLanAddresses(): Promise<string[]>;
  ListRuns(): Promise<RunRecord[]>;
  GetRun(id: string): Promise<RunRecord>;
  DeleteRun(id: string): Promise<void>;
  ClearRuns(): Promise<void>;
  SetRunNote(id: string, note: string): Promise<void>;
  ExportRunsCSV(ids: string[]): Promise<string>;
  ExportRunsJSON(ids: string[]): Promise<string>;
  ExportRunsReport(ids: string[]): Promise<string>;
  OpenExportFolder(): Promise<void>;
  GetMonitorReport(): Promise<MonitorReport | null>;
  ExportMonitorReport(): Promise<string>;
  ExportLogs(): Promise<string>;
  GetControllerConfig(): Promise<ControllerFacts>;
  GetProtocolFacts(): Promise<ProtocolFacts>;
};

// Preview stubs keep the UI renderable for design review when no backend is
// present (plain browser). Live bindings are preferred when the Wails bridge
// is available.
const previewStub: Partial<WailsApp> = {
  GetSettings: () =>
    Promise.resolve({
      relayAddress: "croc.schollz.com",
      relayAddress6: "croc6.schollz.com",
      relayPassword: "pass123",
      curve: "p256",
      hashAlgorithm: "xxhash",
      onlyLocal: false,
      disableLocal: false,
      noCompress: false,
      overwrite: false,
      forceResend: true,
      downloadDir: "",
      socks5: "",
      httpProxy: "",
      zipFolder: false,
      exclude: "",
      throttleUpload: "",
      ip: "",
      theme: "system",
      language: "vi",
      savedCodes: [],
    }),
  GetAppInfo: () =>
    Promise.resolve({
      version: "0.2.0",
      crocVersion: "preview",
      defaultRelay: "croc.schollz.com",
      defaultRelay6: "croc6.schollz.com",
    }),
  GetDefaultDownloadDir: () => Promise.resolve(""),
  GetRelayState: () => Promise.resolve({ running: false }),
  RunSpeedTest: () =>
    Promise.resolve({
      relay: "preview",
      rttMs: [30, 31, 29, 32, 30],
      rttMedianMs: 30,
      mbps: 42.5,
      bytes: 4194304,
      durationMs: 790,
    }),
  OpenFolder: () => Promise.resolve(),
  // the same file the Go backend embeds, so the preview shows real numbers
  GetRecordedBenchmarks: () =>
    import("../../benchdata/summary.json").then((m) => m.default as RecordedBenchmarks),
};

// Design review only: with ?preview=1 in a plain browser, starting a
// transfer succeeds so the in-transfer UI can be driven by synthetic events.
// Never active in the app, where the URL carries no such flag.
if (typeof window !== "undefined" && new URLSearchParams(window.location.search).has("preview")) {
  previewStub.StartSend = () => Promise.resolve("7-preview-code-demo");
  previewStub.StartSendText = () => Promise.resolve("7-preview-code-demo");
  previewStub.StartReceive = () => Promise.resolve();
  previewStub.CancelTransfer = () => Promise.resolve();
  previewStub.GetQrPng = () => Promise.resolve("");
  previewStub.GetProtocolFacts = () =>
    Promise.resolve({
      chunkBytes: 32768,
      positionBytes: 8,
      frameHeaderBytes: 1,
      dataConnections: 4,
      pake: "PAKE (password-authenticated key exchange)",
      kdf: "HKDF-SHA256 over the PAKE transcript",
      keyConfirm: "HMAC-SHA256",
      cipher: "AES-256-GCM",
      keyBits: 256,
      codecs: ["stored", "s2", "huffman", "zstd", "zstd-best"],
      features: ["adaptive-chunk-compression-v1", "adaptive-chunk-compression-v2"],
      maxLinkRate: 2e9,
    });
  previewStub.GetControllerConfig = () =>
    Promise.resolve({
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
    });
  previewStub.PathsIsDir = () => Promise.resolve([]);
  // two demo files, so the Send tab can show the automatic technique choice
  previewStub.PickFiles = () => Promise.resolve(["D:/demo/server.log", "D:/demo/video.mp4"]);
  previewStub.GetLanAddresses = () => Promise.resolve(["192.168.1.20"]);
  previewStub.RunCompare = () => Promise.resolve();
  previewStub.RunScenario = () => Promise.resolve();
  previewStub.GetScenarios = () =>
    Promise.resolve({
      links: [
        { id: "lan", name: "LAN", desc: "", rateMbps: 0, rttMs: 0 },
        { id: "10m", name: "10 Mbps", desc: "", rateMbps: 10, rttMs: 0 },
        { id: "wan-vn", name: "20 Mbps, RTT 40 ms", desc: "", rateMbps: 20, rttMs: 40 },
      ],
      variants: [
        { id: "legacy", name: "croc", desc: "", bundle: false },
        { id: "adapt-v2", name: "Croc-Adapt v2", desc: "", bundle: false },
        { id: "adapt-v2-bundle", name: "Croc-Adapt v2 + bundle", desc: "", bundle: true },
      ],
      kinds: ["text", "random", "manyfiles"],
    });
  {
    const T = (adaptive: boolean) => ({
      adaptive,
      entropySkip: adaptive,
      backoff: adaptive,
      zstdBest: adaptive,
      pipeline: false,
    });
    const mk = (
      id: string,
      min: number,
      name: string,
      file: string,
      ms: number,
      wire: number,
      mix?: Record<string, number>,
      over: Partial<RunRecord> = {}
    ): RunRecord => ({
      id,
      startedAt: new Date(Date.now() - min * 60000).toISOString(),
      source: "truyền",
      side: "send",
      fileName: file,
      sizeBytes: 52.4e6,
      technique: T(name !== "croc gốc"),
      techniqueName: name,
      durationMs: ms,
      mbps: ((52.4e6 / ms) * 1000) / 1e6,
      rawBytes: 52.4e6,
      wireBytes: wire,
      savedPct: (1 - wire / 52.4e6) * 100,
      codecMix: mix ?? null,
      chunks: 1600,
      hashOk: true,
      status: "completed",
      ...over,
    });
    const demo: RunRecord[] = [
      mk("r6", 3, "Tối ưu (mặc định)", "test-log-50mb.log", 24500, 16.5e6, {
        s2: 28e6,
        zstd: 12e6,
        "zstd-best": 9e6,
        huffman: 3.4e6,
      }),
      mk("r5", 9, "croc gốc", "test-log-50mb.log", 41600, 34e6),
      mk("r4", 15, "Tối ưu (mặc định)", "test-log-50mb.log", 25800, 16.9e6, {
        s2: 30e6,
        zstd: 13e6,
        "zstd-best": 9.4e6,
      }),
      mk("r3", 24, "croc gốc", "test-log-50mb.log", 40100, 34e6),
      mk(
        "r2",
        31,
        "Tối ưu (mặc định)",
        "test-xen-ke-48mb.bin",
        33000,
        31e6,
        { s2: 14e6, stored: 25e6, zstd: 13e6 },
        { sizeBytes: 50.3e6 }
      ),
      mk(
        "r1",
        44,
        "Tối ưu (mặc định)",
        "test-800mb.zip",
        600000,
        839e6,
        { stored: 839e6 },
        { sizeBytes: 839e6, status: "cancelled", durationMs: 0, mbps: 0, wireBytes: 0, savedPct: 0 }
      ),
    ];
    previewStub.ListRuns = () => Promise.resolve(demo.map((r) => ({ ...r })));
    previewStub.GetRun = (id: string) => {
      const r = demo.find((x) => x.id === id) ?? demo[0];
      const n = 40;
      const series = Array.from({ length: n }, (_, i) => ({
        t: (i * r.durationMs) / n,
        eff: r.mbps * 1e6 * (0.85 + 0.3 * Math.sin(i / 4 + r.id.length)),
        wire: (r.wireBytes / Math.max(1, r.durationMs / 1000)) * (0.9 + 0.2 * Math.cos(i / 5)),
      }));
      return Promise.resolve({ ...r, series });
    };
    previewStub.SetRunNote = () => Promise.resolve();
    previewStub.DeleteRun = () => Promise.resolve();
    previewStub.ClearRuns = () => Promise.resolve();
    previewStub.OpenExportFolder = () => Promise.resolve();
    previewStub.ExportRunsReport = () =>
      Promise.resolve("Downloads/croc-runs-20261204-210000.html");
    previewStub.ExportRunsCSV = () => Promise.resolve("Downloads/croc-runs-20261204-210000.csv");
    previewStub.ExportRunsJSON = () => Promise.resolve("Downloads/croc-runs-20261204-210000.json");
  }
  previewStub.StartSendWith = () => Promise.resolve("7-preview-code-demo");
  previewStub.GetLastTechnique = () =>
    Promise.resolve({
      adaptive: true,
      entropySkip: true,
      backoff: true,
      zstdBest: true,
      pipeline: false,
    });
  previewStub.AnalyzeForTechnique = (paths: string[]) => Promise.resolve(previewAdvice(paths));
  previewStub.GetTechniquePresets = () =>
    Promise.resolve([
      {
        id: "toi-uu",
        name: "Tối ưu (mặc định)",
        desc: "",
        tech: { adaptive: true, entropySkip: true, backoff: true, zstdBest: true, pipeline: false },
      },
      {
        id: "croc-goc",
        name: "croc gốc",
        desc: "",
        tech: {
          adaptive: false,
          entropySkip: false,
          backoff: false,
          zstdBest: false,
          pipeline: false,
        },
      },
      {
        id: "chi-s2",
        name: "Chỉ S2 (nhẹ CPU)",
        desc: "",
        tech: {
          adaptive: true,
          entropySkip: true,
          backoff: true,
          zstdBest: false,
          pipeline: false,
        },
      },
    ]);
  previewStub.GetHistory = () =>
    Promise.resolve([
      {
        id: "demo-1",
        time: new Date().toISOString(),
        direction: "send",
        status: "completed",
        totalFiles: 1,
        totalSize: 8e6,
        files: [{ name: "demo-log.txt", size: 8e6 }],
        compression: {
          rawBytes: 8e6,
          wireBytes: 2.1e6,
          codecMix: { zstd: 6e6, s2: 1.5e6, stored: 0.5e6 },
          durationMs: 1900,
          bytesPerSec: 4.2e6,
          side: "send",
        },
      },
      {
        id: "demo-2",
        time: new Date().toISOString(),
        direction: "receive",
        status: "completed",
        totalFiles: 1,
        totalSize: 5e6,
        files: [{ name: "demo-photo.jpg", size: 5e6 }],
        compression: { rawBytes: 0, wireBytes: 0, durationMs: 4200, bytesPerSec: 1.19e6 },
      },
    ]);
}

const rejectingProxy = new Proxy(
  {},
  {
    get:
      () =>
      (..._args: unknown[]) =>
        Promise.reject(new Error("backend unavailable")),
  }
);

export const App: WailsApp = new Proxy(previewStub, {
  get: (target, prop: string | symbol) => {
    const bound = (AppBindings as Record<string, unknown>)[prop as string];
    if (typeof bound === "function") {
      return (...args: unknown[]) => {
        const result = (bound as (...a: unknown[]) => Promise<unknown>)(...args);
        if (result && typeof (result as Promise<unknown>).then === "function") {
          return (result as Promise<unknown>).catch((err: unknown) => {
            const stub = (target as Record<string, unknown>)[prop as string];
            if (typeof stub === "function") {
              return (stub as (...a: unknown[]) => unknown)(...args);
            }
            return Promise.reject(err);
          });
        }
        return result;
      };
    }
    return (target as Record<string, unknown>)[prop as string] ?? (rejectingProxy as any)[prop];
  },
}) as unknown as WailsApp;

/**
 * Settings calls with no preview fallback: they reject when the backend is
 * unreachable. Use these for read-modify-write paths, so a failed read can
 * never be "saved" back as preview defaults over the user's real settings.
 */
export const AppStrict: Pick<WailsApp, "GetSettings" | "SaveSettings"> = {
  GetSettings: () => Promise.resolve().then(() => AppBindings.GetSettings()) as Promise<Settings>,
  SaveSettings: (s: Settings) =>
    Promise.resolve().then(() => AppBindings.SaveSettings(s as never)) as Promise<void>,
};

// E2E bridge: Playwright helpers (and older snippets) call window.go.main.App
// and window.runtime.* — the v2 surface. Production UI uses App / onEvent /
// copyToClipboard above, which talk to v3 bindings and @wailsio/runtime.
// Keep this shim until e2e/ is updated to import bindings directly.
if (typeof window !== "undefined") {
  (window as any).go = { main: { App: AppBindings } };
  (window as any).runtime = {
    EventsOn: (name: string, cb: (data?: any) => void) =>
      Events.On(name, (ev: { data?: any }) => cb(ev?.data)),
    EventsOff: (...names: string[]) => {
      for (const n of names) Events.Off(n);
    },
    EventsEmit: (name: string, data?: any) => Events.Emit(name, data),
    ClipboardSetText: (text: string) =>
      Clipboard.SetText(text)
        .then(() => true)
        .catch(() => false),
  };
}

export interface FileEntry {
  name: string;
  folder: string;
  size: number;
}

export interface AcceptPayload {
  files: FileEntry[];
  totalSize: number;
  totalFolders: number;
  senderId: string;
  isText: boolean;
}

export interface OverwritePayload {
  path: string;
  resumePct: number;
}

export interface ProgressPayload {
  filename: string;
  bytesDone: number;
  bytesTotal: number;
  filesDone: number;
  filesTotal: number;
  // Adaptive compression stats (sender side; absent when not in use).
  rawBytes?: number;
  wireBytes?: number;
  codecMix?: Record<string, number>;
  side?: "send" | "receive";
  // Sender-only controller details.
  linkRate?: number;
  entropySkips?: number;
  probes?: number;
}

/** Share of raw bytes not sent thanks to adaptive compression, or null if not in use. */
export function compressionSavingsPct(p: ProgressPayload): number | null {
  if (!p.rawBytes || p.rawBytes <= 0 || p.wireBytes === undefined) return null;
  return Math.max(0, Math.round((1 - p.wireBytes / p.rawBytes) * 100));
}

export interface ReceivedFile {
  name: string;
  path: string;
  size: number;
}

export interface DonePayload {
  isText: boolean;
  text?: string;
  files?: ReceivedFile[];
  /** files the user declined to overwrite (kept as they were) */
  skippedFiles?: number;
  skippedNames?: string[];
}

export interface HistoryFile {
  name: string;
  path?: string;
  size: number;
}

export interface HistoryItem {
  id: string;
  time: string;
  direction: "send" | "receive";
  status: "completed" | "cancelled" | "error";
  error?: string;
  isText?: boolean;
  text?: string;
  files?: HistoryFile[];
  totalFiles?: number;
  totalSize?: number;
  dir?: string;
  compression?: CompressionSummary | null;
}

/** Data-phase summary stored with each history item. */
export interface CompressionSummary {
  rawBytes: number;
  wireBytes: number;
  codecMix?: Record<string, number>;
  durationMs: number;
  bytesPerSec: number;
  side?: "send" | "receive";
}

export interface RecordedFinalRow {
  kind: string;
  rateMbps: number;
  stockMBps: number;
  noCompressMBps: number;
  adaptiveMBps: number;
  /** adaptive / stock as printed in table.md (from unrounded MB/s) */
  speedup?: number;
  wireRatio: number;
  reps: string;
}

export interface RecordedLitRow {
  technique: string;
  kind: string;
  rateMbps: number;
  base: string;
  new: string;
  baseMBps: number;
  newMBps: number;
  speedup: number;
  reps: number;
  source: string;
}

export interface RecordedRelayRow {
  mode: string;
  runs: number;
  failures: number;
  sources: string[];
}

export interface RecordedBenchmarks {
  final: RecordedFinalRow[];
  literature: RecordedLitRow[];
  relay?: RecordedRelayRow[];
  sources: string[];
}

export interface BenchProgress {
  variant: string;
  bytesDone: number;
  bytesTotal: number;
}

export interface BenchResult {
  variant: string;
  seconds: number;
  sizeBytes: number;
  wireBytes: number;
  mbps: number;
  hashOk: boolean;
  codecMix?: Record<string, number>;
  kind: string;
  rateMbps: number;
}

export interface RateStep {
  atSec: number;
  rateMbps: number;
}

/** One emulated network path of the scenario benchmark (rateMbps 0 = unlimited). */
export interface ScenarioLink {
  id: string;
  name: string;
  desc: string;
  rateMbps: number;
  rttMs: number;
  steps?: RateStep[];
}

/** One way of sending a scenario can be run with. */
export interface ScenarioVariant {
  id: string;
  name: string;
  desc: string;
  bundle: boolean;
}

export interface ScenarioCatalog {
  links: ScenarioLink[];
  variants: ScenarioVariant[];
  kinds: string[];
}

export interface ScenarioResult extends BenchResult {
  link: string;
  files: number;
  rttMs: number;
}

export interface ScenarioStart {
  variant: string;
  index: number;
  total: number;
}

export interface LogEntry {
  id: string;
  time: string;
  level: "debug" | "info" | "warn" | "error";
  source: string;
  message: string;
}

export interface SavedCode {
  name: string;
  code: string;
}

export interface Settings {
  relayAddress: string;
  relayAddress6: string;
  relayPassword: string;
  curve: string;
  hashAlgorithm: string;
  onlyLocal: boolean;
  disableLocal: boolean;
  noCompress: boolean;
  /** "", "desktop", "adapt-v1", "adapt-v2" or "adapt-v2-bundle" */
  compressEngine?: string;
  overwrite: boolean;
  forceResend: boolean;
  downloadDir: string;
  socks5: string;
  httpProxy: string;
  zipFolder: boolean;
  exclude: string;
  throttleUpload: string;
  ip: string;
  theme: "system" | "light" | "dark";
  language: string;
  savedCodes?: SavedCode[];
  /** write a CSV row per data chunk to the download folder (monitor trace) */
  traceChunks?: boolean;
}

/** Product / engine metadata for the Settings about section. */
export interface AppInfo {
  version: string;
  crocVersion: string;
  defaultRelay: string;
  defaultRelay6: string;
}

export interface SpeedTestResult {
  relay: string;
  rttMs: number[];
  rttMedianMs: number;
  mbps: number;
  bytes: number;
  durationMs: number;
}

export interface RelayState {
  running: boolean;
  ports?: string[];
  error?: string;
}

export type TransferStateName = "connecting" | "waiting" | "transferring" | "cancelled";

// Subscribe to a backend event; returns an unsubscribe function.
// v3 delivers a WailsEvent object; we unwrap .data for callers.
// Design review only (?preview=1): a plain browser has no Wails runtime, so events
// can be injected by hand with window.__crocEmit(name, data).
const previewListeners = new Map<string, Set<(data: unknown) => void>>();
if (typeof window !== "undefined" && new URLSearchParams(window.location.search).has("preview")) {
  (window as unknown as { __crocEmit: (n: string, d: unknown) => void }).__crocEmit = (n, d) =>
    previewListeners.get(n)?.forEach((cb) => cb(d));
}

export function onEvent<T>(name: string, callback: (data: T) => void): () => void {
  if (typeof window !== "undefined" && new URLSearchParams(window.location.search).has("preview")) {
    const set = previewListeners.get(name) ?? new Set();
    previewListeners.set(name, set);
    set.add(callback as (data: unknown) => void);
    return () => set.delete(callback as (data: unknown) => void);
  }
  try {
    return Events.On(name, (ev: { data?: T }) => callback(ev?.data as T));
  } catch {
    return () => {};
  }
}

export function copyToClipboard(text: string): Promise<boolean> {
  try {
    return Clipboard.SetText(text)
      .then(() => true)
      .catch(() => navigator.clipboard.writeText(text).then(() => true));
  } catch {
    return navigator.clipboard.writeText(text).then(() => true);
  }
}

export function formatBytes(n: number): string {
  if (!n || n < 0) return "0 B";
  const units = ["B", "KB", "MB", "GB", "TB"];
  let i = 0;
  let v = n;
  while (v >= 1000 && i < units.length - 1) {
    v /= 1000;
    i++;
  }
  return `${v >= 100 ? Math.round(v) : v.toFixed(1)} ${units[i]}`;
}

// ---- transfer monitor (see monitor.go / croc monitor.go) ----

export interface ConnStats {
  index: number;
  bytes: number;
  chunks: number;
  sendNanos: number;
  lastNanos: number;
}

export interface ChunkRecord {
  seq: number;
  conn: number;
  pos: number;
  codec: string;
  raw: number;
  wire: number;
  /** bits per byte; negative when not measured (receiver, legacy path) */
  entropy: number;
  compressUs: number;
  sendUs: number;
  decodeUs: number;
  atNanos: number;
}

export interface Stage {
  name: string;
  atNanos: number;
  detail?: string;
}

export interface Decision {
  seq: number;
  chunk: number;
  kind: string;
  from?: string;
  to?: string;
  costs?: Record<string, number>;
  storedCost?: number;
  link?: number;
  prevLink?: number;
  entropy?: number;
  oldRatio?: number;
  newRatio?: number;
  gain?: boolean;
  probeMult?: number;
  count?: number;
  /** measure-result / refresh-result: wire/raw and compress speed (bytes/s) of the sample chunk */
  ratio?: number;
  speed?: number;
}

export interface CandidateState {
  codec: string;
  ratio: number;
  speed: number;
  cost: number;
  measured: boolean;
}

export interface ControllerConfig {
  Candidates: number[];
  ProbeEvery: number;
  RefreshEvery: number;
  RatioJump: number;
  Alpha: number;
  MaxLinkRate: number;
  EntropySkip: number;
  ProbeBackoffMax: number;
  Pipeline: boolean;
}

export interface Explanation {
  seq: number;
  link: number;
  storedCost: number;
  candidates: CandidateState[];
  best: string;
  probeMult: number;
  storedRun: number;
  config: ControllerConfig;
}

export interface SecurityInfo {
  pake: string;
  curve: string;
  kdf: string;
  keyConfirm: string;
  cipher: string;
  keyBits: number;
  hash: string;
}

/** compression techniques selectable per transfer (croc technique.go) */
export interface Technique {
  adaptive: boolean;
  entropySkip: boolean;
  backoff: boolean;
  zstdBest: boolean;
  pipeline: boolean;
  repack?: boolean;
}

/** what the backend recommends for the files about to be sent */
export interface TechniqueAdvice {
  tech: Technique;
  class: "incompressible" | "light" | "compressible" | "tiny" | "unknown";
  reason: string;
  linkMBps: number;
  linkSource: string;
  sampleRatio: number;
  totalBytes?: number;
  entropy: number;
  repack?: boolean;
  repackSaving?: number;
  steps?: ProcessStep[];
}

/** one step of the send/receive pipeline, shown in the process log */
export interface ProcessStepRow {
  label: string;
  value: string;
  best?: boolean;
}

export interface ProcessStep {
  phase: "analyze" | "repack" | "restore";
  title: string;
  detail?: string;
  level?: "ok" | "warn" | "info";
  rows?: ProcessStepRow[];
  at?: number;
}

const FULL_TECH: Technique = {
  adaptive: true,
  entropySkip: true,
  backoff: true,
  zstdBest: true,
  pipeline: false,
};

/** Preview-only guess by file extension; the real analysis samples the data. */
function previewAdvice(paths: string[]): TechniqueAdvice {
  const ext = (paths[0] ?? "").split(".").pop()?.toLowerCase() ?? "";
  const make = (
    cls: TechniqueAdvice["class"],
    zstdBest: boolean,
    reason: string,
    ratio: number,
    entropy: number
  ): TechniqueAdvice => ({
    tech: { ...FULL_TECH, zstdBest },
    class: cls,
    reason,
    linkMBps: 0,
    linkSource: "chưa biết",
    sampleRatio: ratio,
    entropy,
    steps: [
      {
        phase: "analyze",
        title: "Lấy mẫu dữ liệu",
        detail: "Bản xem trước: số liệu mô phỏng theo đuôi file.",
        rows: [
          { label: "Entropy", value: `${entropy.toFixed(2)} bit/byte` },
          { label: "S2", value: `tỉ lệ ${Math.round(ratio * 100)}%` },
        ],
      },
      { phase: "analyze", level: "warn", title: "Tốc độ link", detail: "Chưa biết (chưa có lần truyền trước qua relay này)." },
      { phase: "analyze", level: "ok", title: "Kết quả: bộ kỹ thuật được chọn", detail: reason },
    ],
  });
  if (paths.length === 0)
    return make("unknown", true, "Chưa chọn file: dùng cấu hình mặc định.", 1, 0);
  if (["docx", "xlsx", "pptx", "odt"].includes(ext))
    return {
      ...make(
        "incompressible",
        false,
        "Dữ liệu đã nén (entropy ~7,9 bit/byte). Giải nén rồi nén lại tiết kiệm ~12 MB (máy nhận cần cùng phiên bản mới; file khôi phục mở bình thường nhưng không giống hệt từng byte file gốc).",
        1,
        7.9
      ),
      repack: true,
      repackSaving: 12 * 1024 * 1024,
    };
  if (["log", "json", "csv", "sql", "html", "go", "txt"].includes(ext))
    return make(
      "compressible",
      true,
      "Dữ liệu nén tốt (S2 còn ~30%, zstd mạnh còn ~20%). Chưa biết băng thông: bật đủ kỹ thuật vì thiệt hại tối đa nhỏ nhất.",
      0.2,
      5
    );
  if (["zip", "7z", "mp4", "jpg", "jpeg", "png", "mp3", "gz"].includes(ext))
    return make(
      "incompressible",
      false,
      "Dữ liệu gần như không nén được (entropy 7.9 bit/byte): bỏ nén mạnh để khỏi tốn CPU.",
      1,
      7.9
    );
  if (["wav", "bmp"].includes(ext))
    return make(
      "light",
      false,
      "Dữ liệu nén được ít (S2 còn ~100%, zstd mạnh còn ~93%): tắt zstd mạnh để đỡ tốn CPU.",
      0.93,
      7.3
    );
  return make("unknown", true, "Không nhận ra loại file: dùng cấu hình mặc định.", 1, 0);
}

export interface TechniquePreset {
  id: string;
  name: string;
  desc: string;
  tech: Technique;
}

/** one preset's run in the Send tab's comparison */
export interface CompareResult extends BenchResult {
  preset: string;
  label: string;
  truncated?: boolean;
}

export interface MonitorEvent {
  side: string;
  conns: ConnStats[] | null;
  chunks: ChunkRecord[] | null;
  lastChunkSeq: number;
  droppedChunks: number;
  stages: Stage[] | null;
  decisions: Decision[] | null;
  droppedDecisions: number;
  controller?: Explanation | null;
  security: SecurityInfo;
  features: Record<string, boolean> | null;
  chunkSize: number;
  techniques?: Technique;
  elapsedMs: number;
  final: boolean;
}

export interface MonitorReport {
  side: string;
  startedAt: string;
  endedAt?: string;
  stages: Stage[] | null;
  conns: ConnStats[] | null;
  decisions: Decision[] | null;
  controller?: Explanation | null;
  security: SecurityInfo;
  features: Record<string, boolean> | null;
  chunks: {
    count: number;
    rawBytes: number;
    wireBytes: number;
    perCodec: Record<string, number> | null;
  };
  traceFile?: string;
}

export interface ControllerFacts {
  config: ControllerConfig;
  candidates: string[];
}

export interface ProtocolFacts {
  chunkBytes: number;
  positionBytes: number;
  frameHeaderBytes: number;
  dataConnections: number;
  pake: string;
  kdf: string;
  keyConfirm: string;
  cipher: string;
  keyBits: number;
  codecs: string[];
  features: string[];
  maxLinkRate: number;
}

/** one speed sample of a saved run */
export interface SeriesPoint {
  t: number; // ms since the data started
  eff: number; // file bytes per second
  wire: number; // bytes on the wire per second
}

/** one saved benchmark run (Go runRecord); series only from GetRun */
export interface RunRecord {
  id: string;
  startedAt: string;
  source: string; // truyền | so sánh
  side: "send" | "receive";
  fileName: string;
  sizeBytes: number;
  technique: Technique;
  techniqueName: string;
  rateLimitMbps?: number;
  durationMs: number;
  mbps: number;
  rawBytes: number;
  wireBytes: number;
  savedPct: number;
  codecMix?: Record<string, number> | null;
  series?: SeriesPoint[] | null;
  decisions?: Record<string, number> | null;
  chunks: number;
  hashOk?: boolean | null;
  note?: string;
  status: "completed" | "cancelled" | "error";
}
