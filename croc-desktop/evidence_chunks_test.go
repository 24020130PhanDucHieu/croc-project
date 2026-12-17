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
