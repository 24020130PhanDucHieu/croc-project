package main

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunCompareTwoPresets(t *testing.T) {
	a := NewApp()
	presets, err := a.presetsByID([]string{"croc-goc", "toi-uu"})
	if err != nil {
		t.Fatal(err)
	}
	var progress int
	emit := func(ev string, _ interface{}) {
		if ev == eventCompareProgress {
			progress++
		}
	}
	res, err := runCompare(context.Background(), compareSource{Kind: "text", SizeMB: 3}, presets, 50, emit)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != 2 || res[0].Preset != "croc-goc" || res[1].Preset != "toi-uu" {
		t.Fatalf("results %+v", res)
	}
	for _, r := range res {
		if !r.HashOK || r.Seconds <= 0 || r.WireBytes <= 0 || r.Label == "" {
			t.Errorf("result %+v", r)
		}
	}
	if res[1].WireBytes >= res[0].WireBytes {
		t.Errorf("optimised wire %d >= croc gốc wire %d", res[1].WireBytes, res[0].WireBytes)
	}
	if progress == 0 {
		t.Error("no compare:progress events")
	}
}

func TestCompareValidates(t *testing.T) {
	a := NewApp()
	if _, err := a.presetsByID([]string{"nope"}); err == nil {
		t.Error("unknown preset accepted")
	}
	if err := a.RunCompare(nil, "text", 10, 4, []string{"toi-uu"}); err == nil {
		t.Error("a single preset is not a comparison")
	}
	if err := a.RunCompare(nil, "bogus", 10, 4, []string{"croc-goc", "toi-uu"}); err == nil {
		t.Error("unknown dataset accepted")
	}
	if err := a.RunCompare(nil, "text", 5000, 4, []string{"croc-goc", "toi-uu"}); err == nil {
		t.Error("absurd bandwidth accepted")
	}
}

func TestCompareRefusedWhileTransferRunning(t *testing.T) {
	a := NewApp()
	a.tm.history = newHistoryManager("")
	if _, err := a.tm.tryStart(true); err != nil {
		t.Fatal(err)
	}
	defer a.tm.reset()
	err := a.RunCompare(nil, "text", 50, 2, []string{"croc-goc", "toi-uu"})
	if err == nil || !strings.Contains(err.Error(), "in progress") {
		t.Fatalf("want in-progress refusal, got %v", err)
	}
}

func TestCompareSourceTruncatesLargeFiles(t *testing.T) {
	dir := t.TempDir()
	big := filepath.Join(dir, "big.bin")
	if err := os.WriteFile(big, make([]byte, 3<<20), 0o644); err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	src, truncated, err := prepareCompareSource(work, compareSource{Path: big}, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	st, _ := os.Stat(src)
	if st.Size() != 1<<20 || !truncated {
		t.Fatalf("size %d truncated %v, want 1 MiB and truncated", st.Size(), truncated)
	}
	small := filepath.Join(dir, "small.bin")
	os.WriteFile(small, make([]byte, 100), 0o644)
	src, truncated, err = prepareCompareSource(work, compareSource{Path: small}, 1<<20)
	if err != nil || truncated || filepath.Base(src) != "small.bin" {
		t.Fatalf("small file: %s truncated=%v err=%v", src, truncated, err)
	}
}
