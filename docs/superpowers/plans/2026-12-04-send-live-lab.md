# Send/Receive Live Lab + Portable Build Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: superpowers:executing-plans (inline, Sonnet low per user). Every logic change RED→GREEN.

**Goal:** Make the Send and Receive tabs the place where a transfer is chosen, configured and watched: pick which improvement techniques apply to this transfer, then see chunk-by-chunk log, controller decisions and real-time speed right there. The Monitor tab becomes a summary/overview. The app runs on any (Windows) machine by copying one folder.

**Architecture:** (1) croc fork: `Options.Technique` (sender-side switches) feeding the controller config. (2) App: `StartSend(paths, techniques)` + per-technique presets. (3) Frontend: a "Live lab" component (speed chart, topology, controller cost chart, decision log, chunk stream) reused inside SendView/ReceiveView; technique picker in SendView; MonitorView trimmed to overview with links back to the live tab. (4) Portable bundle: single folder/zip + one-click "receiver" shortcut, WebView2 check, relay choice.

**Tech Stack:** Go (fork + app), Wails v3, React/TS, vitest, Playwright MCP.

## Global Constraints
- No wire-format change; stock croc still works; techniques are sender-side switches (receiver follows what the sender negotiates).
- A transfer with all techniques OFF must behave exactly like stock croc compression (legacy path).
- All UI Vietnamese (i18n en + vi, vi default), dark + light, 360 px.
- No invented numbers; chunk log capped (ring 2 000), UI renders ≤ 200 rows.
- Backups to `.superpowers/sdd/2026-12-04-live-lab/backup/`. CRLF files via Edit only.

## Techniques the user can choose per transfer (Send tab)
| Switch | Controls | Default |
|---|---|---|
| Nén thích ứng theo chunk | adaptive controller vs croc gốc (legacy whole-file compression) | on |
| Kiểm tra entropy | `EntropySkip` on (7.9) / off (∞) | on |
| Thử nén thưa dần (back-off) | `ProbeBackoffMax` 8 / 1 | on |
| zstd mạnh (codec 4, cần bên nhận hỗ trợ v2) | candidate zstd-best | on |
| Mô hình pipeline | `Config.Pipeline` | off |
| Tắt nén hoàn toàn | `NoCompress` | off |
Presets: "Tối ưu (mặc định)", "croc gốc", "Chỉ S2", "Tuỳ chọn".

## Tasks

### Task 1: Technique options in the fork
**Files:** `third_party/croc/src/croc/croc.go` (Options.Technique, controller cfg at ~3165, adaptiveFeaturesFor), `monitor.go` (expose active techniques in snapshot), tests `technique_test.go`.
**Interfaces:** `type Technique struct{ Adaptive, EntropySkip, Backoff, ZstdBest, Pipeline bool }`, `func DefaultTechnique() Technique`; zero-value `Options.Technique` = default (so CLI unchanged) via `Options.TechniqueSet bool`.
- [ ] Tests (RED first): entropy off → random chunks are NOT skipped (controller probes instead); backoff off → probeMult never exceeds 1; zstd-best off → feature v2 not advertised and codec 4 never emitted; adaptive off → legacy path (`TestLegacyPeerUsesHuffman` style); snapshot `Techniques` echoes the switches; all-default transfer identical to current behaviour.
- [ ] `go test ./src/compress/ ./src/croc/` → only the 4 known env failures.

### Task 2: App plumbing
**Files:** `app.go`, `transfer.go`, `settings.go`, tests.
- `StartSend(paths []string, tech TechniqueDTO) (string, error)` (+ `StartSendText`); remembers last choice in settings (`lastTechnique`); `GetTechniquePresets()`.
- Snapshot event already carries chunks/decisions/controller; add `techniques` and sender `file/size` so the live view can label it.
- [ ] Tests: StartSend with entropy off → monitor report shows `entropy` decisions = 0 on random data and chunks codec ≠ "stored" at least once via probe; with adaptive off → report controller nil.

### Task 3: Live lab in Send/Receive tabs
**Files:** create `components/live/{LiveLab,TechniquePicker,ChunkStream,LiveKpis}.tsx`, `live.ts` (+test); modify `SendView.tsx`, `ReceiveView.tsx`, `App.tsx` (pass monitor state), i18n, `mission.css`.
- Before sending (SendView): file list + **TechniquePicker** (presets + 5 switches with one-line explanation + "cái này làm gì" link to the explainer section).
- During/after (Send and Receive): `LiveLab` = KPI strip (MB/s hiệu dụng, trên dây, ×, % tiết kiệm, ETA), `LiveSpeedChart` + `TransferTopology` (real lane rates), **ChunkStream** (live scrolling chunk rows with codec colour dot, raw→wire bar, entropy, µs; pause/resume, filter by codec), `ControllerPanel` (sender), `DecisionLog` (sender), active-technique chips. Receiver shows chunk stream + codec mix + decode µs, and says why there is no controller.
- `live.ts`: `etaSeconds(done,total,rate)`, `rowKey`, `streamSlice(chunks, paused, limit)` — vitest.
- [ ] tsc, eslint, vitest, prettier.

### Task 4: Monitor tab → overview
- Keep timeline, connections, security, export; replace big controller/decision/inspector panels with a summary card per concept + "Mở trong tab Gửi/Nhận" buttons.
- [ ] Update Explainer links ("xem trong tab Gửi").

### Task 4b: Benchmark inside the Send tab (added at user's request)
**Files:** `benchmark.go` (generalise `runBenchVariant` to take a source file + `Technique`, add `RunCompare(paths|dataset, rateMbps, presets []string)`), `benchmark_test.go`, `components/live/ComparePanel.tsx`, `compare.ts` (+test), i18n.
- Send tab gets "So sánh các kỹ thuật": choose preset set (croc gốc / Tối ưu / Chỉ S2 / Tuỳ chọn hiện tại), bandwidth (1/10/50/100 Mbps) and source (file đã chọn — copy ≤ 64 MB đầu — hoặc bộ dữ liệu mẫu text/log/alt/random). Runs sequentially in-process (relay + throttled link, SHA-256 verified), shows a live progress bar per preset, then a table (thời gian, MB/s, byte trên dây, ×so với croc gốc, hash ✓) and bar chart; same lines also reach the live lab (chunk stream of the running variant).
- `compare.ts`: `rankRuns(results)` (speedup vs baseline preset, best flag, hash failures flagged) — vitest.
- [ ] Tests: compare of {croc gốc, tối ưu} on text 4 MB → both hashOk, tối ưu wire < gốc; compare refused during a real transfer; cancel frees the slot and temp dirs; existing Benchmark tab keeps working (it becomes a thin wrapper / recorded-results view).

### Task 5: Portable bundle for any machine
**Files:** `scripts/make-portable.ps1`, `docs/CHAY-TREN-MAY-KHAC.md`.
- Output `dist/croc-desktop-portable/` : `croc-desktop.exe`, `nhan-file.bat` (receiver quick start with relay prompt), `README-vi.txt`, WebView2 bootstrapper check (message if missing), default settings pointing at a user-chosen relay; zip it.
- App: first-run banner "Cần relay": button **Bật relay trên máy này** (existing Relay tab) + show LAN IP:port to type on the other machine; "Kiểm tra kết nối relay" button.
- [ ] Verify: run the zip's exe from another folder with a clean `CROC_CONFIG_DIR`; two instances transfer through the in-app relay.

### Task 6: Verify + review
- [ ] Playwright screenshots (Send picker, Send live, Receive live, Monitor overview; dark/light; 360 px) with synthetic events; real in-process transfer test with each preset; overhead re-check ≤ 2%.
- [ ] Fresh review; fix Critical/Important RED→GREEN; rebuild exe; final message with rulings.

## Review Focus
- Switching techniques off must not break negotiation with a stock peer; receiver on an older build.
- Cancel mid-transfer; second transfer right after the first (technique state must not leak).
- ChunkStream at ≥ 100 MB/s: UI stays responsive (row cap, requestAnimationFrame batching).
- Portable build on a machine without WebView2 / without the croc relay reachable.
