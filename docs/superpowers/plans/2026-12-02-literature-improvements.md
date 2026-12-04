# Literature-Inspired Controller Improvements Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans (inline, the user's chosen style) to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Apply three techniques from ACE (Krintz & Sucu 2006), Dolev et al. 2016 and Peñaranda et al. 2024 to the croc adaptive-compression controller, and measure each one against the current build.

**Architecture:** All changes live in `third_party/croc/src/compress/` (controller + one new entropy helper), are first evaluated offline in `bench/oracle` (serial vs pipeline model), and only kept if the real benchmark (`bench/run`) shows no loss on homogeneous data and a gain somewhere. Wire format, feature negotiation and stock-croc compatibility are unchanged.

**Tech Stack:** Go (separate module `third_party/croc`, app module `croc-desktop`), klauspost/compress, existing `bench/` tools (proxy, datasets, run, oracle).

**Spec:** `docs/oracle-regret-findings.md` (section "Cập nhật 2026-12-02") and the literature summary in this conversation: ACE sections 3-4 (probe back-off, pipeline model), Dolev §1.2.5 (entropy between blocks), MDPI Sensors 24(14):4649 §4.4-4.5 (codec/level by network speed).

## Global Constraints

- No git history exists: before editing any file, copy it to `.superpowers/sdd/2026-12-02-literature-improvements/backup/<name>` so any task can be reverted.
- `croc.go` and `hooks.go` are CRLF: edit with the Edit tool, never `gofmt -w` on them. `compress/*.go` are LF.
- Chunk size stays 32 KiB; frame header stays 1 byte; stock croc 11.5.4 interop must keep working (`cli_interop_test.go`).
- Each change is kept only if real benchmark data supports it; otherwise restore from backup and record "Ruling:" in the ledger `.superpowers/sdd/2026-12-02-literature-improvements/progress.md`.
- Baseline for comparison: `tools/croc-adaptive-relayfix.exe` plus the current source build (`bench/results/explore.csv` numbers: text/50 16.26 MB/s, log/50 31.46, alt/50 8.13, random equal to stock).
- Reply language Vietnamese; subagents (if any) Sonnet/Haiku only.

## Review Focus

- Tiny file (< 8 chunks): controller must not crash and must not add probes before the first measurement.
- All-zero data (entropy 0): must still be treated as compressible, not skipped by the entropy check.
- Pre-compressed data with entropy slightly below 8 (e.g. zip/jpeg ~7.95 bits): check must skip compression without ever sending a corrupt frame; decode must still round-trip.
- Data that switches random -> text mid-file: back-off must reset so compression resumes within a bounded number of chunks.
- Concurrent `Choose`/`Observe` from 4 connection goroutines: no data race (`go test -race`).

---

### Task 1: Probe back-off (ACE) and entropy pre-check (Dolev)

**Files:**
- Create: `third_party/croc/src/compress/entropy.go`, `third_party/croc/src/compress/entropy_test.go`
- Modify: `third_party/croc/src/compress/controller.go` (Config, `Choose`, `Observe`)
- Test: `third_party/croc/src/compress/controller_test.go`

**Interfaces:**
- Produces: `func Entropy(b []byte) float64` — order-0 Shannon entropy in bits per byte, range [0, 8]; `Config.EntropySkip float64` (default 7.9; chunks at or above it are treated as incompressible); `Config.ProbeBackoffMax int` (default 8; probe interval multiplier cap).
- Consumes: existing `Config`, `Controller.Choose() Codec`, `Controller.Observe(Observation)`. New method `func (c *Controller) ChooseFor(chunk []byte) Codec` that returns `CodecStored` without consulting probes when `Entropy(chunk) >= EntropySkip`, otherwise behaves as `Choose()`.

- [ ] **Step 1: Write failing tests**
  - `TestEntropyBounds`: `Entropy(make([]byte, 4096)) == 0`; 4096 bytes from `crypto/rand` is `> 7.9`; English-like text is between 3 and 6.
  - `TestChooseForSkipsHighEntropy`: controller with a slow link and a compressible history, `ChooseFor(randomChunk)` returns `CodecStored` and does not change the probe counter used by `Choose`.
  - `TestChooseForAllZerosStillCompresses`: slow link, `ChooseFor(zeros)` returns a non-stored codec.
  - `TestProbeBackoffGrowsThenResets`: feed N stored chunks with observations showing probes do not help; the number of chunks between probes strictly increases up to `ProbeEvery*ProbeBackoffMax`; one probe whose measured gain is positive resets the interval to `ProbeEvery`.
- [ ] **Step 2: Run to verify fail** — `go test ./src/compress/ -run "Entropy|ChooseFor|Backoff" -v` in `third_party/croc`; expect compile errors / FAIL.
- [ ] **Step 3: Implement** `Entropy` (256-bin histogram), `ChooseFor`, and a `probeInterval` field in `Controller` that multiplies by 2 (cap `ProbeBackoffMax`) after an unprofitable probe and resets after a profitable one. A probe is profitable when the probed codec's estimated cost is below stored cost after the observation.
- [ ] **Step 4: Run to verify pass** — `go test -race ./src/compress/` expect `ok`.
- [ ] **Step 5: Wire into `croc.go`** — in the `sendData` adaptive branch (around `croc.go:3950`) call `ChooseFor(chunk)` instead of `Choose()` (Edit tool, keep CRLF). Run `go test ./src/croc/ -run "Adaptive|Progress|HiRes"`; expect `ok`.
- [ ] **Step 6: Real benchmark** — build `tools/croc-adaptive-lit1.exe`; run `bench/run` with variants `base=../tools/croc-adaptive-relayfix.exe,lit1=../tools/croc-adaptive-lit1.exe`, rates 10,50,500, kinds text,log,random,zip,alt, reps 3, out `bench/results/lit1.csv`. Keep if random/zip/text/log are within 1% of base or better and alt is not worse; else restore from backup.

### Task 2: Pipeline cost model evaluated offline (ACE)

**Files:**
- Modify: `bench/oracle/sim.go` (add a pipeline-model `Replay` variant), `third_party/croc/src/compress/controller.go` (optional `Config.Pipeline bool`)
- Test: `bench/oracle/sim_test.go`, `third_party/croc/src/compress/controller_test.go`

**Interfaces:**
- Produces: `Config.Pipeline bool` (default false). When true the cost of codec k per raw byte is `max(1/speed_k, ratio_k/link)` and stored is `1/link`; when false it stays `1/speed_k + ratio_k/link`.
- Consumes: `oracle.Replay(chunks []Chunk, l Link, cfg compress.Config) Result`, `oracle.Profile`.

- [ ] **Step 1: Write failing tests**
  - `TestPipelineCostDisagreesWithSerial`: s2 speed 250 MB/s, ratio 0.5, link 200 MB/s. Serial: stored `1/200=0.005`, s2 `1/250+0.5/200=0.0065` → stored. Pipeline: s2 `max(0.004, 0.0025)=0.004` < stored 0.005 → s2. Assert `Choose()` returns `CodecStored` with `Pipeline=false` and `CodecS2` with `Pipeline=true` (seed the controller through `Observe` calls that produce exactly these speed/ratio/link values).
  - `TestControllerSerialModelUnchanged`: default config reproduces all existing choices (existing tests keep passing).
- [ ] **Step 2: Run to verify fail**, **Step 3: Implement** the `Pipeline` flag in the cost line of `Choose` only, **Step 4: Run** `go test -race ./src/compress/ ./bench/oracle/` expect `ok`.
- [ ] **Step 5: Offline evaluation** — run `bench/oraclecli` on text, log, alt, mixed at 10/50/500 Mbps for `Pipeline=false` vs `true`; save to `bench/results/oracle_pipeline.txt`. The simulator is serial per chunk, so first add a 4-lane variant (`ReplayLanes(chunks, l, cfg, lanes int)`) that lets up to `lanes` chunks compress concurrently and share one link; record that this is still a model, not a measurement.
- [ ] **Step 6: Real benchmark** only if the offline run predicts a gain of at least 3% on some dataset: build `tools/croc-adaptive-lit2.exe` with `Pipeline=true` as default, run as in Task 1 Step 6 into `bench/results/lit2.csv`, keep or restore per the Global Constraints.

### Task 3: Higher-ratio zstd levels at low bandwidth (MDPI, Dolev)

**Files:**
- Modify: `third_party/croc/src/compress/codec.go` (add `CodecZstdBest Codec = 4`, encoder `zstd.SpeedBetterCompression`, decoder unchanged), `controller.go` (candidate list), `third_party/croc/src/croc/croc.go` (`adaptiveFeaturesFor` feature string)
- Test: `third_party/croc/src/compress/codec_test.go`, `third_party/croc/src/croc/adaptive_test.go`

**Interfaces:**
- Produces: `CodecZstdBest` with value 4 and `String() == "zstd-best"`; round-trips through `EncodeChunk`/`DecodeChunk`; a new negotiated feature `adaptive-chunk-compression-v2` that is advertised only if the sender may use codec 4. A receiver that does not know codec 4 returns `ErrUnknownCodec`, so the sender must use codec 4 only when the receiver echoed `-v2`.
- Consumes: `DefaultConfig().Candidates`, `adaptiveFeaturesFor`.

- [ ] **Step 1: Write failing tests**
  - `TestZstdBestRoundTrip` (text and random inputs, assert `DecodeChunk(EncodeChunk(...)) == src` and for text `len(best) <= len(zstd)`).
  - `TestAdaptiveFallsBackWithoutV2`: sender with v2 against a receiver that echoes only v1 never emits codec 4 (assert on `CompressionStats`/codec mix).
  - `TestStockPeerStillWorks`: existing `cli_interop_test.go` interop with `tools/croc11.exe` still passes.
- [ ] **Step 2-4:** run fail, implement, run pass (`go test -race ./src/compress/ ./src/croc/ -run "Adaptive|ZstdBest|Interop"`).
- [ ] **Step 5: Real benchmark** at 1, 10, 50 Mbps on text, log, alt (reps 3) into `bench/results/lit3.csv`; keep only if at least one low-bandwidth cell improves by 5% or more over lit1 and no cell loses more than 1%. Otherwise remove codec 4 from candidates (keep the wire constant reserved) and record the ruling.

### Task 4: Wrap-up

**Files:**
- Modify: `docs/oracle-regret-findings.md`, `docs/report-benchmark.md`, ledger `.superpowers/sdd/2026-12-02-literature-improvements/progress.md`
- Rebuild: `croc-desktop.exe`, `tools/croc-adaptive.exe`

- [ ] **Step 1:** Run `go test ./src/compress/ ./src/comm/ ./src/tcp/ ./src/croc/` in `third_party/croc` (4 known environment-only failures in `src/croc`: TestCrocReadme, TestCrocSymlink, TestReceiveStdinNamedFileCollision, TestReceiveTextArtifactDoesNotPromptOrRename; any other failure blocks the task).
- [ ] **Step 2:** Add a "Literature" section to the findings doc: for each technique, kept or dropped with the measured numbers and the source paper; state that the IEEE 7536520 paper was not readable.
- [ ] **Step 3:** Rebuild `croc-desktop.exe` (`go build -o croc-desktop.exe .` in `croc-desktop`), `graphify update .`.
- [ ] **Step 4:** Final message lists "Rulings I made" and "Deferred minors".
