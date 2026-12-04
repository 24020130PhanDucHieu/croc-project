# Deferred Minors Fix Plan

> **For agentic workers:** REQUIRED SUB-SKILL: superpowers:executing-plans (inline). Every fix is RED→GREEN.

**Goal:** Fix the 11 minor findings deferred by the final review of the Mission Control redesign (ledger `.superpowers/sdd/2026-12-03-mission-control/progress.md`, lines `Final: minor (deferred)`).

**Spec:** the reviewer's findings #3–#13 in that ledger; user request 2026-12-03 "sửa được hết các lỗi này không".

## Global Constraints
- Backup edited files to `.superpowers/sdd/2026-12-03-deferred-minors/backup/`.
- `croc.go`, `hooks.go`, `transfer.go`, `history.go`, `app.go` are CRLF: Edit tool only.
- No behaviour change beyond each fix; wire format unchanged.

## Tasks

### Task 1: Benchmark robustness (`benchmark.go`, `benchmark_test.go`)
- **#3:** on any early return after the sender started, `sender.Cancel()` then wait for `sendErr` (≤5 s). Test `TestCancelBenchmarkLeavesNoTempDir`: no `croc-desktop-bench-*` dir in `os.TempDir()` after cancel.
- **#4:** `startRelays(ctx, ports) error` collects bind errors and returns the first; `runBenchVariant` retries once with fresh ports. Test `TestStartRelaysReportsBusyPort`: a port already held by a listener → error.
- **#5:** `inDir(dir string, fn func() error) error` restores cwd via defer (also on panic) and fails if `Getwd` fails. Test `TestInDirRestoresAfterPanic`.
- **#6:** free the transfer slot and clear `bench.cancel` before emitting `bench:done`/`bench:error`. Test `TestBenchDoneFreesSlotFirst`: in the `bench:done` handler, `IsTransferRunning()` is false.

### Task 2: Accounting (`third_party/croc/src/croc/croc.go`, `transfer.go`)
- **#7:** sender `Observation.RawBytes` = file bytes (exclude the 8-byte position). Test `TestSenderRawBytesEqualsFileSize`.
- **#8:** history per-file totals keyed by file index (`FilesDone`) not name. Test `TestSummarySameNameTwoFolders`.
- **#9:** per file, subtract the `BytesDone` of the first event seen (resume offset) before computing bytes/s. Test `TestSummaryIgnoresResumedBytes`.

### Task 3: Frontend (`useTransfer.ts`, `TransferTopology.tsx`, `topology.ts`, `theme.ts`, `StatusBar.tsx`, `SettingsView.tsx`, `DashboardView.tsx`)
- **#8 (UI):** `toSample` keys file changes by `filesDone`, exported for tests. Test: same filename, `filesDone` 0→1 → `done` keeps growing.
- **#10:** `shouldAnimate({active, pps, hidden, onScreen, reduced})` pure helper; the rAF loop skips work while the container is not on screen (`offsetParent === null`) or the document is hidden. Test the helper.
- **#11a:** `normalizeTheme("") → "dark"` applied when Settings loads. Test.
- **#11b:** `createThemeSaver(get, save)` serialises saves so the last toggle wins. Test with deferred mocks: two calls → final saved theme = second.
- **#12:** `reloadOnState(state)` true for "cancelled"; Dashboard subscribes to `transfer:state`. Test the predicate.

### Task 4: `bench/summarize` (#13)
- Guard `len(recs) == 0`. Test `TestLiteratureRowsEmptyCSV`.

### Task 5: Verify
- `go test` targeted (app + croc fork adaptive tests), `vitest`, `tsc`, `eslint`, `prettier --check`; rebuild frontend + `croc-desktop.exe`; ledger; final message.
