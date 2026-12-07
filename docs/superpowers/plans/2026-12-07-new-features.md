# New Features Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans (or subagent-driven-development). Steps use checkbox syntax.

**Goal:** Add the features from the suggestion list that the app does not have yet.

**Architecture:** Go backend methods on `App` (Wails v3 bindings, regenerate with `wails3 generate bindings -clean=true -ts -d frontend/bindings`) plus React views/i18n keys in all `frontend/src/i18n/locales/*.json`.

**Tech Stack:** Go, Wails v3, React/TS, vitest.

**Spec:** user request "hay lam cho toi" for the 6 suggested features (chat 2026-12-07).

## Audit result (what already exists, so it is NOT rebuilt)

| Suggestion | Status in repo |
|---|---|
| 2. QR for code | exists: `App.GetQrPng`, `CodeDisplay.tsx`, `CameraScan.tsx` (scan), `qrdecode.go` |
| 3. Compare / savings of techniques | exists: `ComparePanel.tsx`, Auto analysis (`autotech*.go`) |
| 4. Live speed chart | exists: `LiveSpeedChart.tsx` in Send and Dashboard views |
| 5. Export CSV/JSON/report | exists: `runexport.go` (`ExportRunsCSV/JSON/Report`) |
| 6a. Desktop notification on finish | exists: `notify.go`, called in `transfer.go` |
| **1. Relay speed test** | **missing** |
| **6b. Open received folder** | **missing** (`OpenExportFolder` only opens the export folder) |
| 3b. "Saved X MB, ~Y s" card before sending | to verify in `TechniquePicker.tsx`; add only if absent |

## Global Constraints

- Never hard-code the relay IP/password; use the saved settings.
- UI strings go through `useT()` with keys in every locale file.
- Reply/UI language Vietnamese first, English second.

## Review Focus

- Relay unreachable or password wrong during the speed test: clear error, no hang (hard timeout 15 s).
- Speed test while a transfer is running: refuse, do not disturb the transfer.
- Open-folder path that no longer exists or contains spaces.

### Task 1: Relay speed test

**Files:** Create `croc-desktop/speedtest.go`, `speedtest_test.go`; modify `app.go` (method), `frontend/src/api.ts`, `frontend/src/views/RelayView.tsx` (or Settings), locales, bindings.

**Interfaces:**
- Produces: `type SpeedTestResult struct { RttMs []float64; RttMedianMs float64; Mbps float64; Bytes int64; DurationMs int64 }`, `func (a *App) RunSpeedTest() (SpeedTestResult, error)`.

- [ ] Test `TestSpeedTestMeasuresLocalRelay`: start a local relay (existing relay test helper), set settings to it, expect RTT median > 0 and Mbps > 0.
- [ ] Test `TestSpeedTestRefusedWhileTransferring` and `TestSpeedTestRelayDown` (error within 15 s).
- [ ] Run: `go test -run SpeedTest -count=1 .` Expected: FAIL (undefined).
- [ ] Implement: 5 TCP dials to the relay control port for RTT; throughput by sending a generated 4 MB incompressible file through the relay with an in-process receiver (same technique as the existing relay transfer test) and dividing bytes by duration. The number is one link figure (up and down share the same path on one machine), labelled "Tốc độ qua relay".
- [ ] Run tests, expect PASS; regenerate bindings; add button + result card (RTT, Mbps) with a small bar; vitest for the formatter.
- [ ] Commit.

### Task 2: Open received folder

**Files:** Modify `app.go` (+ small `openpath_windows.go`/`openpath_other.go` if `OpenExportFolder` helper is not reusable), `ReceiveView.tsx`, locales, bindings, `app_api_test.go`.

**Interfaces:** `func (a *App) OpenFolder(path string) error` (rejects non-existent or non-directory paths).

- [ ] Test `TestOpenFolderRejectsMissingPath` (path with spaces that does not exist returns error) — Run: expect FAIL then PASS after implementation.
- [ ] Implement by reusing the helper behind `OpenExportFolder`.
- [ ] Add an "Mở thư mục" button on the Receive view's finished state; commit.

### Task 3: Pre-send savings card (conditional)

- [ ] Inspect `TechniquePicker.tsx`/Auto output; if it already shows estimated saved bytes and time, mark done in this plan and skip. Otherwise add a card from `analyze()` data: original size, estimated wire size, estimated time at the measured link speed.

### Final

- [ ] `go vet`, full `go test -count=1 .`, `npm --prefix frontend test`, `graphify update .`, build with `scripts\release.ps1`, push when the user asks.
