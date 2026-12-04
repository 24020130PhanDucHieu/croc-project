package main

import (
	"encoding/json"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/schollz/croc/v11/src/compress"
	"github.com/schollz/croc/v11/src/croc"
)

// fakeSource serves growing snapshots, as a running transfer would.
type fakeSource struct {
	mu   sync.Mutex
	seq  int64
	dseq int64
}

func (f *fakeSource) snapshot(sinceChunk, sinceDecision int64) croc.MonitorSnapshot {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.seq += 2
	s := croc.MonitorSnapshot{Side: "send", LastChunkSeq: f.seq,
		Conns: []croc.ConnStats{{Index: 0, Bytes: f.seq * 1000, Chunks: f.seq}}}
	for q := sinceChunk + 1; q <= f.seq; q++ {
		codec, wire := "zstd", 300
		if q%2 == 0 {
			codec, wire = "stored", 1000
		}
		s.Chunks = append(s.Chunks, croc.ChunkRecord{Seq: q, Codec: codec, Raw: 1000, Wire: wire, Entropy: 4.5})
	}
	f.dseq++
	if sinceDecision < f.dseq {
		s.Decisions = []compress.Decision{{Seq: f.dseq, Kind: "switch", From: "stored", To: "zstd",
			Costs: map[string]float64{"zstd": 4e-7, "s2": 6e-7}, StoredCost: 8e-7, Link: 1.25e6}}
	}
	return s
}

func TestMonitorPollerEmitsAndFinishes(t *testing.T) {
	src := &fakeSource{}
	var mu sync.Mutex
	var events []monitorEvent
	var lines []string
	p := startMonitorPoller(src.snapshot, func(ev string, data interface{}) {
		if ev == eventMonitor {
			mu.Lock()
			events = append(events, data.(monitorEvent))
			mu.Unlock()
		}
	}, func(l string) {
		mu.Lock()
		lines = append(lines, l)
		mu.Unlock()
	}, 50*time.Millisecond)
	time.Sleep(230 * time.Millisecond)
	rep := p.finish()
	mu.Lock()
	defer mu.Unlock()
	if len(events) < 3 {
		t.Fatalf("%d snapshots in 230 ms at 50 ms, want >= 3", len(events))
	}
	finals := 0
	for _, e := range events {
		if e.Final {
			finals++
		}
	}
	if finals != 1 || !events[len(events)-1].Final {
		t.Fatalf("want exactly one final snapshot, last; got %d", finals)
	}
	if rep.Chunks.Count != src.seq {
		t.Errorf("report counted %d chunks, source produced %d (no duplicates, no gaps)", rep.Chunks.Count, src.seq)
	}
	if rep.Chunks.PerCodec["zstd"] == 0 || rep.Chunks.PerCodec["stored"] == 0 {
		t.Errorf("per-codec counts %v", rep.Chunks.PerCodec)
	}
	if len(rep.Decisions) != int(src.dseq) || len(lines) != int(src.dseq) {
		t.Errorf("decisions %d, log lines %d, want %d each", len(rep.Decisions), len(lines), src.dseq)
	}
	if !strings.HasPrefix(lines[0], "[switch]") {
		t.Errorf("log line %q", lines[0])
	}
	var hist int
	for _, n := range rep.Chunks.EntropyHist {
		hist += n
	}
	if int64(hist) != rep.Chunks.Count {
		t.Errorf("entropy histogram holds %d of %d chunks", hist, rep.Chunks.Count)
	}
}

func TestFormatDecision(t *testing.T) {
	cases := map[string]compress.Decision{
		"[switch]":       {Kind: "switch", From: "stored", To: "zstd", Costs: map[string]float64{"zstd": 4e-7}, StoredCost: 8e-7, Link: 1.25e6},
		"[entropy]":      {Kind: "entropy", Count: 72, Entropy: 7.99},
		"[probe]":        {Kind: "probe", To: "s2", ProbeMult: 2},
		"[probe-result]": {Kind: "probe-result", To: "s2", Gain: false, ProbeMult: 4},
		"[jump]":         {Kind: "jump", To: "zstd", OldRatio: 0.98, NewRatio: 0.33},
		"[link]":         {Kind: "link", Link: 2e6, PrevLink: 1e6},
		"[refresh]":      {Kind: "refresh", From: "zstd", To: "huffman"},
		"[measure]":      {Kind: "measure", To: "huffman"},
	}
	for prefix, d := range cases {
		got := formatDecision(d)
		if !strings.HasPrefix(got, prefix) || len(got) < len(prefix)+8 {
			t.Errorf("%s: %q", d.Kind, got)
		}
	}
	if s := formatDecision(cases["[switch]"]); !strings.Contains(s, "zstd") || !strings.Contains(s, "stored") {
		t.Errorf("switch line lacks the codecs and costs: %q", s)
	}
}

func TestExportMonitorReportWritesJSON(t *testing.T) {
	a := NewApp()
	a.tm.history = newHistoryManager("")
	a.tm.logger = newLogManager("")
	a.lm = a.tm.logger
	dir := t.TempDir()
	a.settings.DownloadDir = dir
	a.tm.mu.Lock()
	a.tm.lastReport = &monitorReport{Side: "send", Chunks: chunkStats{Count: 3}}
	a.tm.mu.Unlock()
	path, err := a.ExportMonitorReport()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var got monitorReport
	if err := json.Unmarshal(b, &got); err != nil || got.Chunks.Count != 3 {
		t.Fatalf("report %s: %v %+v", path, err, got)
	}
	a.lm.log(levelInfo, "controller", "[switch] stored → zstd")
	lp, err := a.ExportLogs()
	if err != nil {
		t.Fatal(err)
	}
	if lb, _ := os.ReadFile(lp); !strings.Contains(string(lb), "[switch] stored → zstd") {
		t.Errorf("exported log lacks the controller line")
	}
}

func TestProtocolFacts(t *testing.T) {
	f := NewApp().GetProtocolFacts()
	if f.ChunkBytes != 32768 || f.DataConnections != 4 || f.Cipher != "AES-256-GCM" || len(f.Codecs) < 5 {
		t.Fatalf("facts %+v", f)
	}
	if c := NewApp().GetControllerConfig(); c.Config.EntropySkip != 7.9 || len(c.Candidates) < 4 {
		t.Fatalf("controller config %+v", c)
	}
}

func TestMonitorDuringFileTransfer(t *testing.T) {
	srcDir := t.TempDir()
	src := srcDir + string(os.PathSeparator) + "mixed.txt"
	content := strings.Repeat("croc monitor integration payload line. ", 60000) // ~2.3 MB, compressible
	if err := os.WriteFile(src, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	sender, senderLog := newTestApp()
	receiver, receiverLog := newTestApp()
	receiverLog.onAccept = func() { receiver.RespondAccept(true) }
	code, err := sender.StartSend([]string{src})
	if err != nil {
		t.Fatal(err)
	}
	if err := receiver.StartReceive(code, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	waitDone(t, receiverLog, "receive")
	waitDone(t, senderLog, "send")

	if !senderLog.saw(eventMonitor) || !receiverLog.saw(eventMonitor) {
		t.Fatal("no monitor:snapshot events during the transfer")
	}
	rep := sender.GetMonitorReport()
	if rep == nil || rep.Side != "send" || rep.Chunks.Count == 0 || rep.Controller == nil || len(rep.Stages) == 0 {
		t.Fatalf("sender report %+v", rep)
	}
	if rep.Security.Cipher != "AES-256-GCM" || rep.Security.KeyBits != 256 {
		t.Errorf("security %+v", rep.Security)
	}
	if r := receiver.GetMonitorReport(); r == nil || r.Side != "receive" || r.Chunks.Count == 0 {
		t.Fatalf("receiver report %+v", r)
	}
	found := false
	for _, e := range sender.lm.list() {
		if e.Source == "controller" && strings.HasPrefix(e.Message, "[switch]") {
			found = true
			break
		}
	}
	if !found {
		t.Error("no [switch] controller line in the sender's log")
	}
}

func TestReportCopyIsIndependentOfPoller(t *testing.T) {
	src := &fakeSource{}
	p := startMonitorPoller(src.snapshot, nil, nil, time.Hour)
	p.poll(false)
	r := p.current(false)
	r.Chunks.PerCodec["tampered"] = 99 // a marshal running outside the lock reads this map
	if _, ok := p.current(false).Chunks.PerCodec["tampered"]; ok {
		t.Fatal("report shares its PerCodec map with the poller (concurrent map read/write when exporting mid-transfer)")
	}
	p.finish()
}

func TestMissedChunksComeFromDroppedCounter(t *testing.T) {
	p := startMonitorPoller(func(c, d int64) croc.MonitorSnapshot {
		return croc.MonitorSnapshot{Side: "send", LastChunkSeq: 5000, DroppedChunks: 2900,
			Chunks: []croc.ChunkRecord{{Seq: 3001, Codec: "zstd", Raw: 1, Wire: 1}, {Seq: 5000, Codec: "zstd", Raw: 1, Wire: 1}}}
	}, nil, nil, time.Hour)
	p.poll(false)
	if m := p.current(false).Chunks.Missed; m != 2900 {
		t.Fatalf("missed %d, want 2900", m)
	}
	p.finish()
}

func TestMergedEntropyEventReportedWithFinalCount(t *testing.T) {
	count := 3
	var lines []string
	p := startMonitorPoller(func(c, d int64) croc.MonitorSnapshot {
		return croc.MonitorSnapshot{Side: "send", Decisions: []compress.Decision{
			{Seq: 1, Kind: "entropy", Chunk: 33, Count: count, Entropy: 7.99}}}
	}, nil, func(l string) { lines = append(lines, l) }, time.Hour)
	p.poll(false)
	count = 100 // the controller merged more skipped chunks into the same event
	p.poll(false)
	rep := p.finish()
	if len(rep.Decisions) != 1 || rep.Decisions[0].Count != 100 {
		t.Fatalf("report decisions %+v, want one entropy event with Count 100", rep.Decisions)
	}
	if len(lines) != 1 || !strings.Contains(lines[0], "100 chunk") {
		t.Fatalf("log lines %q, want one line with the final count", lines)
	}
}
