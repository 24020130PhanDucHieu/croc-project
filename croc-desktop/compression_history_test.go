package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/schollz/croc/v11/src/croc"
)

func TestHistoryItemCarriesCompression(t *testing.T) {
	tm := newTransferManager()
	tm.history = newHistoryManager("")
	if _, err := tm.tryStart(true); err != nil {
		t.Fatal(err)
	}
	tm.setSendInfo([]historyFile{{Name: "a.txt", Size: 1000}}, 1, 1000, "")
	h := tm.hooks()
	h.OnProgress(croc.ProgressEvent{Filename: "a.txt", BytesDone: 500, BytesTotal: 1000,
		RawBytes: 500, WireBytes: 200, CodecMix: map[string]int64{"zstd": 500}, Side: "send"})
	time.Sleep(20 * time.Millisecond)
	h.OnProgress(croc.ProgressEvent{Filename: "a.txt", BytesDone: 1000, BytesTotal: 1000,
		RawBytes: 1000, WireBytes: 400, CodecMix: map[string]int64{"zstd": 1000}, Side: "send"})
	tm.finish(nil)

	items := tm.history.list()
	if len(items) != 1 || items[0].Compression == nil {
		t.Fatalf("want one item with compression, got %+v", items)
	}
	c := items[0].Compression
	if c.RawBytes != 1000 || c.WireBytes != 400 || c.CodecMix["zstd"] != 1000 || c.Side != "send" {
		t.Errorf("summary %+v", c)
	}
	if c.DurationMs <= 0 || c.BytesPerSec <= 0 {
		t.Errorf("duration %d ms, rate %f: want > 0", c.DurationMs, c.BytesPerSec)
	}
}

func TestHistoryNoCompressionWithoutProgress(t *testing.T) {
	tm := newTransferManager()
	tm.history = newHistoryManager("")
	if _, err := tm.tryStart(false); err != nil {
		t.Fatal(err)
	}
	tm.finish(nil)
	if c := tm.history.list()[0].Compression; c != nil {
		t.Errorf("no progress seen: want nil compression, got %+v", c)
	}
}

func TestHistoryLoadsLegacyJSONWithoutCompression(t *testing.T) {
	path := filepath.Join(t.TempDir(), "croc-desktop-history.json")
	old := `[{"id":"1","time":"2026-11-01T10:00:00Z","direction":"send","status":"completed","totalFiles":1,"totalSize":5}]`
	if err := os.WriteFile(path, []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	items := newHistoryManager(path).list()
	if len(items) != 1 || items[0].Compression != nil || items[0].TotalSize != 5 {
		t.Fatalf("legacy load: %+v", items)
	}
}

func TestSummarySameNameTwoFolders(t *testing.T) {
	tm := newTransferManager()
	tm.history = newHistoryManager("")
	if _, err := tm.tryStart(false); err != nil {
		t.Fatal(err)
	}
	// two different files called index.html (a/ and b/), compression off
	tm.recordProgress(croc.ProgressEvent{Filename: "index.html", BytesDone: 600, BytesTotal: 600, FilesDone: 0, FilesTotal: 2})
	time.Sleep(10 * time.Millisecond)
	tm.recordProgress(croc.ProgressEvent{Filename: "index.html", BytesDone: 400, BytesTotal: 400, FilesDone: 1, FilesTotal: 2})
	tm.mu.Lock()
	s := tm.summaryLocked(time.Now())
	tm.mu.Unlock()
	want := 1000.0 / (float64(s.DurationMs) / 1000)
	if s.BytesPerSec < want*0.9 {
		t.Fatalf("rate %.0f B/s counts only one file (want about %.0f)", s.BytesPerSec, want)
	}
}

func TestSummaryIgnoresResumedBytes(t *testing.T) {
	tm := newTransferManager()
	tm.history = newHistoryManager("")
	if _, err := tm.tryStart(false); err != nil {
		t.Fatal(err)
	}
	// resume: 9 MB of 10 MB were already on disk; only 1 MB moved now
	tm.recordProgress(croc.ProgressEvent{Filename: "big.bin", BytesDone: 9e6, BytesTotal: 10e6})
	time.Sleep(20 * time.Millisecond)
	tm.recordProgress(croc.ProgressEvent{Filename: "big.bin", BytesDone: 10e6, BytesTotal: 10e6})
	tm.mu.Lock()
	s := tm.summaryLocked(time.Now())
	tm.mu.Unlock()
	moved := 1e6 / (float64(s.DurationMs) / 1000)
	if s.BytesPerSec > moved*1.5 {
		t.Fatalf("rate %.0f B/s includes resumed bytes (want about %.0f)", s.BytesPerSec, moved)
	}
}
