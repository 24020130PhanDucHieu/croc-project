package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/schollz/croc/v11/src/croc"
)

func TestPollerBuildsSpeedSeries(t *testing.T) {
	src := &fakeSource{}
	p := startMonitorPoller(src.snapshot, nil, nil, 30*time.Millisecond)
	time.Sleep(200 * time.Millisecond)
	rep := p.finish()
	if len(rep.Series) < 3 {
		t.Fatalf("%d series points after ~6 polls, want >= 3", len(rep.Series))
	}
	for i, pt := range rep.Series {
		if pt.Eff <= 0 || pt.Wire <= 0 || (i > 0 && pt.T <= rep.Series[i-1].T) {
			t.Fatalf("point %d %+v: rates must be positive and time increasing", i, pt)
		}
	}
}

func TestSeriesIsThinnedToACap(t *testing.T) {
	var s []seriesPoint
	for i := 0; i < 1000; i++ {
		s = appendSeries(s, seriesPoint{T: int64(i) * 250, Eff: float64(i + 1), Wire: 1})
	}
	if len(s) > maxSeriesPoints || len(s) < maxSeriesPoints/2 {
		t.Fatalf("len %d, want between %d and %d", len(s), maxSeriesPoints/2, maxSeriesPoints)
	}
	if s[0].T != 0 || s[len(s)-1].T < 990*250 {
		t.Errorf("thinning lost the ends: first %d last %d", s[0].T, s[len(s)-1].T)
	}
}

func TestTransferRecordsRunOnBothSides(t *testing.T) {
	src := filepath.Join(t.TempDir(), "du-lieu.txt")
	content := strings.Repeat("run archive payload line. ", 90000) // ~2.3 MB
	if err := os.WriteFile(src, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	sender, sl := newTestApp()
	receiver, rl := newTestApp()
	rl.onAccept = func() { receiver.RespondAccept(true) }
	code, err := sender.StartSendWith([]string{src}, croc.DefaultTechnique())
	if err != nil {
		t.Fatal(err)
	}
	if err := receiver.StartReceive(code, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	waitDone(t, rl, "receive")
	waitDone(t, sl, "send")

	runs := sender.tm.runs.List()
	if len(runs) != 1 {
		t.Fatalf("sender saved %d runs, want exactly 1", len(runs))
	}
	r := runs[0]
	if r.Side != "send" || r.FileName != "du-lieu.txt" || r.Status != "completed" || r.Source != "truyền" {
		t.Errorf("sender run %+v", r)
	}
	if r.MBps <= 0 || r.WireBytes <= 0 || r.RawBytes != int64(len(content)) || r.SavedPct <= 0 || r.DurationMs <= 0 {
		t.Errorf("sender measurements %+v", r)
	}
	if r.TechniqueName != "Tối ưu (mặc định)" || !r.Technique.Adaptive || r.HashOK == nil || !*r.HashOK {
		t.Errorf("sender technique/hash %+v", r)
	}
	full, _ := sender.tm.runs.Get(r.ID)
	if len(full.Series) == 0 || len(full.CodecMix) == 0 || full.Decisions["switch"] == 0 {
		t.Errorf("sender run lacks series/mix/decisions: %d %v %v", len(full.Series), full.CodecMix, full.Decisions)
	}
	if rr := receiver.tm.runs.List(); len(rr) != 1 || rr[0].Side != "receive" || rr[0].FileName != "du-lieu.txt" {
		t.Errorf("receiver runs %+v", rr)
	}
}

func TestCancelledTransferIsRecorded(t *testing.T) {
	tm := newTransferManager()
	tm.history = newHistoryManager("")
	tm.runs = newRunStore("")
	if _, err := tm.tryStart(true); err != nil {
		t.Fatal(err)
	}
	tm.setSendInfo([]historyFile{{Name: `sub\to.bin`, Size: 10}}, 1, 10, "")
	tm.finish(context.Canceled)
	runs := tm.runs.List()
	if len(runs) != 1 || runs[0].Status != "cancelled" || runs[0].FileName != "to.bin" {
		t.Fatalf("runs %+v", runs)
	}
}

func TestCompareResultsBecomeRuns(t *testing.T) {
	a := NewApp()
	a.tm.runs = newRunStore("")
	ok := true
	res := []compareResult{
		{benchResult: benchResult{Variant: "croc-goc", Seconds: 8, SizeBytes: 8 << 20, WireBytes: 9 << 20, MBps: 1.05, HashOK: ok}, Preset: "croc-goc", Label: "croc gốc"},
		{benchResult: benchResult{Variant: "toi-uu", Seconds: 4, SizeBytes: 8 << 20, WireBytes: 3 << 20, MBps: 2.1, HashOK: ok,
			CodecMix: map[string]int64{"zstd": 8 << 20}}, Preset: "toi-uu", Label: "Tối ưu (mặc định)"},
	}
	a.saveCompareRuns(res, compareSource{Path: `D:\croc-test\test-log-50mb.log`}, 10)
	runs := a.tm.runs.List()
	if len(runs) != 2 {
		t.Fatalf("%d runs, want 2", len(runs))
	}
	for _, r := range runs {
		if r.Source != "so sánh" || r.FileName != "test-log-50mb.log" || r.RateLimitMbps != 10 || r.HashOK == nil || !*r.HashOK {
			t.Errorf("run %+v", r)
		}
		if strings.ContainsAny(r.FileName, `\/`) {
			t.Errorf("path leaked: %q", r.FileName)
		}
	}
}

func TestSeriesStartsAtFirstData(t *testing.T) {
	polls := 0
	snap := func(c, d int64) croc.MonitorSnapshot {
		polls++
		s := croc.MonitorSnapshot{Side: "send"}
		if polls >= 5 { // 4 polls of waiting for the peer, then data
			s.LastChunkSeq = int64(polls-4) * 10
			for q := c + 1; q <= s.LastChunkSeq; q++ {
				s.Chunks = append(s.Chunks, croc.ChunkRecord{Seq: q, Codec: "zstd", Raw: 1000, Wire: 400})
			}
		}
		return s
	}
	p := startMonitorPoller(snap, nil, nil, 40*time.Millisecond)
	time.Sleep(420 * time.Millisecond)
	rep := p.finish()
	if len(rep.Series) < 2 {
		t.Fatalf("%d points", len(rep.Series))
	}
	if rep.Series[0].T > 120 {
		t.Fatalf("first point at %d ms: the series must start when data starts, not at connection time", rep.Series[0].T)
	}
}

func TestSeriesShowsStallsAsZero(t *testing.T) {
	polls := 0
	snap := func(c, d int64) croc.MonitorSnapshot {
		polls++
		s := croc.MonitorSnapshot{Side: "send"}
		seq := int64(0)
		switch {
		case polls <= 2:
			seq = int64(polls) * 10
		default: // data stops
			seq = 20
		}
		s.LastChunkSeq = seq
		for q := c + 1; q <= seq; q++ {
			s.Chunks = append(s.Chunks, croc.ChunkRecord{Seq: q, Codec: "s2", Raw: 1000, Wire: 500})
		}
		return s
	}
	p := startMonitorPoller(snap, nil, nil, 30*time.Millisecond)
	time.Sleep(250 * time.Millisecond)
	rep := p.finish()
	last := rep.Series[len(rep.Series)-1]
	if last.Eff != 0 {
		t.Fatalf("a stalled transfer must end its series with zero speed, got %+v", last)
	}
}

func TestLegacyRunHasWireBytes(t *testing.T) {
	src := filepath.Join(t.TempDir(), "gốc.txt")
	if err := os.WriteFile(src, []byte(strings.Repeat("legacy wire bytes line. ", 60000)), 0o644); err != nil {
		t.Fatal(err)
	}
	sender, sl := newTestApp()
	receiver, rl := newTestApp()
	rl.onAccept = func() { receiver.RespondAccept(true) }
	code, err := sender.StartSendWith([]string{src}, croc.Technique{})
	if err != nil {
		t.Fatal(err)
	}
	if err := receiver.StartReceive(code, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	waitDone(t, rl, "receive")
	waitDone(t, sl, "send")
	r := sender.tm.runs.List()[0]
	if r.TechniqueName != "croc gốc" || r.WireBytes <= 0 || r.SavedPct < 0 {
		t.Fatalf("legacy run %+v: croc gốc must report the bytes it sent", r)
	}
}

func TestFailedStartWithoutDataIsNotRecorded(t *testing.T) {
	tm := newTransferManager()
	tm.history = newHistoryManager("")
	tm.runs = newRunStore("")
	if _, err := tm.tryStart(false); err != nil {
		t.Fatal(err)
	}
	tm.finish(fmt.Errorf("could not connect to the relay")) // errored before any data or file info
	if n := len(tm.runs.List()); n != 0 {
		t.Fatalf("%d runs saved for a transfer that never moved data", n)
	}
}
