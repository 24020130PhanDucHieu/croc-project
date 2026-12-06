package main

import (
	"context"
	"encoding/csv"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"croc-desktop/bench/autoeval"
)

// TestAutoEval measures the automatic technique choice against the fixed
// presets on real files. It takes an hour, so it only runs on request:
//
//	AUTOEVAL=1 go test -run TestAutoEval -timeout 4h .
//
// Optional: AUTOEVAL_DIR (default D:\croc-test), AUTOEVAL_OUT (default
// bench/results/autoeval), AUTOEVAL_FILES (name substring), AUTOEVAL_RATES
// (Mbit/s list, default 1,10,100), AUTOEVAL_REPS (default 3).
//
// For each file and link rate the sender sends the same bytes with every
// fixed preset, interleaved over the repetitions, through the same throttled
// local relay the Send tab's comparison uses. The automatic mode is asked once
// (told the simulated link speed); its result is the measurement of
// the preset whose technique set it chose, so noise cannot favour it.
func TestAutoEval(t *testing.T) {
	if os.Getenv("AUTOEVAL") == "" {
		t.Skip("set AUTOEVAL=1 to run the (long) evaluation")
	}
	dir := envOr("AUTOEVAL_DIR", `D:\croc-test`)
	out := envOr("AUTOEVAL_OUT", "bench/results/autoeval")
	rates := parseFloats(envOr("AUTOEVAL_RATES", "1,10,100"))
	reps, _ := strconv.Atoi(envOr("AUTOEVAL_REPS", "3"))
	filter := os.Getenv("AUTOEVAL_FILES")

	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var files []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasPrefix(e.Name(), "test-") || !strings.Contains(e.Name(), filter) || skipped(e.Name()) {
			continue
		}
		files = append(files, filepath.Join(dir, e.Name()))
	}
	sort.Strings(files)
	if len(files) == 0 {
		t.Fatalf("no test-* files in %s", dir)
	}

	presets := techniquePresetList()
	work := t.TempDir()
	var runs []autoeval.Run
	var choices []autoeval.Choice
	for _, f := range files {
		for _, rate := range rates {
			// size the data so an uncompressed transfer lasts about 20 s
			size := int64(rate * 1e6 / 8 * 20)
			size = max(2<<20, min(size, 24<<20))
			path, _, err := prepareCompareSource(work, compareSource{Path: f}, size)
			if err != nil {
				t.Fatal(err)
			}
			want, err := sha256File(path)
			if err != nil {
				t.Fatal(err)
			}

			app := newAutoApp(t, "")
			start := time.Now()
			// tell Auto the simulated link: rate Mbit/s on the wire = rate/8 MB/s
			advice := app.analyze([]string{path}, &injectedLink{rate / 8, "đường truyền giả lập"})
			analyze := time.Since(start).Seconds()
			chosen := ""
			for _, p := range presets {
				if p.Tech == advice.Tech {
					chosen = p.ID
				}
			}
			all := append([]techniquePreset{}, presets...)
			if chosen == "" { // e.g. a set no preset has: measure it as its own entry
				chosen = "auto-custom"
				all = append(all, techniquePreset{ID: chosen, Name: chosen, Tech: advice.Tech})
			}
			choices = append(choices, autoeval.Choice{File: filepath.Base(f), RateMbps: rate, Preset: chosen,
				Class: advice.Class, Reason: advice.Reason, AnalyzeSecs: analyze})

			for rep := 1; rep <= reps; rep++ {
				for i := range all {
					p := all[(i+rep)%len(all)] // rotate the order so none is always first
					r, err := runBenchVariant(context.Background(), p.ID, p.Tech, path, want, rate, work,
						func(string, interface{}) {}, eventCompareProgress)
					if err != nil {
						t.Logf("FAIL %s %gMbps %s rep%d: %v", filepath.Base(f), rate, p.ID, rep, err)
					}
					runs = append(runs, autoeval.Run{File: filepath.Base(f), RateMbps: rate, Preset: p.ID, Rep: rep,
						Seconds: r.Seconds, WireBytes: r.WireBytes, OK: err == nil && r.HashOK})
					t.Logf("%-32s %6gMbps %-9s rep%d %7.2fs wire=%d ok=%v", filepath.Base(f), rate, p.ID, rep, r.Seconds, r.WireBytes, err == nil && r.HashOK)
				}
			}
			if path != f { // a file under the size cap is sent as is: never delete the original
				os.Remove(path)
			}
			writeEvalFiles(t, out, runs, choices) // after every cell: a stopped run keeps its data
		}
	}
}

// skipped reports whether AUTOEVAL_SKIP (comma list of name substrings) names
// the file: a stopped run is resumed by skipping what it already measured.
func skipped(name string) bool {
	for _, s := range strings.Split(os.Getenv("AUTOEVAL_SKIP"), ",") {
		if s = strings.TrimSpace(s); s != "" && strings.Contains(name, s) {
			return true
		}
	}
	return false
}

func envOr(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func parseFloats(s string) []float64 {
	var out []float64
	for _, p := range strings.Split(s, ",") {
		if v, err := strconv.ParseFloat(strings.TrimSpace(p), 64); err == nil {
			out = append(out, v)
		}
	}
	return out
}

func writeEvalFiles(t *testing.T, base string, runs []autoeval.Run, choices []autoeval.Choice) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(base), 0o755); err != nil {
		t.Fatal(err)
	}
	write := func(path string, rows [][]string) {
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		w := csv.NewWriter(f)
		w.WriteAll(rows)
	}
	rows := [][]string{{"file", "rate_mbps", "preset", "rep", "seconds", "wire_bytes", "ok"}}
	for _, r := range runs {
		rows = append(rows, []string{r.File, fmt.Sprint(r.RateMbps), r.Preset, fmt.Sprint(r.Rep),
			fmt.Sprintf("%.2f", r.Seconds), fmt.Sprint(r.WireBytes), fmt.Sprint(r.OK)})
	}
	write(base+"-runs.csv", rows)
	rows = [][]string{{"file", "rate_mbps", "preset", "class", "analyze_s", "reason"}}
	for _, c := range choices {
		rows = append(rows, []string{c.File, fmt.Sprint(c.RateMbps), c.Preset, c.Class, fmt.Sprintf("%.2f", c.AnalyzeSecs), c.Reason})
	}
	write(base+"-choices.csv", rows)
	rep := autoeval.Summarize(runs, choices)
	t.Logf("auto within %.0f%% of the best fixed preset in %d/%d cells; %d violation(s)",
		autoeval.Tolerance*100, rep.Within, rep.Total, len(rep.Violations))
}
