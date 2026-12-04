# GUI Proof-of-Improvements Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Make croc-desktop show, with live and measured evidence, what the adaptive per-chunk compression does: a live compression panel on both sides of a transfer, compression stats in History, a Benchmark tab (recorded results + an in-app A/B run), and a visual refresh within the existing Cobalt design system.

**Architecture:** The croc fork exposes richer controller stats (entropy skips, probes, link estimate) and, for the first time, receiver-side codec stats counted at decode time; `ProgressEvent` carries them to the app. The app keeps a per-transfer summary for History and adds an in-process benchmark (local relay + throttling proxy + two in-process croc clients, legacy vs adaptive, sha256 verified). The React frontend renders everything with hand-written SVG (no chart library), referencing `tokens.css` only.

**Tech Stack:** Go 1.x (app module `croc-desktop`, fork module `third_party/croc`), Wails v3 bindings, React + TypeScript + Vite, vitest, eslint/prettier, Playwright MCP for the visual check.

**Spec:** No separate spec file. The requirements are the user's 2026-12-03 choices: A live compression panel, B Benchmark tab with proof, C History with compression stats, D overall visual refresh, plus receiver-side codec stats ("Có, đếm phía nhận"). Visual rules: `croc-desktop/design.md` (Cobalt, Workbench macrostructure, light + dark). Measured numbers: `croc-desktop/bench/results/table.md`, `lit1.csv`, `lit3.csv`, `docs/oracle-regret-findings.md`.

## Global Constraints

- No git history: before editing a file, copy it to `.superpowers/sdd/2026-12-03-gui-proof/backup/<name>`.
- `croc.go` and `hooks.go` are CRLF: edit only with the Edit tool; `compress/*.go` are LF.
- Wire format, feature negotiation and stock-croc interop do not change. New `ProgressEvent` fields are `omitempty`.
- Every colour/font/space comes from `tokens.css`; both `data-theme="light"` and `"dark"` must look right; layout must work at the 360 px minimum width (bottom tab bar).
- No new npm runtime dependencies (charts are inline SVG).
- Every user-visible string goes through i18n; add keys to `en.json` and a new `vi.json` (full translation of en.json) and register `vi` in `i18n/index.ts`. Other locales fall back to English.
- Benchmark numbers shown in the GUI come only from files in `bench/results/` or from a run made in the app; never typed by hand.
- Reply to the user in Vietnamese; subagents Sonnet (code) / Haiku (survey) only.

## Review Focus

- Transfer that never compresses (`--no-compress`, stock peer, all-random data): panel shows "nén tắt / không áp dụng" state, not NaN or 0× speedup.
- Receiver talking to a stock croc sender (no adaptive frames): receiver stats stay absent; no crash on legacy path.
- In-app benchmark started while a real transfer is running (or a second benchmark): refused with a clear message; `os.Chdir` of the receive path must not be clobbered.
- Benchmark cancelled mid-run / port already in use: temp dir, relay and proxies cleaned up; UI returns to idle.
- Old history JSON without the new `compression` field still loads (migration).

---

### Task 1: Richer stats from the fork (sender + receiver)

**Files:**
- Modify: `third_party/croc/src/compress/controller.go` (Stats fields, counters)
- Modify: `third_party/croc/src/croc/hooks.go` (ProgressEvent fields, `withCompressionStats`)
- Modify: `third_party/croc/src/croc/croc.go` (receiver decode counter near line 430)
- Test: `third_party/croc/src/compress/literature_test.go`, `third_party/croc/src/croc/adaptive_test.go`

**Interfaces:**
- Produces: `compress.Stats` gains `Chunks int64`, `EntropySkips int64`, `Probes int64`, `LinkRate float64` (bytes/s, 0 if unknown).
- Produces: `ProgressEvent` gains `Side string \`json:"side,omitempty"\`` ("send" | "receive"), `LinkRate float64 \`json:"linkRate,omitempty"\``, `EntropySkips int64 \`json:"entropySkips,omitempty"\``, `Probes int64 \`json:"probes,omitempty"\``. Receiver fills `RawBytes` (decoded bytes), `WireBytes` (frame bytes incl. 1-byte header), `CodecMix` (raw bytes per codec name) and `Side="receive"`.
- Produces: `func (c *Client) ReceiveCompressionStats() compress.Stats` (receiver counters; zero Stats when no adaptive frame was decoded).

- [ ] **Step 1: Failing tests** — `TestStatsCountsSkipsAndProbes` (ChooseFor on 3 random chunks → `EntropySkips==3`; a forced probe → `Probes>=1`; `LinkRate` equals `LinkRate()`); `TestReceiverCountsCodecMix` in adaptive_test.go (adaptive transfer of a text file between two new peers: receiver's `ReceiveCompressionStats().RawBytes == file size`, `WireBytes < RawBytes`, PerCodec non-empty); `TestProgressEventReceiveSide` (receiver progress event has `Side=="receive"`).
- [ ] **Step 2:** run `go test ./src/compress/ ./src/croc/ -run "Stats|Receiver|ReceiveSide"` in `third_party/croc` → compile errors/FAIL.
- [ ] **Step 3: Implement.** Counters under the controller mutex; receiver counter is a small mutex-guarded struct on `Client` updated in the decode closure (codec = first byte of the frame); `withCompressionStats` picks controller stats when sending, receiver stats when receiving.
- [ ] **Step 4:** same command → PASS; then the whole `./src/compress/ ./src/croc/` suite: only the 4 known environment failures allowed.

### Task 2: Per-transfer compression summary in History (app)

**Files:**
- Modify: `croc-desktop/transfer.go` (record start time + last progress event; pass summary to `buildHistoryItem`), `croc-desktop/history.go` (`historyItem.Compression`)
- Test: `croc-desktop/history_unit_test.go`, `croc-desktop/backend_test.go`

**Interfaces:**
- Produces: `type compressionSummary struct { RawBytes, WireBytes int64; CodecMix map[string]int64; DurationMs int64; BytesPerSec float64; Side string }` with json tags `rawBytes, wireBytes, codecMix, durationMs, bytesPerSec, side`; `historyItem.Compression *compressionSummary \`json:"compression,omitempty"\``.
- Consumes: Task 1 `ProgressEvent`.

- [ ] **Step 1: Failing tests** — `TestHistoryItemCarriesCompression` (finish after a progress event with Raw 1000 / Wire 400 → item.Compression.WireBytes==400, DurationMs>0); `TestHistoryLoadsLegacyJSONWithoutCompression`.
- [ ] **Step 2:** `go test . -run "Compression|Legacy"` in `croc-desktop` → FAIL. **Step 3:** implement. **Step 4:** `go test .` → PASS (same pre-existing failures as before, if any, listed in the ledger).

### Task 3: In-app quick benchmark + recorded results (app)

**Files:**
- Create: `croc-desktop/benchmark.go`, `croc-desktop/benchmark_test.go`, `croc-desktop/benchdata/summary.json` (generated), `croc-desktop/bench/summarize/main.go` (generator)
- Modify: `croc-desktop/app.go` (bound methods)

**Interfaces:**
- Produces: `func (a *App) RunQuickBenchmark(kind string, rateMbps float64, sizeMB int) error` — runs variants `legacy` (`DisableAdaptiveCompression=true`) then `adaptive` sequentially, emits `bench:progress` `{variant, bytesDone, bytesTotal}` and `bench:result` `{variant, seconds, wireBytes, sizeBytes, hashOK, codecMix}` and finally `bench:done` or `bench:error` (string). `kind` ∈ text, log, random, zip, alt (uses `bench/datasets.Generate`); rate ∈ 1..1000; size 1..64 MB.
- Produces: `func (a *App) CancelBenchmark()`, `func (a *App) GetRecordedBenchmarks() []recordedRow` where `recordedRow{Kind string; RateMbps float64; StockMBps, AdaptiveMBps, NoCompressMBps, WireRatio float64; Reps int; Source string}` loaded via `go:embed benchdata/summary.json`.
- Setup per run: relay with `tcp.RunCtx` on 4 free ports at 127.0.0.1, `proxy.NewOnLink("127.0.0.2:p", "127.0.0.1:p", link)` per port sharing one `proxy.NewLink(rate)`, both clients `DisableLocal=true`, `DisableTailcat=true`, receiver writes into a temp dir; sha256 compared with the source.
- Guard: acquire the transfer manager's running flag (`tm.tryStart`) for the whole benchmark so it cannot overlap a real transfer; restore cwd and remove temp dirs in `defer`.

- [ ] **Step 1: Failing tests** — `TestQuickBenchmarkTextAdaptiveSendsFewerBytes` (text, 50 Mbps, 4 MB: both hashOK, adaptive wireBytes < legacy wireBytes); `TestBenchmarkRefusedWhileTransferRunning`; `TestRecordedBenchmarksEmbedded` (rows non-empty, text/50 row has StockMBps≈10.02 and AdaptiveMBps≈16.66 from table.md); `TestSummarizeMatchesTableMd` in the generator.
- [ ] **Step 2:** `go test . -run "Benchmark|Recorded"` → FAIL. **Step 3:** implement; run `go run ./bench/summarize -out benchdata/summary.json` (reads `bench/results/table.md` + `lit1.csv` + `lit3.csv`). **Step 4:** → PASS; `wails3 generate bindings` so `frontend/bindings` has the new methods.

### Task 4: Live compression panel (frontend, A)

**Files:**
- Create: `frontend/src/components/CompressionPanel.tsx`, `frontend/src/components/CodecBar.tsx`, `frontend/src/compression.ts`, `frontend/src/compression.test.ts`
- Modify: `frontend/src/api.ts` (payload fields), `frontend/src/useTransfer.ts` (ring buffer of samples), `views/SendView.tsx`, `views/ReceiveView.tsx`, `components/ProgressBar.tsx`

**Interfaces:**
- Produces in `compression.ts`: `deriveRates(samples: Sample[]): { effectiveBps: number; wireBps: number; speedup: number | null }` (speedup = raw/wire bytes over the last 3 s window, null when no adaptive data), `codecShares(mix: Record<string, number>): {codec: string; share: number}[]` sorted by fixed order stored, s2, huffman, zstd, zstd-best; `Sample = { t: number; raw: number; wire: number; mix: Record<string, number> }`.
- Panel content: 4 stat tiles (tốc độ hiệu dụng, tốc độ trên dây, ×nhanh hơn/tiết kiệm %, link ước lượng), stacked codec bar + 60-sample timeline strip (codec share over time), counters "bỏ qua nhờ entropy" and "lần thử (probe)", and an explicit "Nén thích ứng không dùng cho lần truyền này" state when stats are absent.

- [ ] **Step 1: Failing vitest** — `deriveRates` (two samples 1 s apart, raw +10 MB, wire +4 MB → speedup 2.5), `deriveRates` with no raw → speedup null, `codecShares` order and sum = 1, unknown codec names appended last.
- [ ] **Step 2:** `npm test` → FAIL. **Step 3:** implement. **Step 4:** `npm test && npm run typecheck && npm run lint` → PASS.

### Task 5: Benchmark tab (frontend, B)

**Files:**
- Create: `frontend/src/views/BenchmarkView.tsx`, `frontend/src/components/SpeedupChart.tsx`, `frontend/src/benchmark.ts`, `frontend/src/benchmark.test.ts`
- Modify: `frontend/src/App.tsx` (tab `benchmark`, icon), `frontend/src/api.ts`

**Interfaces:**
- Consumes: Task 3 bound methods and events.
- Produces in `benchmark.ts`: `speedupRows(rows: RecordedRow[]): {kind, rateMbps, speedup, wireRatio}[]` and `compareRun(results: BenchResult[]): { speedup: number; savedPct: number; bothHashOk: boolean } | null`.
- View: section 1 "Kết quả đã đo" — grouped bar chart (x = dataset, groups = 1/10/50/500 Mbps, bar = adaptive/stock speedup, 1.0× reference line) + collapsible table with source file names; section 2 "Chạy thử ngay" — form (dataset, bandwidth, size), Run/Cancel, two live progress bars (croc gốc vs adaptive), result card: seconds, MB/s, bytes on wire, ×speedup, hash ✓/✗, codec mix bar.

- [ ] **Step 1: Failing vitest** for `speedupRows` (text/50 → 1.66) and `compareRun` (legacy 4 s, adaptive 2 s → speedup 2.0; any hash false → bothHashOk false; one result → null).
- [ ] **Step 2–4:** fail, implement, `npm test && npm run typecheck && npm run lint` → PASS.

### Task 6: History stats + visual refresh + i18n (frontend, C + D)

**Files:**
- Modify: `views/HistoryView.tsx` (compression line per item: tiết kiệm %, MB/s, thời gian, mini codec bar), `styles.css`, `tokens.css` (new tokens `--color-codec-stored|s2|huffman|zstd|zstd-best` for light and dark, chart tokens), `views/SendView.tsx`/`ReceiveView.tsx` (status card layout), `i18n/index.ts`, `i18n/locales/en.json`, create `i18n/locales/vi.json`, `design.md` (document the new components and tokens)
- Test: `frontend/src/i18n/index.test.ts` (vi has every en key)

- [ ] **Step 1: Failing test** — `vi.json` contains every key of `en.json`; new keys exist in en.
- [ ] **Step 2–4:** fail, implement, `npm test && npm run typecheck && npm run lint && npm run format:check` → PASS.

### Task 7: Verify end to end and rebuild

- [ ] **Step 1:** `go test ./src/compress/ ./src/comm/ ./src/croc/` in `third_party/croc` (4 known env failures only) and `go test .` in `croc-desktop`.
- [ ] **Step 2:** `npm run build` in `frontend`; `go build -o croc-desktop.exe .` in `croc-desktop`.
- [ ] **Step 3: Visual check with Playwright MCP** on the Vite dev server with a mocked backend (light + dark, 1100 px and 360 px): Send panel during a mocked transfer, Receive panel, History, Benchmark tab. `browser_snapshot` first; one screenshot per view saved to `docs/images/gui-*.png` for the report.
- [ ] **Step 4: Real proof run:** launch `croc-desktop.exe`, Benchmark tab, run text @ 10 Mbps 8 MB and random @ 10 Mbps 8 MB; record the numbers in the ledger and in `docs/oracle-regret-findings.md` (section "GUI").
- [ ] **Step 5:** `graphify update .`; final message lists rulings and deferred minors.
