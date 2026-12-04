package main

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestRecordedBenchmarksEmbedded(t *testing.T) {
	d := NewApp().GetRecordedBenchmarks()
	if len(d.Final) < 20 || len(d.Literature) == 0 {
		t.Fatalf("final %d rows, literature %d rows", len(d.Final), len(d.Literature))
	}
	for _, r := range d.Final {
		if r.Kind == "text" && r.RateMbps == 50 {
			if r.StockMBps != 10.02 || r.AdaptiveMBps != 16.66 {
				t.Errorf("text/50 %+v", r)
			}
			return
		}
	}
	t.Fatal("text/50 missing")
}

func TestQuickBenchmarkValidates(t *testing.T) {
	a := NewApp()
	for _, c := range []struct {
		kind string
		rate float64
		size int
	}{{"bogus", 10, 4}, {"text", 0, 4}, {"text", 5000, 4}, {"text", 10, 0}, {"text", 10, 200}} {
		if err := a.RunQuickBenchmark(c.kind, c.rate, c.size); err == nil {
			t.Errorf("%+v accepted", c)
		}
	}
}

func TestBenchmarkRefusedWhileTransferRunning(t *testing.T) {
	a := NewApp()
	a.tm.history = newHistoryManager("")
	if _, err := a.tm.tryStart(true); err != nil {
		t.Fatal(err)
	}
	defer a.tm.reset()
	err := a.RunQuickBenchmark("text", 50, 2)
	if err == nil || !strings.Contains(err.Error(), "in progress") {
		t.Fatalf("want in-progress refusal, got %v", err)
	}
}

func TestQuickBenchmarkTextAdaptiveSendsFewerBytes(t *testing.T) {
	var mu sync.Mutex
	var progress int
	emit := func(ev string, _ interface{}) {
		if ev == eventBenchProgress {
			mu.Lock()
			progress++
			mu.Unlock()
		}
	}
	res, err := runQuickBenchmark(context.Background(), "text", 50, 4, emit)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 2 || res[0].Variant != "legacy" || res[1].Variant != "adaptive" {
		t.Fatalf("results %+v", res)
	}
	for _, r := range res {
		if !r.HashOK || r.Seconds <= 0 || r.WireBytes <= 0 || r.SizeBytes != 4<<20 {
			t.Errorf("result %+v", r)
		}
	}
	if res[1].WireBytes >= res[0].WireBytes {
		t.Errorf("adaptive wire %d >= legacy wire %d", res[1].WireBytes, res[0].WireBytes)
	}
	if len(res[1].CodecMix) == 0 {
		t.Error("adaptive result has no codec mix")
	}
	mu.Lock()
	defer mu.Unlock()
	if progress == 0 {
		t.Error("no bench progress events")
	}
}

func TestCancelBenchmarkFreesTransferSlot(t *testing.T) {
	a := NewApp()
	a.tm.history = newHistoryManager("")
	a.tm.logger = newLogManager("")
	a.lm = a.tm.logger
	errs := make(chan string, 1)
	a.tm.emit = func(ev string, data interface{}) {
		if ev == eventBenchError {
			errs <- data.(string)
		}
	}
	if err := a.RunQuickBenchmark("random", 1, 8); err != nil {
		t.Fatal(err)
	}
	time.Sleep(2500 * time.Millisecond) // mid-transfer: 8 MB at 1 Mbps takes ~70 s
	a.CancelBenchmark()
	select {
	case msg := <-errs:
		if !strings.Contains(msg, "cancelled") {
			t.Errorf("error %q, want cancelled", msg)
		}
	case <-time.After(30 * time.Second):
		t.Fatal("no bench:error after cancel")
	}
	deadline := time.Now().Add(5 * time.Second)
	for a.IsTransferRunning() && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if a.IsTransferRunning() {
		t.Fatal("transfer slot still held after cancel")
	}
	if wd, _ := os.Getwd(); !strings.HasSuffix(filepath.ToSlash(wd), "croc-desktop") {
		t.Errorf("cwd not restored: %s", wd)
	}
}

func benchTempDirs(t *testing.T) []string {
	t.Helper()
	m, _ := filepath.Glob(filepath.Join(os.TempDir(), "croc-desktop-bench-*"))
	return m
}

func TestCancelBenchmarkLeavesNoTempDir(t *testing.T) {
	before := len(benchTempDirs(t))
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := runQuickBenchmark(ctx, "random", 1, 4, func(string, interface{}) {})
		done <- err
	}()
	time.Sleep(700 * time.Millisecond) // sender started, receiver not yet (1.5 s wait)
	cancel()
	select {
	case <-done:
	case <-time.After(30 * time.Second):
		t.Fatal("benchmark did not stop after cancel")
	}
	if after := len(benchTempDirs(t)); after > before {
		t.Fatalf("temp dirs %d -> %d: cancelled run leaked its work dir", before, after)
	}
}

func TestStartRelaysReportsBusyPort(t *testing.T) {
	busy, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer busy.Close()
	port := strconv.Itoa(busy.Addr().(*net.TCPAddr).Port)
	free, err := freePorts(1)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := startRelays(ctx, []string{free[0], port}); err == nil {
		t.Fatal("a port held by another listener must be reported, not silently accepted")
	}
}

func TestInDirRestoresAfterPanic(t *testing.T) {
	wd, _ := os.Getwd()
	dir := t.TempDir()
	func() {
		defer func() { _ = recover() }()
		_ = inDir(dir, func() error { panic("receiver crashed") })
	}()
	if now, _ := os.Getwd(); now != wd {
		t.Fatalf("cwd %s, want restored %s", now, wd)
	}
	var seen string
	if err := inDir(dir, func() error { seen, _ = os.Getwd(); return nil }); err != nil {
		t.Fatal(err)
	}
	if filepath.Clean(seen) != filepath.Clean(dir) {
		t.Errorf("fn ran in %s, want %s", seen, dir)
	}
}

func TestBenchDoneFreesSlotFirst(t *testing.T) {
	a := NewApp()
	a.tm.history = newHistoryManager("")
	a.tm.logger = newLogManager("")
	a.lm = a.tm.logger
	result := make(chan bool, 1)
	a.tm.emit = func(ev string, _ interface{}) {
		if ev == eventBenchDone || ev == eventBenchError {
			result <- a.IsTransferRunning()
		}
	}
	if err := a.RunQuickBenchmark("text", 50, 1); err != nil {
		t.Fatal(err)
	}
	select {
	case running := <-result:
		if running {
			t.Fatal("bench:done arrived while the transfer slot was still held")
		}
	case <-time.After(60 * time.Second):
		t.Fatal("no bench:done")
	}
}
