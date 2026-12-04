# Run Archive + Monitor Analytics + Professional Export

> **For agentic workers:** REQUIRED SUB-SKILL: superpowers:executing-plans (inline, Sonnet low per user). Every logic change RED→GREEN.

**Goal:** Every transfer (and every in-app comparison run) is saved automatically as a benchmark "run" with its full measurements; the Monitor tab becomes an analytics page over all saved runs (tables + charts + side-by-side comparison); runs can be exported as CSV, JSON and a self-contained HTML/PDF-ready report.

**Architecture:** (1) Go `runstore`: one JSON file per run under the app config dir (`runs/<id>.json`), index kept in memory, cap 500 runs. (2) `transfer.finish` and `runCompare` write a `runRecord` (file, size, side, techniques, duration, MB/s, wire/raw bytes, saved %, codec mix, per-250 ms speed series, link estimate, decision counts, security, hash result, note). (3) Bound methods: `ListRuns`, `GetRun`, `DeleteRun`, `ClearRuns`, `SetRunNote`, `ExportRunsCSV`, `ExportRunsJSON`, `ExportRunsReport(ids)`. (4) Frontend Monitor tab: runs table + chart set, selection compares runs; export buttons.

**Tech Stack:** Go (app module), React/TS, inline SVG charts, vitest. No new dependency (HTML report = generated self-contained file with inline SVG; user prints to PDF from the browser).

## Global Constraints
- Vietnamese UI (i18n en + vi), dark + light, 360 px.
- No invented numbers; "speedup" only between runs of the same file (name + size) and compared against the run with technique "croc gốc" when present.
- Runs store only measurements, never file contents; a run with a filename stores the base name only (no full path) — export files must not leak local paths.
- Cap 500 runs (oldest dropped); a corrupt run file is skipped, never crashes the list.
- Backups to `.superpowers/sdd/2026-12-04-run-archive/backup/`; CRLF files via Edit tool.

## Tasks

### Task 1: Run store (`runstore.go`, `runstore_test.go`)
**Interfaces:**
```go
type runRecord struct {
  ID string; StartedAt time.Time; Source string /* "truyền" | "so sánh" | "benchmark" */
  Side string /* send|receive */; FileName string; SizeBytes int64
  Technique croc.Technique; TechniqueName string /* preset name or "tuỳ chọn" */
  RateLimitMbps float64 /* throttle or compare bandwidth, 0 = none */
  DurationMs int64; MBps float64; RawBytes, WireBytes int64; SavedPct float64
  CodecMix map[string]int64; Series []seriesPoint /* t ms, effectiveBps, wireBps */
  Decisions map[string]int /* count per kind */; Chunks int64
  HashOK *bool; Note string; Status string /* completed|cancelled|error */
}
type runStore struct{...}  // newRunStore(dir), Add, List() []runSummary, Get(id), Delete(id), Clear(), SetNote(id, note)
```
- [ ] Tests (RED first): add/list newest first; persistence across `newRunStore` on the same dir; cap 500 drops oldest; corrupt file ignored; SetNote persists; Delete/Clear; FileName stored as base name even when given a full path.

### Task 2: Record runs automatically (`transfer.go`, `compare.go`, `monitor.go`)
- On `finish` (completed/cancelled/error) build a `runRecord` from the monitor report + progress summary (+ technique name from preset match) and `store.Add`. Receiver side records too.
- `runCompare` results → one record each (Source "so sánh", RateLimitMbps = chosen bandwidth, HashOK from SHA-256).
- Series: poller keeps one point per poll (≤ 240, thinned when longer).
- [ ] Tests: in-process transfer → exactly one record per side with MBps>0, WireBytes>0, Series ≥ 2 points, technique echoed; cancelled transfer → record Status "cancelled"; compare of 2 presets → 2 records, hash ok; no record shows a path separator in FileName.

### Task 3: Export (`runexport.go`, tests)
- `ExportRunsCSV(ids []string)` → UTF-8 BOM CSV (Excel opens Vietnamese correctly): one row per run, columns: thời gian, nguồn, bên, file, kích thước, bộ kỹ thuật, 5 công tắc, băng thông giới hạn, thời gian (s), MB/s, byte gốc, byte truyền, % tiết kiệm, nhanh hơn croc gốc (×, cùng file), hash, ghi chú.
- `ExportRunsJSON(ids)` → full records incl. series.
- `ExportRunsReport(ids)` → one self-contained `.html`: title, date, machine info (OS, croc version, app version), summary table, per-file comparison table with speedups, inline-SVG charts (time bars, speed-over-time overlay, bytes saved, codec mix), methodology note (what was measured, how, caveats), print CSS for PDF.
- All write to the download folder and return the path; filename `croc-runs-YYYYMMDD-HHMMSS.*`.
- [ ] Tests: CSV parses back, header count = row column count, BOM present, Vietnamese intact, speedup column = baseline÷run for same file; HTML contains each run's file name and every chart `<svg`, no `D:\` / `C:\` paths; JSON round-trips.

### Task 4: Monitor tab redesign (frontend)
**Files:** `views/MonitorView.tsx` (rewrite as analytics), `components/runs/{RunsTable,RunCharts,RunDetail,ExportBar}.tsx`, `runs.ts` (+`runs.test.ts`), api types, i18n, css.
- Top KPI strip: số lần chạy, tổng dữ liệu, tiết kiệm TB, nhanh hơn croc gốc TB (same-file pairs only).
- **Runs table**: sortable, filter (file, bộ kỹ thuật, nguồn), checkbox select, note edit inline, delete; live run appears at the top with a "đang chạy" badge.
- **Charts** (for the selected runs, default last 8): (1) thời gian theo bộ kỹ thuật (grouped bars by file), (2) tốc độ theo thời gian (overlay lines of selected runs), (3) byte truyền vs byte gốc, (4) tỉ lệ codec (stacked), (5) bảng nhanh hơn × so với croc gốc.
- Selected run detail: stages timeline, connections, security (reuse current panels) + decision counts.
- Export bar: CSV / JSON / báo cáo HTML for selected (or all) runs, shows saved path + "Mở thư mục".
- `runs.ts`: `groupByFile(runs)`, `speedupVsBaseline(runs)` (baseline = technique name "croc gốc", same file+size), `thinSeries`, `kpis(runs)` — vitest.
- [ ] tsc, eslint, vitest, prettier; Playwright screenshots (dark/light/360 px) with preview data.

### Task 5: Verify, build, review
- [ ] Full Go suites (known pre-existing failures only), real in-process transfers produce records; rebuild exe, update `release/`, README note.
- [ ] Review by Sonnet (fresh); fix Critical/Important RED→GREEN; ledger; commit + push to GitHub (only after user confirms again).

## Review Focus
- Record written exactly once per transfer even when `finish` and `reset` both run; cancelled before any progress.
- Concurrent exports while a transfer runs; export of 500 runs size/time; huge series thinning.
- CSV injection: file names / notes beginning with `= + - @` must be escaped in CSV and HTML.
- Privacy: no local paths, no codes/passwords in any export.
