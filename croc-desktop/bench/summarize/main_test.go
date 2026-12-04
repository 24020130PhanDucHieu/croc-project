package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseTableMd(t *testing.T) {
	rows, err := parseTable(filepath.Join("..", "results", "table.md"))
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, r := range rows {
		if r.Kind == "text" && r.RateMbps == 50 {
			found = true
			if r.StockMBps != 10.02 || r.AdaptiveMBps != 16.66 || r.NoCompressMBps != 5.12 || r.Speedup != 1.66 {
				t.Errorf("text/50 row %+v", r)
			}
		}
	}
	if !found || len(rows) < 20 {
		t.Fatalf("got %d rows, text/50 found=%v", len(rows), found)
	}
}

func TestLiteratureRows(t *testing.T) {
	rows, err := literatureRows(filepath.Join("..", "results", "lit3.csv"), "lit1", "lit3", "zstd-best")
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.Kind == "log" && r.RateMbps == 1 {
			if r.Speedup < 1.1 {
				t.Errorf("log/1 zstd-best speedup %.2f, want > 1.1 (measured 1.21)", r.Speedup)
			}
			return
		}
	}
	t.Fatal("log/1 row missing")
}

func TestLiteratureRowsEmptyCSV(t *testing.T) {
	p := filepath.Join(t.TempDir(), "empty.csv")
	if err := os.WriteFile(p, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	rows, err := literatureRows(p, "base", "lit1", "x")
	if err != nil || len(rows) != 0 {
		t.Fatalf("empty CSV: rows %v err %v, want none and no error", rows, err)
	}
}

func TestRelayRuns(t *testing.T) {
	paths, _ := filepath.Glob(filepath.Join("..", "results", "relay_par_*.csv"))
	rows, err := relayRuns(paths)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]RelayRow{}
	for _, r := range rows {
		got[r.Mode] = r
	}
	if got["buggy"].Runs == 0 || got["buggy"].Failures == 0 {
		t.Errorf("buggy relay runs %+v: want failures recorded", got["buggy"])
	}
	if got["fixed"].Runs == 0 || got["fixed"].Failures != 0 {
		t.Errorf("fixed relay runs %+v: want runs and no failures", got["fixed"])
	}
}
