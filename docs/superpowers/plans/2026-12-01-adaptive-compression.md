# Adaptive Chunk Compression Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Per-chunk adaptive compression in the vendored croc v11.5.4 that is faster than stock croc across link speeds, with a wire-level benchmark proving it.

**Architecture:** A pure `Controller` picks a codec per 32 KiB chunk from measured compress speed, ratio and link rate. A 1-byte codec header frames each chunk when both peers advertise a new capability; otherwise the legacy path runs unchanged. A throttling TCP proxy and dataset generator measure end-to-end time.

**Tech Stack:** Go 1.27, `github.com/klauspost/compress` (s2, zstd), Wails v3 GUI (TypeScript frontend).

**Spec:** `docs/superpowers/specs/2026-12-01-adaptive-compression-design.md`

Paths are relative to `croc-desktop/` unless noted. `CROC = third_party/croc/src`.

## Global Constraints

- Vendored croc stays v11.5.4; its existing patch (`patches/croc-desktop.patch`) must still apply to the changed files.
- Chunk size stays `models.TCP_BUFFER_SIZE/2` = 32768 bytes.
- Peer without the new capability gets bit-identical legacy behavior (`HuffmanOnly`, per-file `IsCompressed`).
- No new module dependency beyond `github.com/klauspost/compress`.
- Benchmark throttling counts bytes on the wire, never raw file bytes.
- Disk: test data lives on `D:\croc-test` (C: is nearly full).

## Review Focus

- Empty file / file smaller than one chunk: must transfer and match hash.
- Compressible head, random tail (and reverse): codec choice changes mid-file, output hash matches.
- Peer is stock croc 11.5.4 (`CROC_TEST_CLI`): transfer succeeds, legacy path used.
- Corrupt or unknown codec byte on receive: error, no panic, no unbounded allocation.
- Link rate estimate is zero or unmeasured at start: must default to a sane codec, not divide by zero.

---

### Task 1: Benchmark harness (baseline first, no croc changes)

**Files:**
- Create: `bench/proxy/proxy.go`, `bench/proxy/proxy_test.go`
- Create: `bench/datasets/gen.go`
- Create: `bench/run/main.go`

**Interfaces:**
- Produces: `proxy.New(listen, upstream string, bytesPerSec int64) (*Proxy, error)`; `(*Proxy).Close() error`; `(*Proxy).WireBytes() int64`.
- Produces: `datasets.Generate(dir string, kind Kind, size int64) (path string, err error)` with `Kind` in `Text, Log, Random, ZipStored, MixedHalfHalf`.
- Produces: `bench/run` CLI: `-croc <exe> -rates 1,10,50,500 -kinds all -reps 3 -out results.csv`, columns `kind,rate_mbps,mode,rep,seconds,wire_bytes,hash_ok`.

- [ ] **Step 1: Failing test** `TestProxyLimitsWireRate`: send 4 MiB through `proxy.New(.., 1<<20)` and assert elapsed within 3.2 to 5.0 s and `WireBytes()` within 1% of 4 MiB.
- [ ] **Step 2:** Run `go test ./bench/proxy -run TestProxyLimitsWireRate -v`; expect FAIL (undefined).
- [ ] **Step 3:** Implement the proxy as a token-bucket copy loop in each direction (`golang.org/x/time/rate` is already a croc dependency).
- [ ] **Step 4:** Test passes.
- [ ] **Step 5:** Implement `datasets.Generate`; `Text` and `Log` from repeated word lists, `Random` via `crypto/rand`, `ZipStored` via `archive/zip` with `Store`, `MixedHalfHalf` first half text, second half random. Test `TestGenerateSizes` asserts exact byte length for each kind.
- [ ] **Step 6:** Implement `bench/run`: start a local croc relay, put the proxy in front of it, run sender and receiver with the given `-croc` binary, compare SHA-256, append CSV. Modes: `default`, `no-compress`.
- [ ] **Step 7:** Run baseline with stock `tools\croc11.exe` on 100 MiB per kind at 1, 10, 50, 500 Mbps; save `bench/results/baseline.csv`. Expected: every row `hash_ok=true`.
- [ ] **Step 8:** Commit `feat(bench): wire-level throttling proxy and baseline benchmark`.

### Task 2: Codec package

**Files:**
- Create: `CROC/compress/codec.go`, `CROC/compress/codec_test.go`
- Modify: `go.mod` (only if klauspost/compress is not yet a direct requirement)

**Interfaces:**
- Produces: `type Codec byte` with `CodecStored=0, CodecHuffman=1, CodecS2=2, CodecZstd=3`.
- Produces: `func EncodeChunk(codec Codec, dst, src []byte) []byte` returns `[codec byte][payload]`.
- Produces: `func DecodeChunk(dst, frame []byte, maxOut int64) ([]byte, error)`; unknown codec byte returns `ErrUnknownCodec`; output over `maxOut` returns `ErrDecompressedSizeExceeded`.

- [ ] **Step 1: Failing tests** in `codec_test.go`: `TestRoundTripAllCodecs` (empty, 1 byte, 32776 bytes of text and of random, for every codec), `TestDecodeUnknownCodec`, `TestDecodeRespectsMaxOut`, `TestHuffmanFrameMatchesLegacy` (payload of `CodecHuffman` equals existing `CompressTo` output).
- [ ] **Step 2:** `go test ./third_party/croc/src/compress -v` expects FAIL.
- [ ] **Step 3:** Implement with pooled `s2.Writer`/`zstd.Encoder` (`zstd.SpeedFastest`, single goroutine) and `zstd.Decoder` with `WithDecoderMaxMemory`; keep the existing flate functions untouched.
- [ ] **Step 4:** Tests pass. Commit `feat(compress): multi-codec chunk framing`.

### Task 3: Controller (pure logic)

**Files:**
- Create: `CROC/compress/controller.go`, `CROC/compress/controller_test.go`

**Interfaces:**
- Consumes: `Codec` from Task 2.
- Produces: `type Config struct{ Candidates []Codec; ProbeEvery int; Alpha float64 }`; `DefaultConfig() Config` (`Candidates: S2, Zstd, Huffman`, `ProbeEvery: 64`, `Alpha: 0.2`).
- Produces: `type Observation struct{ Codec Codec; RawBytes, WireBytes int; CompressDur, SendDur time.Duration }`.
- Produces: `func NewController(Config) *Controller`; `(*Controller).Choose() Codec`; `(*Controller).Observe(Observation)`; `(*Controller).Stats() Stats` where `Stats{ RawBytes, WireBytes int64; PerCodec map[Codec]int64 }`.
- Rule: choose the codec minimizing `1/C_k + r_k/L`; `CodecStored` is `1/L`. Before any link-rate sample, return `CodecS2`.

- [ ] **Step 1: Failing table tests:** `TestChooseSlowLinkCompressible` (L = 1 MB/s, r_zstd = 0.3, C_zstd = 300 MB/s -> Zstd), `TestChooseFastLinkStored` (L = 2 GB/s -> Stored), `TestChooseIncompressibleStored` (r = 1.0 -> Stored), `TestProbeAfterStoredRun` (after `ProbeEvery` stored chunks `Choose` returns a candidate once), `TestNoLinkSampleDefaultsS2`, `TestZeroDurationsNoDivideByZero`.
- [ ] **Step 2:** Run, expect FAIL. **Step 3:** Implement with EWMA state per codec. **Step 4:** Pass. Commit `feat(compress): adaptive codec controller`.

### Task 4: Wire framing and capability negotiation in croc

**Files:**
- Modify: `CROC/croc/croc.go` (`sendData` ~3830-3909, `receiveData` ~3649-3700, `currentFileUsesCompression` 1393-1405)
- Modify: `CROC/croc/file_manifest.go` (add capability field next to `NoCompress json:"nc"`)
- Modify: `patches/croc-desktop.patch` (regenerate with `scripts` helper if present)
- Test: `CROC/croc/adaptive_test.go`; reuse `cli_interop_test.go`

**Interfaces:**
- Consumes: `compress.EncodeChunk`, `compress.DecodeChunk`, `Controller`.
- Produces: field `peerAdaptiveCompression bool` set the same way as `peerPerFileCompression` (executor reads how that one is set and mirrors it); manifest key `"ac"`.
- Produces: `func (c *Client) CompressionStats() compress.Stats` for Task 5.

- [ ] **Step 1: Failing tests:** `TestAdaptiveTransferHashMatches` (in-process sender and receiver, mixed head/tail file from `datasets`), `TestLegacyPeerUsesHuffman` (peer without `ac`: bytes on the wire decode with the old `Decompress`), `TestEmptyAndTinyFile`, `TestReceiverRejectsUnknownCodec`.
- [ ] **Step 2:** Run, expect FAIL.
- [ ] **Step 3:** In `sendData`, when both sides advertise `ac`: call `ctrl.Choose()`, time the compress and the `dataConn.Send`, call `ctrl.Observe`. The framed payload is encrypted as today. Keep the legacy branch untouched.
- [ ] **Step 4:** In `receiveData`, when `ac`: `DecodeChunk` with `maxDecompressedChunkSize`.
- [ ] **Step 5:** `go test ./third_party/croc/src/croc -run Adaptive -v` passes; then run `TestOfficialCLIInterop/desktop-send-file` and `desktop-receive-file` with `CROC_TEST_CLI=tools\croc11.exe` (text tests failed before this change; do not treat them as regressions).
- [ ] **Step 6:** Commit `feat(croc): per-chunk adaptive compression with stock-croc fallback`.

### Task 5: Stats in the GUI

**Files:**
- Modify: `app.go` (expose stats in the existing transfer-progress event), `frontend/src/` Send and Receive views (locate by searching for the progress component)
- Test: `app_api_test.go`

**Interfaces:**
- Consumes: `(*Client).CompressionStats()`.
- Produces: progress payload fields `rawBytes`, `wireBytes`, `codecMix map[string]int64`; UI line "Saved X% on the wire".

- [ ] **Step 1:** Failing Go test `TestProgressIncludesCompressionStats`. **Step 2:** Run, FAIL. **Step 3:** Implement. **Step 4:** Pass; `npm run build` in `frontend` succeeds. **Step 5:** Verify the UI with the Playwright MCP `browser_snapshot` against `wails3 dev` or the built frontend. Commit `feat(gui): show compression savings`.

### Task 6: Full benchmark and report

**Files:**
- Create: `bench/results/adaptive.csv`, `docs/report-benchmark.md`

- [ ] **Step 1:** Build croc with Task 4 (`go build -o tools/croc-adaptive.exe`). **Step 2:** Run `bench/run` for modes `default`, `no-compress`, `adaptive`, 3 reps, all kinds, rates 1/10/50/500 Mbps and unthrottled. **Step 3:** Acceptance: all `hash_ok=true`; on `Random` and `ZipStored`, adaptive within 5% of `no-compress`; on `Text` and `Log` at 1 and 10 Mbps, adaptive faster than default. If an acceptance line fails, record it in the report, do not hide it. **Step 4:** Write the report with tables, method, and the stated limitation (simulated network, one machine). Commit `docs: benchmark report`.

---

## Self-review

- Spec coverage: goals 1-2 Tasks 2-3, goal 3 Task 4, goal 4 Tasks 1 and 6, goal 5 Task 5.
- Types: `Codec`, `Controller`, `Observation`, `Stats` named identically across Tasks 2-5.
- Unverified assumptions flagged for the executor: klauspost/compress already in `go.mod`; exact place `peerPerFileCompression` is set; frontend file names for Task 5.
