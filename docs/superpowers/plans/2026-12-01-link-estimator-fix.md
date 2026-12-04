# Robust link-rate estimator for the adaptive controller

> **For agentic workers:** superpowers:executing-plans (inline, sequential), TDD, checkbox steps.

**Goal:** stop the controller from locking onto "stored" when a few sends return implausibly fast, so the accurate clock (already in the code) improves instead of degrades results. User chose this option ("chọn 1").

**Evidence:** `bench/results/clockfix.csv`: with the accurate clock the controller sends 80-98% of text/log bytes stored (text@10 Mbps 1.23 MB/s vs 2.99 with the old clock). Probable cause: `Controller.Observe` updates the link rate with an EWMA of per-send throughput (`WireBytes / SendDur`), so a few sends absorbed by TCP buffers (microseconds, i.e. GB/s) dominate the mean and make "stored" look cheapest.

**Design:** replace the per-send EWMA with exponentially decayed sums, `L = sum(bytes) / sum(time)` (a time-weighted rate, dominated by sends that actually blocked), and clamp each sample's duration to at least `bytes / MaxLinkRate` (default 2 GB/s) so one absorbed send cannot claim an unbounded rate. Samples with `SendDur <= 0` are still ignored.

**Spec/findings:** `docs/oracle-regret-findings.md` section 4.

## Global Constraints
- Only `third_party/croc/src/compress/controller.go` (+ tests) changes in croc. `croc.go`/`hooks.go` stay CRLF and untouched.
- Controller API (`NewController`, `Choose`, `Observe`, `Stats`, `Config`) stays source compatible; a new optional `Config.MaxLinkRate` and `Config.LinkWindow` only.
- Existing controller tests must keep passing.

## Review Focus
- All samples blocked (steady link): estimate equals the true rate.
- All samples absorbed (SendDur tiny): estimate capped at `MaxLinkRate`, never infinite.
- Mixed stream (1 in 5 absorbed): estimate within about 1.3x of the true rate.
- `SendDur == 0` samples ignored; no divide by zero.

### Task 1: estimator (TDD)
**Files:** modify `third_party/croc/src/compress/controller.go`; test `controller_test.go`.
- [ ] Failing tests: `TestLinkEstimateSurvivesFastOutliers` (primed text-like stats, link 125 KB/s, every 5th send absorbed at 6 µs; over the last 50 `Choose` calls at least 80% are not stored), `TestLinkEstimateCappedWhenAllSendsAbsorbed` (all sends 6 µs: `Choose` still returns without panic and the internal rate never exceeds MaxLinkRate: expose `LinkRate() float64` for tests), `TestLinkEstimateMatchesSteadyRate` (steady 125 KB/s samples: `LinkRate()` within 2% of 125000).
- [ ] Run: `go test ./src/compress -run LinkEstimate`; expect FAIL.
- [ ] Implement decayed sums + clamp; add `Config.MaxLinkRate` (default 2e9) and `Config.LinkWindow` (observations, default 8) and `(*Controller).LinkRate()`.
- [ ] Whole `./src/compress` suite passes.

### Task 2: offline check
- [ ] `go run ./bench/oraclecli -kinds all -rates 1,10,50,500,1000,0 -sizes 0.25,16 -buffer 0,262144 -repeats 5 > bench/results/oracle_after_estimator.txt`; compare against `oracle_run1.txt`: no row with random/zip regret above 1%; report rows that got better or worse by more than 5 points.

### Task 3: real measurement
- [ ] Rebuild `tools/croc-adaptive.exe`; run `bench/run` (variants stock, old=`croc-adaptive-old.exe`, new with `--debug`) on text, log, random at 10, 50, 500 Mbps, 3 reps -> `bench/results/estimator.csv`. Expected: all hash_ok except the known relay handshake failure; new mix on text/log mostly s2/zstd.
- [ ] Record numbers in `docs/oracle-regret-findings.md` section 4 and `docs/report-benchmark.md`; regenerate `docs/bao-cao-benchmark.docx` (still 2 pages). State plainly if it is still worse than the old build.
