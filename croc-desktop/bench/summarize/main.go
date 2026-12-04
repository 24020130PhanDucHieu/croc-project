// Command summarize turns the measured benchmark results into the JSON the
// desktop app embeds for its Benchmark tab. It only copies and averages
// numbers already in bench/results; nothing is typed by hand.
//
//	go run ./bench/summarize -out benchdata/summary.json
package main

import (
	"bufio"
	"encoding/csv"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// FinalRow is one line of bench/results/table.md: stock croc vs adaptive.
type FinalRow struct {
	Kind           string  `json:"kind"`
	RateMbps       float64 `json:"rateMbps"`
	StockMBps      float64 `json:"stockMBps"`
	NoCompressMBps float64 `json:"noCompressMBps"`
	AdaptiveMBps   float64 `json:"adaptiveMBps"`
	Speedup        float64 `json:"speedup"` // the table's adaptive / stock column
	WireRatio      float64 `json:"wireRatio"` // adaptive wire bytes / stock wire bytes
	Reps           string  `json:"reps"`
}

// LitRow compares two builds from one literature-improvement CSV.
type LitRow struct {
	Technique string  `json:"technique"`
	Kind      string  `json:"kind"`
	RateMbps  float64 `json:"rateMbps"`
	Base      string  `json:"base"`
	New       string  `json:"new"`
	BaseMBps  float64 `json:"baseMBps"`
	NewMBps   float64 `json:"newMBps"`
	Speedup   float64 `json:"speedup"`
	Reps      int     `json:"reps"`
	Source    string  `json:"source"`
}

// RelayRow counts parallel relay handshake runs and the ones that failed
// (hash not verified), per relay build.
type RelayRow struct {
	Mode     string   `json:"mode"` // buggy | fixed
	Runs     int      `json:"runs"`
	Failures int      `json:"failures"`
	Sources  []string `json:"sources"`
}

// Summary is the embedded file.
type Summary struct {
	Final      []FinalRow `json:"final"`
	Literature []LitRow   `json:"literature"`
	Relay      []RelayRow `json:"relay"`
	Sources    []string   `json:"sources"`
}

// relayRuns counts runs and failures per mode across the relay CSVs.
func relayRuns(paths []string) ([]RelayRow, error) {
	byMode := map[string]*RelayRow{}
	var order []string
	for _, p := range paths {
		f, err := os.Open(p)
		if err != nil {
			return nil, err
		}
		recs, err := csv.NewReader(f).ReadAll()
		f.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		if len(recs) == 0 {
			continue
		}
		for _, r := range recs[1:] {
			if len(r) < 8 {
				continue
			}
			row := byMode[r[2]]
			if row == nil {
				row = &RelayRow{Mode: r[2]}
				byMode[r[2]] = row
				order = append(order, r[2])
			}
			row.Runs++
			if r[7] != "true" {
				row.Failures++
			}
			if n := len(row.Sources); n == 0 || row.Sources[n-1] != filepath.Base(p) {
				row.Sources = append(row.Sources, filepath.Base(p))
			}
		}
	}
	sort.Strings(order)
	out := make([]RelayRow, 0, len(order))
	for _, m := range order {
		out = append(out, *byMode[m])
	}
	return out, nil
}

var kindNames = map[string]string{
	"Văn bản":                     "text",
	"Log":                         "log",
	"Ngẫu nhiên":                  "random",
	"Zip (không nén được)":        "zip",
	"Nửa văn bản, nửa ngẫu nhiên": "mixed",
}

func num(s string) (float64, error) {
	s = strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(s), "×"))
	return strconv.ParseFloat(s, 64)
}

// parseTable reads the markdown results table.
func parseTable(path string) ([]FinalRow, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var rows []FinalRow
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(line, "|") {
			continue
		}
		cells := strings.Split(strings.Trim(line, "|"), "|")
		if len(cells) < 8 {
			continue
		}
		kind, ok := kindNames[strings.TrimSpace(cells[0])]
		if !ok {
			continue // header, separator or unknown row
		}
		var v [6]float64
		for i, c := range []int{1, 2, 3, 4, 6, 5} {
			if v[i], err = num(cells[c]); err != nil {
				return nil, fmt.Errorf("%s: %q: %w", path, line, err)
			}
		}
		rows = append(rows, FinalRow{Kind: kind, RateMbps: v[0], StockMBps: v[1], NoCompressMBps: v[2],
			AdaptiveMBps: v[3], Speedup: v[5], WireRatio: v[4], Reps: strings.TrimSpace(cells[7])})
	}
	return rows, sc.Err()
}

// literatureRows averages MB/s (hash-verified reps only) per kind and rate
// for modes base and next in the given CSV files, keeping cells both have.
func literatureRows(path, base, next, technique string, more ...string) ([]LitRow, error) {
	type key struct {
		kind string
		rate float64
		mode string
	}
	sum := map[key]float64{}
	cnt := map[key]int{}
	for _, p := range append([]string{path}, more...) {
		f, err := os.Open(p)
		if err != nil {
			return nil, err
		}
		recs, err := csv.NewReader(f).ReadAll()
		f.Close()
		if err != nil {
			return nil, fmt.Errorf("%s: %w", p, err)
		}
		if len(recs) == 0 {
			continue // empty file: no header, no rows
		}
		for _, r := range recs[1:] {
			if len(r) < 8 || r[7] != "true" {
				continue
			}
			rate, err1 := strconv.ParseFloat(r[1], 64)
			size, err2 := strconv.ParseFloat(r[4], 64)
			sec, err3 := strconv.ParseFloat(r[5], 64)
			if err1 != nil || err2 != nil || err3 != nil || sec <= 0 {
				continue
			}
			k := key{r[0], rate, r[2]}
			sum[k] += size / sec / 1e6
			cnt[k]++
		}
	}
	var rows []LitRow
	for k, n := range cnt {
		if k.mode != base {
			continue
		}
		nk := key{k.kind, k.rate, next}
		if cnt[nk] == 0 {
			continue
		}
		b, x := sum[k]/float64(n), sum[nk]/float64(cnt[nk])
		rows = append(rows, LitRow{Technique: technique, Kind: k.kind, RateMbps: k.rate, Base: base, New: next,
			BaseMBps: round(b), NewMBps: round(x), Speedup: round(x / b), Reps: min(n, cnt[nk]),
			Source: filepath.Base(path)})
	}
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Kind != rows[j].Kind {
			return rows[i].Kind < rows[j].Kind
		}
		return rows[i].RateMbps < rows[j].RateMbps
	})
	return rows, nil
}

func round(v float64) float64 { return float64(int64(v*100+0.5)) / 100 }

func main() {
	dir := flag.String("dir", "bench/results", "results directory")
	out := flag.String("out", "benchdata/summary.json", "output file")
	flag.Parse()
	var s Summary
	var err error
	if s.Final, err = parseTable(filepath.Join(*dir, "table.md")); err != nil {
		fail(err)
	}
	lit1, err := literatureRows(filepath.Join(*dir, "lit1.csv"), "base", "lit1", "backoff-entropy")
	if err != nil {
		fail(err)
	}
	lit3, err := literatureRows(filepath.Join(*dir, "lit3.csv"), "lit1", "lit3", "zstd-best",
		filepath.Join(*dir, "lit3_text50.csv"))
	if err != nil {
		fail(err)
	}
	s.Literature = append(lit1, lit3...)
	relayFiles, _ := filepath.Glob(filepath.Join(*dir, "relay_par_*.csv"))
	if s.Relay, err = relayRuns(relayFiles); err != nil {
		fail(err)
	}
	s.Sources = []string{"bench/results/table.md", "bench/results/lit1.csv", "bench/results/lit3.csv", "bench/results/lit3_text50.csv", "bench/results/relay_par_*.csv"}
	b, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		fail(err)
	}
	if err := os.WriteFile(*out, append(b, '\n'), 0o644); err != nil {
		fail(err)
	}
	fmt.Printf("wrote %s: %d final rows, %d literature rows\n", *out, len(s.Final), len(s.Literature))
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
