package main

import (
	"os"
	"strings"
	"testing"
)

// TestEvidenceFirstChunksOfSmallFile sends a small text file through a real
// local transfer and prints the controller's log lines and per-chunk records.
func TestEvidenceFirstChunksOfSmallFile(t *testing.T) {
	src := t.TempDir() + string(os.PathSeparator) + "small.txt"
	if err := os.WriteFile(src, []byte(strings.Repeat("croc evidence line: the quick brown fox. ", 8000)), 0o644); err != nil { // ~320 KB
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
	for _, e := range sender.lm.list() {
		if e.Source == "controller" {
			t.Log(e.Message)
		}
	}
	rep := sender.GetMonitorReport()
	if len(rep.Decisions) == 0 || rep.Decisions[0].Kind != "start" {
		t.Fatalf("the first decision must be start, got %+v", rep.Decisions)
	}
	results, switched := 0, false
	for _, d := range rep.Decisions {
		if d.Kind == "measure-result" {
			results++
		}
		if d.Kind == "switch" && len(d.Costs) >= 3 {
			switched = true
		}
		t.Logf("DEC #%d kind=%s to=%s costs=%v", d.Chunk, d.Kind, d.To, d.Costs)
	}
	if results < 2 || !switched {
		t.Fatalf("want >=2 measure-result events and a switch with a full cost table, got %d / %v", results, switched)
	}
	t.Logf("chunks=%d perCodec=%v", rep.Chunks.Count, rep.Chunks.PerCodec)
}

// TestChunkLogHoldsEveryChunkOfARealSend sends ~3 MB and checks the paged log
// and the CSV export hold every chunk the controller processed.
func TestChunkLogHoldsEveryChunkOfARealSend(t *testing.T) {
	src := t.TempDir() + string(os.PathSeparator) + "big.txt"
	if err := os.WriteFile(src, []byte(strings.Repeat("croc chunk log line: the quick brown fox jumps. ", 63000)), 0o644); err != nil { // ~3 MB
		t.Fatal(err)
	}
	sender, senderLog := newTestApp()
	receiver, receiverLog := newTestApp()
	receiverLog.onAccept = func() { receiver.RespondAccept(true) }
	exportDir := t.TempDir()
	sender.settings.DownloadDir = exportDir
	code, err := sender.StartSend([]string{src})
	if err != nil {
		t.Fatal(err)
	}
	if err := receiver.StartReceive(code, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	waitDone(t, receiverLog, "receive")
	waitDone(t, senderLog, "send")
	rep := sender.GetMonitorReport()
	var sum int64
	for _, n := range rep.Chunks.PerCodec {
		sum += n
	}
	if sum < 90 || sum != rep.Chunks.Count {
		t.Fatalf("controller processed %d chunks, perCodec sum %d", rep.Chunks.Count, sum)
	}
	var rows int
	seen := map[int64]bool{}
	var first ChunkLogPageResult
	for off := 0; ; off += 500 {
		p := sender.ChunkLogPage(off, 500, "")
		if off == 0 {
			first = p
		}
		if len(p.Rows) == 0 {
			break
		}
		for _, r := range p.Rows {
			if seen[r.Seq] {
				t.Fatalf("seq %d twice", r.Seq)
			}
			seen[r.Seq] = true
			rows++
		}
	}
	if first.Total+first.Dropped != sum || int64(rows) != first.Total || first.Active {
		t.Fatalf("log total=%d dropped=%d rows=%d, controller=%d active=%v", first.Total, first.Dropped, rows, sum, first.Active)
	}
	if first.Dropped != 0 {
		t.Logf("note: %d chunks were dropped and reported as such", first.Dropped)
	}
	if d := sender.DecisionLogPage(0, 500, ""); d.Total == 0 || d.Rows[0].Kind != "start" {
		t.Fatalf("decision log: %+v", d)
	}
	// "start" has no cost table (no link yet); some later chunk must point at
	// a switch decision whose cost table DecisionBySeq returns.
	found, withDecSeq := false, int64(0)
	for off := 0; !found; off += 500 {
		p := sender.ChunkLogPage(off, 500, "")
		if len(p.Rows) == 0 {
			break
		}
		for _, r := range p.Rows {
			if r.DecisionSeq > 0 {
				withDecSeq = r.DecisionSeq
				if lk := sender.DecisionBySeq(r.DecisionSeq); lk.Found && len(lk.Decision.Costs) > 0 {
					found = true
					break
				}
			}
		}
	}
	if withDecSeq == 0 || !found {
		t.Fatalf("no chunk points at a decision with costs (last decisionSeq %d)", withDecSeq)
	}
	tp := sender.DecisionTerminalPage(0, 500, "", "")
	if tp.Total == 0 || len(tp.Lines) == 0 || tp.Lines[0].Text == "" {
		t.Fatalf("terminal page: %+v", tp)
	}
	dlog, err := sender.ExportDecisionLog()
	if err != nil {
		t.Fatal(err)
	}
	db, _ := os.ReadFile(dlog)
	dl := strings.Split(strings.TrimRight(string(db), "\n"), "\n")
	if int64(len(dl)) != tp.Total || !strings.HasPrefix(dl[0], "[") {
		t.Fatalf("decision log %d lines, want %d: %q", len(dl), tp.Total, dl[0])
	}
	if got := receiver.ChunkLogPage(0, 10, ""); got.Total != 0 {
		t.Fatalf("receiver must not log chunks, got %d", got.Total)
	}
	path, err := sender.ExportChunkLog()
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if lines[0] != "seq,codec,raw_bytes,wire_bytes,entropy,enc_us,send_us" || int64(len(lines)-1) != first.Total {
		t.Fatalf("csv has %d lines (header %q), want %d chunks", len(lines), lines[0], first.Total)
	}
	path2, err := sender.ExportChunkLog()
	if err != nil || path2 == path {
		t.Fatalf("second export must not overwrite: %q %v", path2, err)
	}
}
