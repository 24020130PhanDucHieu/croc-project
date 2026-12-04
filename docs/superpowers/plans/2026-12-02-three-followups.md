# Three follow-ups: rebuild GUI, fix stuck-in-stored on alternating data, fix relay early-room read

> **For agentic workers:** superpowers:executing-plans (inline, sequential), TDD for code, checkbox steps. Approved by the user ("làm tuần tự cả ba cho tôi được không").

## Part 1: rebuild the GUI
- [ ] `npm run build` in `croc-desktop/frontend`, then `go build -o croc-desktop.exe .` in `croc-desktop`; `go test .` interop file tests still pass; report that the UI was not eyeballed (desktop window).

## Part 2: controller stuck in stored / stale per-codec stats (alternating data)
**Evidence:** findings doc section 1: alt regret 12-32%; at 10-50 Mbps the controller sends 129-257 of 512 chunks stored (text included) because it only probes after `ProbeEvery = 64` consecutive stored chunks while a block is 32 chunks, and only the used codec's stats are refreshed.
**Design:** `ProbeEvery` becomes "explore every N chunks regardless of mode" (default 16): the explored chunk uses the candidate whose stats are oldest (round robin), so every candidate is refreshed and stored mode cannot persist for more than N chunks.
**Files:** `third_party/croc/src/compress/controller.go`, `controller_test.go`.
- [ ] Failing test `TestAlternatingBlocksStayOnBestCodec`: 512 chunks, 32 text / 32 random blocks, true ratios text {huffman .6, s2 .475, zstd .34}, random all 1.0, encode speeds {huffman 504e6, s2 431e6, zstd 183e6}, link 1.25e6 B/s; after the first full cycle, at least 70% of text-block chunks use zstd.
- [ ] Failing test `TestExploreRotatesThroughCandidates`: with `ProbeEvery = 4` and primed stats, 12 consecutive chunks include each candidate at least once.
- [ ] Update `TestProbeAfterStoredRun` semantics only if needed (explore every N regardless of mode); whole compress suite passes.
- [ ] Re-run `bench/oraclecli` (all kinds, sizes 0.25,16, buffers 0,262144) -> `bench/results/oracle_after_explore.txt`; report alt/text/log/random regret before/after; random/zip must stay <= 1%.
- [ ] Rebuild binary, real benchmark on text, log, random at 10, 50 Mbps vs the previous binary (`tools/croc-adaptive.exe` saved as `croc-adaptive-estimator.exe`), 3 reps; no regression beyond noise.

## Part 3: relay early-room read (root cause found by the reviewer)
**Evidence:** `tcp.go:477-495`: the relay reads the pipelined room frame with a 5 ms deadline; `comm.go` `readWithDeadlineInto` shortens the body deadline to the same 5 ms and returns the partly filled buffer with the timeout; `tcp.go` swallows the timeout but decrypts the truncated buffer (`len(earlyRoom) > 0`), the handshake fails and the connection is closed (~3% of stock-croc handshakes).
**Design:** new `Comm.ReceiveEarly(early, full time.Time)`: the short deadline applies only to the arrival of the FIRST byte; once any byte arrived the rest of the frame is read with the full deadline. A timeout with zero bytes consumed leaves the stream intact. `tcp.go` uses it.
**Files:** `src/comm/comm.go`, `comm_test.go` (or new `early_test.go`), `src/tcp/tcp.go`.
- [ ] Failing tests in `comm`: `TestReceiveEarlyWaitsForSlowBody` (header sent, body 30 ms later, early=5 ms: full frame returned), `TestReceiveEarlySlowHeaderBytes` (3 header bytes, rest 30 ms later), `TestReceiveEarlyNoDataLeavesStreamIntact` (nothing for 20 ms: timeout error and nil bytes; a normal `Receive` afterwards gets the frame sent later).
- [ ] Implement; tests pass; `go test ./src/comm ./src/tcp` (the 1 pre-existing failure `TestWrongPassword` must stay the only failure).
- [ ] Measure: `bench/run` unlimited-rate tiny transfers, same count with the pre-fix relay binary (`croc-adaptive-estimator.exe`) and the fixed one; report failures per run. State the limit: only relays running the fixed build benefit (the public relay will not until it is upgraded); the client-side mitigation (retry) is not part of this plan.

## Global constraints
- `croc.go` / `hooks.go` stay CRLF; do not touch them in this plan. Check line endings of any other existing croc file before editing (`tcp.go`, `comm.go`).
- No git commits (zero-commit repo).
- Benchmark scratch data on `D:`; keep the machine awake (runner already does).
