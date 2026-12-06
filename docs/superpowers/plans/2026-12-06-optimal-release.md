# Optimal Release Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Remove the failures the user actually hit (dead local relay, cold-Tailnet receive, misleading errors, wrong Auto reason under an upload limit), restore a green Go suite, and make releasing one command.

**Architecture:** Backend checks and messages live in `croc-desktop/*.go` (preflight before a transfer starts, a connecting watchdog in `transferManager`, an honest reason in `decideTechnique`). The frontend only renders typed errors with one-click actions. Release is a PowerShell script reusing the Taskfile production flags.

**Tech Stack:** Go (Wails v3 app, croc fork in `third_party/croc`), React/TypeScript (`frontend/src`), vitest, PowerShell.

**Spec:** none written; the requirements are the observed failures in this session: `docs/auto-technique-evaluation.md` (limits), the user's logs of 5/12/2026 (relay refused at 127.0.0.1:9009; receiver "connecting" 24 s then dropping; "already in progress"), and the run records showing the upload limit counts raw bytes.

## Global Constraints

- Reply and UI strings in Vietnamese with English parity in `frontend/src/i18n/locales/{vi,en}.json` (keys identical, enforced by the i18n test).
- Never edit `third_party/croc` unless a task says so; none does.
- Never overwrite a user's saved settings silently: changing `relayAddress` happens only on an explicit click.
- Never cancel a transfer the screen shows as running (existing rule in `startRecovering.ts`).
- Tests first: every behaviour change has a test that fails before the code.
- Files stay LF in the working copy; run `npx prettier --write` on touched frontend files; `gofmt -l` clean.
- Commit per task with the `Co-Authored-By: Claude Sonnet 5.5 <noreply@anthropic.com>` trailer. Push only when asked.
- Known baseline failures before Task 7: `TestHistoryAndLogsClear`, `TestTextTransfer`, `TestBuildHistoryItem`, `TestTextLimitBoundaryAndCleanup`, flaky `TestMonitorDuringFileTransfer`.

## Review Focus

- Relay set to `localhost`, `[::1]`, `127.0.0.1:PORT` with a non-default port while the local relay runs on another port: the check must compare the port, not only the host.
- Relay address with no port or spaces (`100.107.116.19`): preflight must not crash or block a valid public relay.
- Watchdog firing on a legitimate slow start (cold Tailnet 24 s) must not cancel a transfer that is about to connect: the budget must be longer than the warm-up and reset when the phase changes.
- User presses Cancel at the same moment the watchdog fires: exactly one terminal event, status `cancelled`.
- Upload limit set AND unthrottled history present: Auto must prefer the history estimate and say so.

---

### Task 1: Relay preflight (local relay not running)

**Files:**
- Create: `croc-desktop/relay_preflight.go`, `croc-desktop/relay_preflight_test.go`
- Modify: `croc-desktop/app.go` (`StartSendWith`, `StartReceive`), `frontend/src/views/SendView.tsx`, `frontend/src/views/ReceiveView.tsx`, `frontend/src/i18n/locales/{vi,en}.json`
- Test: `croc-desktop/relay_preflight_test.go`, `frontend/src/startRecovering.test.ts` (extend) or new `frontend/src/relayError.test.ts`

**Interfaces:**
- Produces: `func relayNotRunning(relayAddr string, localRunning bool, localPorts []string) bool` and the error string prefix `"relay-local-not-running"` returned by `StartSendWith`/`StartReceive`; frontend `isLocalRelayError(e: unknown): boolean` in `frontend/src/relayError.ts`.
- Consumes: `a.rm.state()` (`Running`, `Ports`), `a.settings.RelayAddress`.

- [ ] **Step 1: Write the failing Go tests** `TestRelayNotRunning`: `("127.0.0.1:9009", false, nil)` → true; `("localhost:9009", false, nil)` → true; `("[::1]:9009", false, nil)` → true; `("127.0.0.1:9009", true, []string{"9009","9010"})` → false; `("127.0.0.1:9100", true, []string{"9009"})` → true (wrong port); `("croc.schollz.com:9009", false, nil)` → false; `("100.107.116.19:9009", false, nil)` → false; `("", false, nil)` → false; `("127.0.0.1", false, nil)` → true.
- [ ] **Step 2: Run** `go test -run TestRelayNotRunning .` in `croc-desktop`. Expected: FAIL, `relayNotRunning` undefined.
- [ ] **Step 3: Implement** `relayNotRunning` with `net.SplitHostPort` (a bare host counts as port 9009) and a loopback test (`localhost`, `127.0.0.0/8`, `::1`).
- [ ] **Step 4: Wire it** at the top of `StartSendWith` and `StartReceive` (before `tryStart`): when true return `fmt.Errorf("relay-local-not-running: …")`. Test `TestStartSendFailsFastWhenLocalRelayDown` and `TestStartReceiveFailsFastWhenLocalRelayDown` using `newTestAppDefault()` with relay `127.0.0.1:1` and local relay off: error contains the prefix, returns in under 1 s, `IsTransferRunning()` is false.
- [ ] **Step 5: Frontend:** `isLocalRelayError` (message includes the prefix); in both views' `catch`, show `t("relay.localDown")` plus two buttons: "Bật relay" (switch to the Relay tab via the existing tab setter prop) and "Dùng relay công cộng" (`Backend.SaveSettings({...settings, relayAddress: DEFAULT_RELAY})`, then retry start). Add the keys `relay.localDown`, `relay.useLocal`, `relay.usePublic` to vi and en.
- [ ] **Step 6: Run** `go test -run 'RelayNotRunning|LocalRelayDown' .` and `npx vitest run` in `frontend`. Expected: PASS.
- [ ] **Step 7: Commit** `feat: fail fast with a fix when the local relay is not running`.

### Task 2: Honest transfer errors

**Files:**
- Modify: `croc-desktop/transfer.go` (`friendlyTransferError`), `croc-desktop/transfer_test.go` or `app_test.go`

**Interfaces:**
- Produces: `friendlyTransferError(msg string) string` additionally mapping connection failures.

- [ ] **Step 1: Failing test** `TestFriendlyTransferErrorNetwork` table: raw `"relay connection failed: could not connect to 127.0.0.1:9009: … connectex: No connection could be made because the target machine actively refused it."` → contains "relay" and "không" is NOT required; assert it does NOT contain "double-check the code" and contains the relay address; raw `"could not secure channel: …i/o timeout"` and `"… EOF"` → text says the connection dropped and suggests retrying/checking the relay, not the code; raw `"could not secure channel: pake…password"` stays the existing code hint.
- [ ] **Step 2: Run** `go test -run TestFriendlyTransferErrorNetwork .` → FAIL.
- [ ] **Step 3: Implement** the new cases before the existing `could not secure channel` case; keep every existing mapping and test.
- [ ] **Step 4: Run** `go test -run 'Friendly|Transfer' .` → PASS.
- [ ] **Step 5: Commit** `fix: connection failures no longer tell the user to re-check the code`.

### Task 3: Connecting watchdog

**Files:**
- Modify: `croc-desktop/transfer.go` (hooks `OnStateChange`, `tryStart`, `finish`), `croc-desktop/cancel_receive_test.go`
- Test: `croc-desktop/cancel_receive_test.go`

**Interfaces:**
- Produces: package var `connectingBudget = 90 * time.Second` (a var so tests shorten it); on expiry the transfer ends with status `error` and message `"Không kết nối được tới relay sau 90 giây …"` via `friendlyTransferError` path (new prefix `connect-timeout`).

- [ ] **Step 1: Failing tests:** (a) `TestConnectingWatchdogEndsStuckReceive`: blackhole relay, `connectingBudget = 2*time.Second`, `StartReceive`; within 6 s an error event arrives containing the timeout text and `IsTransferRunning()` is false. (b) `TestWatchdogResetsWhenPhaseAdvances`: a transfer that reaches `waiting` (sender with working relay) is not ended by a 2 s budget. (c) `TestWatchdogAndCancelRace`: cancel at the budget boundary yields one terminal event, `cancelled`.
- [ ] **Step 2: Run** them → FAIL.
- [ ] **Step 3: Implement:** when state `connecting` is emitted, start a timer; any later state change or `finish` stops it; on fire call `cancelTransfer()` after setting `t.timedOut = true`, and `finish` maps `timedOut` (unless `cancelRequested` was set by the user first) to the error status.
- [ ] **Step 4: Run** `go test -run 'Watchdog|CancelReceive' -count=1 .` → PASS.
- [ ] **Step 5: Commit** `feat: a receive stuck connecting ends with a clear error after 90 s`.

### Task 4: Tailnet warm-up

**Files:**
- Modify: `croc-desktop/tailnet.go` (new `warm`), `croc-desktop/app.go` (`StartReceive`, `StartSendWith`), `frontend/src/useTransfer.ts` (phase label), `frontend/src/i18n/locales/{vi,en}.json`
- Test: `croc-desktop/tailnet_test.go`, `croc-desktop/cancel_receive_test.go`

**Interfaces:**
- Produces: `func (m *tailnetManager) warm(ctx context.Context, addr string, budget time.Duration) error` (dials `addr` through the node with 3 s attempts until success or budget; closes each probe connection) and a transfer state string `"tailnet-warming"` emitted via `eventState`.
- Consumes: `isTailnetAddr`, `tailnetNode.Dial`.

- [ ] **Step 1: Failing tests:** `TestWarmSucceedsAfterColdDials` (fake node whose first 2 dials block until ctx ends, third succeeds → `warm` returns nil, node saw 3 dials); `TestWarmGivesUpAtBudget`; `TestWarmHonoursCancel` (ctx cancelled → returns promptly with `context.Canceled`); `TestReceiveEmitsWarmingForTailnetRelay` (hanging node, relay `100.64.0.9:9009`: states include `tailnet-warming` before `connecting`).
- [ ] **Step 2: Run** `go test -run 'Warm' .` → FAIL.
- [ ] **Step 3: Implement** `warm`; call it in `StartReceive`/`StartSendWith` only when the relay is a tailnet address and the node is online, inside the transfer goroutine so Cancel works. `connectingBudget` (Task 3) starts after warm-up ends.
- [ ] **Step 4: Frontend:** `TransferStateName` gains `"tailnet-warming"`; `StatusCard` shows `t("status.tailnetWarming")` ("Đang thiết lập đường Tailnet…"). Add keys in both locales.
- [ ] **Step 5: Run** `go test -run 'Warm|Tailnet' -count=1 .` and `npx vitest run` → PASS.
- [ ] **Step 6: Commit** `feat: warm the tailnet path before a transfer and say so`.

### Task 5: Auto reason under an upload limit

**Files:**
- Modify: `croc-desktop/autotech_link.go` (`estimateLink`), `croc-desktop/autotech_decide.go` (`decideTechnique`), `croc-desktop/autotech_link_test.go`, `croc-desktop/autotech_decide_test.go`

**Interfaces:**
- Produces: `estimateLink` keeps its signature; with an upload limit set it now prefers unthrottled history (`RateLimitMbps == 0`) and only falls back to the limit, returning source `"giới hạn upload (tính trên dữ liệu gốc)"`; `decideTechnique` appends the sentence "Giới hạn upload tính trên dữ liệu gốc nên nén không rút ngắn thời gian; chọn cách nhẹ CPU." when `linkKnown` came from the limit and no history exists, and then returns `cheapSet()`.

- [ ] **Step 1: Failing tests:** limit `2m` and no history → source contains "dữ liệu gốc" and `decideTechnique` returns the cheap set with that sentence; limit `2m` plus 3 unthrottled completed runs through the same relay → estimate equals the fastest run, source `"lần gửi trước"`; existing no-limit tests unchanged.
- [ ] **Step 2: Run** `go test -run 'Autotech|EstimateLink|Decide' .` → FAIL.
- [ ] **Step 3: Implement** as specified. Update the existing test that expected 2 MB/s from `"2m"` to the new reason text (the behaviour change is intended and noted in the commit).
- [ ] **Step 4: Run** `go test -run 'Autotech|EstimateLink|Decide' -count=1 .` and the eval smoke `AUTOEVAL=1 AUTOEVAL_FILES=json AUTOEVAL_RATES=10 AUTOEVAL_REPS=1 AUTOEVAL_OUT=bench/results/smoke go test -run TestAutoEval .` (no limit set there, result must still pick `toi-uu`). Delete `bench/results/smoke-*`.
- [ ] **Step 5: Commit** `fix: Auto no longer treats a raw-byte upload limit as the wire speed`.

### Task 5b: Survey result — per-file technique (done, read-only)

Finding (code read 2026-12-06): `AnalyzeForTechnique` (`autotech.go:23`) takes ONE sample over all paths (`sampleData`, `autotech_sample.go:52`) and returns ONE `Technique` for the whole send. Inside that send, `Adaptive` already chooses the codec per chunk (`chooseCodecEntropy`, `croc.go:466`; entropy-skip sends incompressible chunks stored). So a folder mixing `.log` and `.mp4` is already handled per chunk; only the cost-model switches (`Pipeline`, `Backoff`, `ZstdBest`) are shared.

Ruling: do not split techniques per file group. The remaining gain is unmeasured and would need a new eval matrix (mixed-folder cells). Revisit only if Task 5d shows a mixed-folder loss.

### Task 5c: Sturdier link estimate

**Files:**
- Modify: `croc-desktop/autotech_link.go` (`estimateLink`), `croc-desktop/autotech_link_test.go`

**Interfaces:**
- Produces: `estimateLink` keeps its signature; history estimate becomes the median of the last 5 unthrottled completed runs via the same relay that moved at least 4 MiB (shorter runs are startup-dominated), instead of the fastest one.

- [ ] **Step 1: Failing tests:** runs of 10, 2, 2, 2, 2 MB/s → estimate 2 MB/s (was 10); a run under 4 MiB is ignored; fewer than 3 qualifying runs → fall back to the fastest of those (documented in the reason text).
- [ ] **Step 2: Run** `go test -run EstimateLink .` → FAIL.
- [ ] **Step 3: Implement** the median filter; update the existing test that expects "fastest".
- [ ] **Step 4: Run** `go test -run 'EstimateLink|Decide|Autotech' -count=1 .` → PASS.
- [ ] **Step 5: Commit** `fix: link estimate uses the median of recent runs, not the best one`.

### Task 5d: Re-measure the one failing eval cell

**Files:**
- Modify: `docs/auto-technique-evaluation.md`, `bench/results/autoeval3-{runs,choices}.csv`

- [ ] **Step 1:** run `AUTOEVAL=1 AUTOEVAL_FILES=am-thanh AUTOEVAL_RATES=100 AUTOEVAL_REPS=10 AUTOEVAL_OUT=bench/results/autoeval3 go test -run TestAutoEval -v -timeout 1h .` with nothing else running on the machine.
- [ ] **Step 2:** `go run ./bench/autoeval/report bench/results/autoeval1 bench/results/autoeval2 bench/results/autoeval3`. Expected: the cell either passes (previous 8% was noise) or is confirmed as a real cost.
- [ ] **Step 3:** if confirmed, add a rule in `decideTechnique` (fast link and low-compressibility class → `croc-goc` set) with a test first; if not, record the 10-rep result in the document's limitations.
- [ ] **Step 4: Commit** `docs: re-measure the audio cell at 100 Mbit/s with 10 reps`.

### Task 6: One-command release

**Files:**
- Create: `croc-desktop/scripts/release.ps1`
- Modify: `croc-desktop/README.md` (release section)

**Interfaces:**
- Produces: `powershell -File scripts\release.ps1 -Version 0.3.3` which: fails if the git tree is dirty outside `release/`; runs `npm --prefix frontend run build`; `go build` with the Taskfile production flags and `-X main.AppVersion=$Version`; copies to `..\release\croc-desktop.exe`; launches it for 6 s and fails if it exited or `strings` lacks the version; prints the size; does NOT commit or push.

- [ ] **Step 1: Write the script** with `$ErrorActionPreference = "Stop"` and the checks above.
- [ ] **Step 2: Run** it with `-Version 0.0.0-test` against a copy path (`-OutDir $env:TEMP\rel-test`) → Expected: exit 0, exe starts, version found; then run with a dirty tree → Expected: non-zero exit with a clear message.
- [ ] **Step 3: Document** in the README and commit `chore: one-command release script`.

### Task 7: Green Go suite

**Files:**
- Modify: the failing tests or the code they expose; decided per cause below
- Test: `croc-desktop/*_test.go`

- [ ] **Step 1: Diagnose each of the five failures** (`go test -run '<Name>' -count=3 -v .`), recording for each: passes alone or not, error text, cause. Use superpowers:systematic-debugging; do not patch symptoms.
- [ ] **Step 2: For each cause** decide in the ledger: real bug (fix code, test RED→GREEN), stale test (update with reason), or environment/flaky (remove the shared-state or port clash that makes it flaky; if it needs the public relay or network, gate it with a skip and say so).
- [ ] **Step 3: Run** `go test ./... -count=1` twice. Expected: both runs fully PASS.
- [ ] **Step 4: Commit** `test: fix the five failing Go tests (causes in the commit body)`.

### Task 8: Final check and release build

- [ ] **Step 1:** `go test ./... -count=1`, `npx tsc --noEmit`, `npx eslint src`, `npx prettier --check src`, `npx vitest run`. Expected: all green.
- [ ] **Step 2:** `graphify update .` in `croc-desktop`.
- [ ] **Step 3:** `scripts\release.ps1 -Version 0.4.0`; manual smoke on this machine: local relay off → Send shows the Task 1 message; relay on → a file sends.
- [ ] **Step 4:** one fresh Sonnet reviewer over the branch (`review-package`), fix Critical/Important only, RED→GREEN.
- [ ] **Step 5:** commit the release; push only on the user's word.

## Not in this plan (and why)

- Quick bandwidth probe at the first send: the croc relay has no echo/measure mode, so a probe needs a receiver or a protocol change. Unknown speed already defaults to `toi-uu`, which passed 25/26 cells at 1 and 10 Mbit/s.
- Per-file technique in multi-file sends: see Task 5b; codecs already adapt per chunk.
- Candidates for a later plan (need design, not verified): ETA preview in the Send tab from the link estimate; relay failover list with health check (extends Task 1); feeding measured wire throughput to the controller mid-transfer to flip `Pipeline`.
- CI: the repo root has no `.github/workflows`; adding it is a separate decision (public repo cost, secrets).
- New codecs or protocol changes: the measured gap to the best preset is within noise at 1–10 Mbit/s.
