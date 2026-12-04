# Oracle, Regret and CPU Measurement Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans (chosen by the user earlier for this project). Steps use checkbox (`- [ ]`) syntax.

**Goal:** Measure how far the current controller is from an offline-optimal ("oracle") codec choice, and whether the CPU is the bottleneck on fast links, so the next design step (better controller, or parallel compression) is chosen from numbers.

**Architecture:** Two new tools under `croc-desktop/bench/`, no change to croc code. (1) `bench/oracle`: an offline simulator that encodes every 32 KiB chunk of a dataset with every codec once (real sizes, real encode times), then replays the real `compress.Controller` against a modelled link and compares total time with the oracle and with fixed-codec baselines. (2) CPU columns in `bench/run` so real transfers report CPU seconds per side.

**Tech Stack:** Go 1.27; the existing `compress` package (`EncodeChunk`, `Controller`, `Observation`); the existing `bench/datasets` generator.

**Spec:** `docs/superpowers/specs/2026-12-01-adaptive-compression-design.md` (goal 2: choose the codec that minimises time per byte). Followed by step 2 (not in this plan): richer controller, decided from these results.

## Global Constraints

- No edits to `third_party/croc` in this plan.
- Chunk size 32776 bytes (8-byte offset header + 32768), as croc sends it.
- The simulator must call the real `compress.NewController(...)`, `Choose()` and `Observe()`; it must not reimplement the controller.
- Scratch data on `D:` (C: is nearly full).
- Report numbers as measured; state the model assumptions next to every result.

## Review Focus

- Empty dataset / dataset smaller than one chunk: no panic, defined output.
- Link rate 0 (unlimited): no divide by zero; oracle equals fastest codec per chunk.
- Link buffer larger than the whole file: the controller sees `SendDur = 0` for every chunk; must not crash and the result must show the "optimistic link" weakness instead of hiding it.
- Encode-time noise: results must be repeatable within a few percent (median of repeats), otherwise regret is meaningless.
- A dataset where every codec expands data (random): oracle must pick stored and regret must be about 0.

---

### Task 1: Oracle and regret simulator

**Files:**
- Create: `bench/oracle/sim.go` (library: model + replay), `bench/oracle/sim_test.go`, `bench/oracle/main.go` (CLI)

**Interfaces:**
- Consumes: `compress.EncodeChunk(codec, dst, src) []byte`, `compress.NewController`, `(*Controller).Choose/Observe`, `compress.Observation`, `datasets.Generate`.
- Produces:
  - `type Chunk struct{ Raw int; Wire [4]int; Enc [4]time.Duration }` indexed by `compress.Codec` (0..3).
  - `func Profile(data []byte, repeats int) []Chunk` (median encode time over `repeats`).
  - `type Link struct{ BytesPerSec float64; BufferBytes int }` (0 rate = unlimited; fluid buffer: `Send` returns instantly while the queue is under `BufferBytes`, otherwise blocks until it fits).
  - `type Result struct{ Total time.Duration; Mix [4]int }`.
  - `func Oracle(chunks []Chunk, l Link) Result` (per chunk, the codec minimising `Enc + Wire/rate`, serial model).
  - `func Fixed(chunks []Chunk, l Link, c compress.Codec) Result`.
  - `func Replay(chunks []Chunk, l Link, cfg compress.Config) Result` (runs the real controller; `SendDur` from the link model).
  - CLI: `go run ./bench/oracle -kinds all -rates 1,10,50,500,0 -size 16 -buffer 0,262144 -repeats 5` prints, per kind x rate x buffer: oracle, controller, fixed-huffman, fixed-s2, fixed-zstd, stored, and `regret = controller/oracle - 1`.

- [ ] **Step 1: Failing tests** in `sim_test.go` (synthetic `Chunk` slices, no real encoding, so they are exact):
  - `TestOracleNeverWorseThanAnyFixed`: random chunk tables, `Oracle.Total <= Fixed(c).Total` for every codec.
  - `TestRandomDataRegretIsZero`: all `Wire == Raw`; controller total within 2% of oracle on a 1 MB/s link.
  - `TestEmptyAndTiny`: 0 and 1 chunks do not panic; empty total is 0.
  - `TestUnlimitedLinkNoDivideByZero`: rate 0 gives finite totals and `Oracle` picks the codec with the smallest `Enc`.
  - `TestBufferHidesLinkRate`: with `BufferBytes` larger than the data, every `Observation.SendDur` passed to the controller is 0 (assert via a recording hook) and `Replay` still returns.
- [ ] **Step 2:** `go test ./bench/oracle -v`; expect FAIL (undefined).
- [ ] **Step 3:** Implement `Profile`, `Oracle`, `Fixed`, `Replay`, `Link` in `sim.go`. Serial per-chunk model: `t += Enc[c]`, then `Send` of `Wire[c]` bytes advances the link queue; `SendDur` is the time `Send` blocks (0 while under the buffer).
- [ ] **Step 4:** Tests pass.
- [ ] **Step 5:** Implement `main.go`; run `go run ./bench/oracle -kinds all -rates 1,10,50,500,0 -size 16 -buffer 0,262144 -repeats 5 > bench/results/oracle.txt`. Expected: finishes in under 2 minutes; `random` and `zip` rows show regret about 0.
- [ ] **Step 6:** Run it twice; Expected: regret values agree within about 5 percentage points (otherwise raise `-repeats`).

### Task 2: CPU time per side in the transfer runner

**Files:**
- Modify: `bench/run/main.go` (`runOnce`, CSV header and row)
- Create: `bench/run/cpu_test.go`

**Interfaces:**
- Produces: CSV gains `send_cpu_s,recv_cpu_s` (user+system CPU seconds of the sender and receiver processes, from `cmd.ProcessState.UserTime()+SystemTime()`); `func cpuSeconds(ps *os.ProcessState) float64`.

- [ ] **Step 1: Failing test** `TestCPUSecondsOfBusyChild`: run `go env GOROOT` is too short, so spawn the test binary itself with a busy loop for about 200 ms and assert `cpuSeconds` is between 0.1 and 2; and `cpuSeconds(nil) == 0`.
- [ ] **Step 2:** `go test ./bench/run -run TestCPUSeconds -v`; expect FAIL.
- [ ] **Step 3:** Implement `cpuSeconds`; record both processes' CPU after `Wait`; extend `runOnce` to return them and write the two columns.
- [ ] **Step 4:** Test passes; `go vet ./bench/...`.
- [ ] **Step 5:** Run `go run ./bench/run -variants "stock=..\tools\croc11.exe,adaptive=..\tools\croc-adaptive.exe" -rates 500,0 -kinds text,log,random -reps 3 -secs 15 -out bench/results/cpu.csv`. Expected: all `hash_ok=true`; `send_cpu_s + recv_cpu_s` populated.

### Task 3: Findings

**Files:**
- Create: `docs/oracle-regret-findings.md`

- [ ] **Step 1:** From `oracle.txt` and `cpu.csv`, write one table of regret per kind x rate (buffer 0 and 262144) and one table of CPU utilisation (`cpu_s / wall_s`) per side at 500 Mbps and unlimited.
- [ ] **Step 2:** State, in numbers, which of these is true and say so plainly if none is: (a) regret is large for mixed or small files (then step 2 should improve the controller), (b) CPU utilisation is near one core on the sender at fast links with compressible data (then parallel compression is worth planning), (c) regret is already small (then the current controller is near-optimal and that is the finding).
- [ ] **Step 3:** List the model assumptions (serial per chunk, fluid buffer, link constant) and what the simulator cannot show (real TCP, wifi jitter, multi-connection sharing).

---

## Self-review

- Spec coverage: Task 1 answers "how far from optimal" (goal 2); Tasks 2 and 3 answer "is CPU the bottleneck" which decides parallel compression.
- Types: `Chunk`, `Link`, `Result`, `Oracle`, `Fixed`, `Replay` are named identically across the plan.
- Open assumption flagged for the executor: `compress.Codec` values are 0..3 (`CodecStored`..`CodecZstd`), so `[4]` arrays index directly.
