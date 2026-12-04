# High-resolution clock fix for the adaptive controller

> **For agentic workers:** use superpowers:executing-plans (inline, sequential). Checkbox steps.

**Goal:** make the sender's compress and send timings accurate on Windows, verify the controller now compares codecs, and re-measure the adaptive benchmark column.

**Why:** Go's `time.Now` ticks at ~0.5 ms on this Windows machine; one 32 KiB encode takes ~12 µs, so most `CompressDur` samples read 0 and the controller's speed estimates are inflated/missing (see `docs/oracle-regret-findings.md` section 4). Approved by the user ("tôi đồng ý").

**Architecture:** a tiny timer in the `compress` package (`Tick() int64`, `Elapsed(int64) time.Duration`): QueryPerformanceCounter on Windows, monotonic `time` elsewhere. `sendData` uses it for the four timing points. A debug log line at the end of `Send` prints the codec mix so a benchmark run can verify the effect.

**Spec:** `docs/superpowers/specs/2026-12-01-adaptive-compression-design.md` (goal 2). Findings: `docs/oracle-regret-findings.md`.

## Global Constraints
- `croc.go` and `hooks.go` stay CRLF; new `.go` files may be LF. Never run `gofmt -w` on the two CRLF files without restoring CRLF afterwards.
- No protocol change; legacy peers unaffected.
- Scratch/benchmark data on `D:`.

## Review Focus
- A codec that really takes under one old tick still gets a non-zero `CompressDur` (no divide by zero downstream).
- `Tick`/`Elapsed` are safe when called concurrently from several `sendData` goroutines.
- Clock never goes backwards across `Elapsed`.

### Task 1: timer in the compress package
**Files:** create `third_party/croc/src/compress/clock_windows.go`, `clock_other.go`, `clock_test.go`.
**Interfaces — Produces:** `func Tick() int64`; `func Elapsed(since int64) time.Duration`.
- [ ] Failing test `TestElapsedResolvesShortWork`: 2000 timings of one s2 `EncodeChunk` of 32776 bytes; fewer than 5% read 0 and every reading is >= 0; `TestElapsedMonotonic`: 1000 successive `Elapsed(t0)` are non-decreasing.
- [ ] Run `go test ./src/compress -run Elapsed` in `third_party/croc`; expect FAIL (undefined).
- [ ] Implement (QPC on Windows; `time.Since(base)` elsewhere).
- [ ] Tests pass.

### Task 2: use it in sendData, log the mix
**Files:** modify `third_party/croc/src/croc/croc.go` (sendData timing lines; `Send`), test `third_party/croc/src/croc/hires_clock_test.go`.
- [ ] Failing test `TestSendLogsAdaptiveMix`: after `adaptiveTransfer` with a 2 MiB compressible file, a helper `adaptiveMixString(stats compress.Stats) string` returns `"stored=N huffman=N s2=N zstd=N"` with the sender's counts; assert the format and that the numbers sum to the raw chunks sent.
- [ ] Implement `adaptiveMixString`; in `sendData` replace the four `time.Now()/time.Since` timing points with `compress.Tick()/compress.Elapsed()`; in `Send`, `defer` a `log.Debugf("adaptive compression stats: raw=%d wire=%d mix=%s", ...)` when the controller exists.
- [ ] `go test ./src/croc -run 'Adaptive|LegacyPeer|EmptyAndTiny|ReceiverRejects|ProgressEvent|AdaptiveMix' -count=1`: PASS; confirm `croc.go` still CRLF (CR count equals line count).

### Task 3: runner captures the sender's mix
**Files:** modify `croc-desktop/bench/run/main.go`; test `bench/run/mix_test.go`.
**Produces:** `func parseMix(senderOutput string) string` (returns e.g. `0/12/40/450` as stored/huffman/s2/zstd, or `""`); CSV column `sender_mix`.
- [ ] Failing test `TestParseMix` (present line, absent line, last of several lines).
- [ ] Implement; capture the sender's combined output; add the column.

### Task 4: verify and re-measure
- [ ] Rebuild `tools/croc-adaptive.exe`. Run `bench/run` with `adaptive=..\tools\croc-adaptive.exe:--debug` on text and log at 10, 50, 500 Mbps, 3 reps, and the unmodified previous adaptive binary kept as `tools/croc-adaptive-old.exe` for a before/after comparison. Expected: all `hash_ok=true`; `sender_mix` populated.
- [ ] Record before/after throughput and codec mix in `docs/oracle-regret-findings.md` section 4 and update `docs/report-benchmark.md` where the adaptive column changed. State plainly if the effect is small.
