package main

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"

	"croc-desktop/bench/datasets"
	"croc-desktop/bench/proxy"

	"github.com/schollz/croc/v11/src/croc"
	"github.com/schollz/croc/v11/src/tcp"
)

// Benchmark events emitted to the frontend.
const (
	eventBenchProgress = "bench:progress" // benchProgress
	eventBenchResult   = "bench:result"   // benchResult
	eventBenchDone     = "bench:done"     // []benchResult
	eventBenchError    = "bench:error"    // string
)

const benchPassword = "bench-pass"

// benchMonitor turns the client monitor on in benchmark runs; off by default
// so the A/B numbers match croc without the GUI's instrumentation. The
// overhead measurement flips it.
var benchMonitor = false

type benchProgress struct {
	Variant    string `json:"variant"`
	BytesDone  int64  `json:"bytesDone"`
	BytesTotal int64  `json:"bytesTotal"`
}

// benchResult is one variant of an in-app run. WireBytes is what crossed the
// throttled link in both directions (data plus protocol), as in bench/run.
type benchResult struct {
	Variant   string           `json:"variant"` // legacy | adaptive
	Seconds   float64          `json:"seconds"`
	SizeBytes int64            `json:"sizeBytes"`
	WireBytes int64            `json:"wireBytes"`
	MBps      float64          `json:"mbps"`
	HashOK    bool             `json:"hashOk"`
	CodecMix  map[string]int64 `json:"codecMix,omitempty"`
	Kind      string           `json:"kind"`
	RateMbps  float64          `json:"rateMbps"`
}

type recordedFinalRow struct {
	Kind           string  `json:"kind"`
	RateMbps       float64 `json:"rateMbps"`
	StockMBps      float64 `json:"stockMBps"`
	NoCompressMBps float64 `json:"noCompressMBps"`
	AdaptiveMBps   float64 `json:"adaptiveMBps"`
	Speedup        float64 `json:"speedup"`
	WireRatio      float64 `json:"wireRatio"`
	Reps           string  `json:"reps"`
}

type recordedLitRow struct {
	Technique string  `json:"technique"`
	Kind      string  `json:"kind"`
	RateMbps  float64 `json:"rateMbps"`
	Base      string  `json:"base"`
	New       string  `json:"new"`
	BaseMBps  float64 `json:"baseMBps"`
	NewMBps   float64 `json:"newMBps"`
	Speedup   float64 `json:"speedup"`
	Reps      int     `json:"reps"`
	Source    string  `json:"source"`
}

type recordedRelayRow struct {
	Mode     string   `json:"mode"`
	Runs     int      `json:"runs"`
	Failures int      `json:"failures"`
	Sources  []string `json:"sources"`
}

// recordedBenchmarks mirrors bench/summarize's Summary.
type recordedBenchmarks struct {
	Final      []recordedFinalRow `json:"final"`
	Literature []recordedLitRow   `json:"literature"`
	Relay      []recordedRelayRow `json:"relay"`
	Sources    []string           `json:"sources"`
}

//go:embed benchdata/summary.json
var recordedSummaryJSON []byte

// GetRecordedBenchmarks returns the measured results shipped with the app
// (generated from bench/results by bench/summarize).
func (a *App) GetRecordedBenchmarks() recordedBenchmarks {
	var r recordedBenchmarks
	_ = json.Unmarshal(recordedSummaryJSON, &r)
	return r
}

// benchState tracks the one in-app benchmark that may run at a time.
type benchState struct {
	mu     sync.Mutex
	cancel context.CancelFunc
}

var benchKinds = map[string]datasets.Kind{
	"text": datasets.Text, "log": datasets.Log, "random": datasets.Random,
	"zip": datasets.ZipStored, "alt": datasets.Alt, "mixed": datasets.MixedHalfHalf,
}

// RunQuickBenchmark sends a generated file of the given kind through a local
// relay behind a throttled link twice — legacy croc compression, then adaptive
// — and reports both via bench:* events. It holds the transfer slot, so it
// cannot overlap a real transfer.
func (a *App) RunQuickBenchmark(kind string, rateMbps float64, sizeMB int) error {
	if _, ok := benchKinds[kind]; !ok {
		return fmt.Errorf("unknown dataset %q", kind)
	}
	if rateMbps < 1 || rateMbps > 1000 {
		return fmt.Errorf("bandwidth must be between 1 and 1000 Mbps")
	}
	if sizeMB < 1 || sizeMB > 64 {
		return fmt.Errorf("size must be between 1 and 64 MB")
	}
	tctx, err := a.tm.tryStart(true)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(tctx)
	a.bench.mu.Lock()
	a.bench.cancel = cancel
	a.bench.mu.Unlock()
	a.logInfo("bench", "quick benchmark: %s, %.0f Mbps, %d MB", kind, rateMbps, sizeMB)
	go func() {
		res, err := runQuickBenchmark(ctx, kind, rateMbps, sizeMB, a.tm.emitEvent)
		cancelled := ctx.Err() != nil
		// free the transfer slot before announcing the outcome, so a Send
		// clicked the moment the result shows is not refused
		cancel()
		a.bench.mu.Lock()
		a.bench.cancel = nil
		a.bench.mu.Unlock()
		a.tm.reset()
		if err != nil {
			if cancelled {
				err = fmt.Errorf("benchmark cancelled")
			}
			a.logError("bench", "quick benchmark failed: %s", err)
			a.tm.emitEvent(eventBenchError, err.Error())
			return
		}
		for _, r := range res {
			a.logInfo("bench", "%s: %.2f s, %.2f MB/s, wire %d B, hash ok %v", r.Variant, r.Seconds, r.MBps, r.WireBytes, r.HashOK)
		}
		a.tm.emitEvent(eventBenchDone, res)
	}()
	return nil
}

// CancelBenchmark stops a running in-app benchmark.
func (a *App) CancelBenchmark() {
	a.bench.mu.Lock()
	cancel := a.bench.cancel
	a.bench.mu.Unlock()
	if cancel != nil {
		cancel()
	}
}

// runQuickBenchmark generates the dataset and runs both variants.
func runQuickBenchmark(ctx context.Context, kind string, rateMbps float64, sizeMB int,
	emit func(string, interface{})) ([]benchResult, error) {
	work, err := os.MkdirTemp("", "croc-desktop-bench-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(work)
	src, err := datasets.Generate(work, benchKinds[kind], int64(sizeMB)<<20)
	if err != nil {
		return nil, err
	}
	want, err := sha256File(src)
	if err != nil {
		return nil, err
	}
	var out []benchResult
	for _, v := range []struct {
		name string
		tech croc.Technique
	}{{"legacy", croc.Technique{}}, {"adaptive", croc.DefaultTechnique()}} {
		variant := v.name
		r, err := runBenchVariant(ctx, variant, v.tech, src, want, rateMbps, work, emit, eventBenchProgress)
		if err != nil {
			return out, fmt.Errorf("%s: %w", variant, err)
		}
		r.Kind, r.RateMbps = kind, rateMbps
		emit(eventBenchResult, r)
		out = append(out, r)
	}
	return out, nil
}

func sha256File(p string) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// freePorts reserves n distinct loopback ports by binding and releasing them.
func freePorts(n int) ([]string, error) {
	var ls []net.Listener
	defer func() {
		for _, l := range ls {
			l.Close()
		}
	}()
	var ports []string
	for i := 0; i < n; i++ {
		l, err := net.Listen("tcp", "127.0.0.1:0")
		if err != nil {
			return nil, err
		}
		ls = append(ls, l)
		ports = append(ports, strconv.Itoa(l.Addr().(*net.TCPAddr).Port))
	}
	return ports, nil
}

func waitListening(ctx context.Context, addr string) error {
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if c, err := net.DialTimeout("tcp", addr, 100*time.Millisecond); err == nil {
			c.Close()
			return nil
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(50 * time.Millisecond):
		}
	}
	return fmt.Errorf("relay did not start on %s", addr)
}

// startRelays runs a relay on every port and returns once all listen. A port
// that cannot be bound (taken between freePorts and here) is reported instead
// of being mistaken for our relay because something else answers on it.
func startRelays(ctx context.Context, ports []string) error {
	// The relay only returns a bind error once its context ends, so check
	// right before starting that every port can still be bound by us.
	for _, p := range ports {
		l, err := net.Listen("tcp4", "127.0.0.1:"+p)
		if err != nil {
			return fmt.Errorf("relay port %s is in use: %w", p, err)
		}
		l.Close()
	}
	errCh := make(chan error, len(ports))
	for _, p := range ports {
		go func(port string) {
			err := tcp.RunWithOptionsAsync("127.0.0.1", port, benchPassword,
				tcp.WithCtx(ctx), tcp.WithLogLevel("error"),
				tcp.WithBanner(ports[1:]...),
				tcp.WithAdmissionLimits(10000, 10000, time.Minute))
			if err != nil && ctx.Err() == nil {
				errCh <- fmt.Errorf("relay on port %s: %w", port, err)
			}
		}(p)
	}
	for _, p := range ports {
		if err := waitListening(ctx, "127.0.0.1:"+p); err != nil {
			return err
		}
	}
	select { // a failed bind returns at once; give it a moment to surface
	case err := <-errCh:
		return err
	case <-time.After(200 * time.Millisecond):
		return nil
	}
}

// startBenchRelays picks free ports and starts the relays, retrying once with
// fresh ports if one was taken in between. stop shuts the relays down.
func startBenchRelays(ctx context.Context) (ports []string, stop context.CancelFunc, err error) {
	for attempt := 0; attempt < 2; attempt++ {
		if ports, err = freePorts(5); err != nil {
			return nil, nil, err
		}
		rctx, cancel := context.WithCancel(ctx)
		if err = startRelays(rctx, ports); err == nil {
			return ports, cancel, nil
		}
		cancel()
		if ctx.Err() != nil {
			break
		}
	}
	return nil, nil, err
}

// inDir runs fn with the working directory set to dir and always restores
// the previous one, even if fn panics.
func inDir(dir string, fn func() error) error {
	old, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("current directory: %w", err)
	}
	if err := os.Chdir(dir); err != nil {
		return err
	}
	defer func() { _ = os.Chdir(old) }()
	return fn()
}

// runBenchVariant runs one transfer through a fresh relay and throttled link,
// the in-process equivalent of bench/run's runOnce. The receiver writes into
// a temp dir via the working directory, like the app's receive path; the
// caller holds the transfer slot so no real receive can race the Chdir.
func runBenchVariant(ctx context.Context, variant string, tech croc.Technique, src, wantHash string, rateMbps float64,
	work string, emit func(string, interface{}), progressEvent string) (benchResult, error) {
	res := benchResult{Variant: variant}
	st, err := os.Stat(src)
	if err != nil {
		return res, err
	}
	res.SizeBytes = st.Size()

	ports, stopRelay, err := startBenchRelays(ctx)
	if err != nil {
		return res, err
	}
	defer stopRelay()
	link := proxy.NewLink(int64(rateMbps * 1e6 / 8))
	var proxies []*proxy.Proxy
	defer func() {
		for _, p := range proxies {
			p.Close()
		}
	}()
	for _, p := range ports {
		px, err := proxy.NewOnLink("127.0.0.2:"+p, "127.0.0.1:"+p, link)
		if err != nil {
			return res, err
		}
		proxies = append(proxies, px)
	}

	recvDir, err := os.MkdirTemp(work, "recv-")
	if err != nil {
		return res, err
	}
	defer os.RemoveAll(recvDir)

	code := fmt.Sprintf("bench-%d-%s", time.Now().UnixNano()%1e9, variant)
	opts := func(sender bool) croc.Options {
		return croc.Options{
			IsSender: sender, SharedSecret: code,
			RelayAddress: "127.0.0.2:" + ports[0], RelayPorts: ports[1:], RelayPassword: benchPassword,
			Curve: "p256", HashAlgorithm: "xxhash", DisableLocal: true, DisableTailcat: true,
			NoPrompt: true, DisableClipboard: true, Overwrite: true,
			Technique:    tech,
			TechniqueSet: true,
			Monitor:      benchMonitor,
		}
	}
	files, empty, folders, err := croc.GetFilesInfoWithExactExclusionsContext(ctx, []string{src}, false, false, nil, nil)
	if err != nil {
		return res, err
	}
	sender, err := croc.NewCtx(ctx, opts(true))
	if err != nil {
		return res, err
	}
	sender.SetHooks(&croc.Hooks{OnProgress: func(p croc.ProgressEvent) {
		emit(progressEvent, benchProgress{Variant: variant, BytesDone: p.BytesDone, BytesTotal: p.BytesTotal})
	}})
	sendErr := make(chan error, 1)
	go func() { sendErr <- sender.Send(files, empty, folders) }()
	// stopSender cancels the sender and waits for it to let go of the source
	// file, so the caller can remove the work dir (Windows keeps open files)
	stopSender := func() {
		sender.Cancel()
		select {
		case <-sendErr:
		case <-time.After(5 * time.Second):
		}
	}

	// let the sender register its room (excluded from the timing, as in bench/run)
	select {
	case <-ctx.Done():
		stopSender()
		return res, ctx.Err()
	case err := <-sendErr:
		return res, fmt.Errorf("send ended early: %v", err)
	case <-time.After(1500 * time.Millisecond):
	}

	receiver, err := croc.NewCtx(ctx, opts(false))
	if err != nil {
		stopSender()
		return res, err
	}
	start := time.Now()
	recvErr := inDir(recvDir, receiver.Receive)
	res.Seconds = time.Since(start).Seconds()
	if recvErr != nil {
		stopSender()
		return res, fmt.Errorf("receive: %w", recvErr)
	}
	if err := <-sendErr; err != nil {
		return res, fmt.Errorf("send: %w", err)
	}
	res.WireBytes = link.WireBytes()
	if res.Seconds > 0 {
		res.MBps = float64(res.SizeBytes) / res.Seconds / 1e6
	}
	got, err := sha256File(filepath.Join(recvDir, filepath.Base(src)))
	if err != nil {
		return res, err
	}
	res.HashOK = got == wantHash
	if s := sender.CompressionStats(); s.RawBytes > 0 {
		res.CodecMix = make(map[string]int64, len(s.PerCodec))
		for k, v := range s.PerCodec {
			res.CodecMix[k.String()] = v
		}
	}
	return res, nil
}
