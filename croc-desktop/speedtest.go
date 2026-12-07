package main

import (
	"context"
	"fmt"
	"net"
	"os"
	"sort"
	"strings"
	"time"

	"croc-desktop/bench/datasets"

	"github.com/schollz/croc/v11/src/croc"
)

const (
	speedTestBytes   = 4 << 20
	speedTestTimeout = 15 * time.Second
	speedTestPings   = 5
)

// SpeedTestResult is what the Relay tab shows: round-trip times to the relay
// control port and the throughput of a real 4 MB transfer through the relay.
type SpeedTestResult struct {
	Relay       string    `json:"relay"`
	RttMs       []float64 `json:"rttMs"`
	RttMedianMs float64   `json:"rttMedianMs"`
	Mbps        float64   `json:"mbps"`
	Bytes       int64     `json:"bytes"`
	DurationMs  int64     `json:"durationMs"`
}

// RunSpeedTest measures the configured relay. It holds the transfer slot, so it
// refuses while a transfer or benchmark runs. A single figure covers both
// directions: sender and receiver run on this machine, so the data crosses the
// same link twice.
func (a *App) RunSpeedTest() (SpeedTestResult, error) {
	a.settingsMu.Lock()
	s := a.settings
	a.settingsMu.Unlock()
	res := SpeedTestResult{Relay: strings.TrimSpace(s.RelayAddress)}

	tctx, err := a.tm.tryStart(true)
	if err != nil {
		return res, err
	}
	defer a.tm.reset()
	ctx, cancel := context.WithTimeout(tctx, speedTestTimeout)
	defer cancel()

	if res.RttMs, err = measureRTT(ctx, res.Relay, speedTestPings); err != nil {
		return res, err
	}
	sorted := append([]float64(nil), res.RttMs...)
	sort.Float64s(sorted)
	res.RttMedianMs = sorted[len(sorted)/2]

	d, err := timedRelayTransfer(ctx, s)
	if err != nil {
		if ctx.Err() == context.DeadlineExceeded {
			return res, fmt.Errorf("speed test timed out after %s", speedTestTimeout)
		}
		return res, err
	}
	res.Bytes = speedTestBytes
	res.DurationMs = d.Milliseconds()
	if d > 0 {
		res.Mbps = float64(speedTestBytes) * 8 / d.Seconds() / 1e6
	}
	return res, nil
}

// measureRTT dials the relay control port n times and returns each connect time in ms.
func measureRTT(ctx context.Context, relay string, n int) ([]float64, error) {
	host, port, err := net.SplitHostPort(relay)
	if err != nil {
		host, port = strings.Trim(relay, "[]"), "9009"
	}
	var d net.Dialer
	var out []float64
	for i := 0; i < n; i++ {
		start := time.Now()
		c, err := d.DialContext(ctx, "tcp", net.JoinHostPort(host, port))
		if err != nil {
			return nil, fmt.Errorf("cannot reach relay %s: %w", relay, err)
		}
		out = append(out, float64(time.Since(start).Microseconds())/1000)
		_ = c.Close()
	}
	return out, nil
}

// timedRelayTransfer sends random data to ourselves through the relay and
// returns the time the receive took (the room is registered first, as in the
// benchmark, so the timing is the data path only).
func timedRelayTransfer(ctx context.Context, s Settings) (time.Duration, error) {
	work, err := os.MkdirTemp("", "croc-desktop-speed-")
	if err != nil {
		return 0, err
	}
	defer os.RemoveAll(work)
	src, err := datasets.Generate(work, benchKinds["random"], speedTestBytes)
	if err != nil {
		return 0, err
	}
	recvDir, err := os.MkdirTemp(work, "recv-")
	if err != nil {
		return 0, err
	}
	code := fmt.Sprintf("speed-%d", time.Now().UnixNano()%1e9)
	opts := func(sender bool) croc.Options {
		o := buildCrocOptions(s, sender)
		o.SharedSecret, o.DisableLocal, o.NoCompress, o.Overwrite = code, true, true, true
		return o
	}
	files, empty, folders, err := croc.GetFilesInfoWithExactExclusionsContext(ctx, []string{src}, false, false, nil, nil)
	if err != nil {
		return 0, err
	}
	sender, err := croc.NewCtx(ctx, opts(true))
	if err != nil {
		return 0, err
	}
	sendErr := make(chan error, 1)
	go func() { sendErr <- sender.Send(files, empty, folders) }()
	stop := func() {
		sender.Cancel()
		select {
		case <-sendErr:
		case <-time.After(5 * time.Second):
		}
	}
	select {
	case <-ctx.Done():
		stop()
		return 0, ctx.Err()
	case err := <-sendErr:
		return 0, fmt.Errorf("send ended early: %v", err)
	case <-time.After(1500 * time.Millisecond):
	}
	receiver, err := croc.NewCtx(ctx, opts(false))
	if err != nil {
		stop()
		return 0, err
	}
	start := time.Now()
	if err := inDir(recvDir, receiver.Receive); err != nil {
		stop()
		return 0, fmt.Errorf("receive: %w", err)
	}
	d := time.Since(start)
	if err := <-sendErr; err != nil {
		return 0, fmt.Errorf("send: %w", err)
	}
	return d, nil
}
