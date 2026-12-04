package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/schollz/croc/v11/src/croc"
)

func exportRuns() []runRecord {
	ok := true
	now := time.Date(2026, 12, 4, 20, 0, 0, 0, time.UTC)
	base := runRecord{ID: "r1", StartedAt: now, Source: "truyền", Side: "send", FileName: "test-log-50mb.log",
		SizeBytes: 52 << 20, TechniqueName: "croc gốc", Technique: croc.Technique{}, DurationMs: 8000, MBps: 6.5,
		RawBytes: 52 << 20, WireBytes: 34 << 20, SavedPct: 35, HashOK: &ok, Status: "completed",
		Series: []seriesPoint{{T: 0, Eff: 5e6, Wire: 5e6}, {T: 250, Eff: 6e6, Wire: 6e6}}}
	opt := base
	opt.ID, opt.TechniqueName, opt.Technique = "r2", "Tối ưu (mặc định)", croc.DefaultTechnique()
	opt.DurationMs, opt.MBps, opt.WireBytes, opt.SavedPct = 4000, 13, 17<<20, 68
	opt.CodecMix = map[string]int64{"s2": 30 << 20, "zstd": 22 << 20}
	opt.Note = "lần đo <chuẩn> & \"tốt\""
	opt.StartedAt = now.Add(time.Minute)
	evil := base
	evil.ID, evil.FileName, evil.Note, evil.TechniqueName = "r3", "=HYPERLINK(\"x\")", "+cmd|' /C calc'!A0", "tuỳ chọn"
	evil.StartedAt = now.Add(2 * time.Minute)
	return []runRecord{base, opt, evil}
}

func TestRunsCSVIsExcelSafe(t *testing.T) {
	b := runsCSV(exportRuns())
	if !bytes.HasPrefix(b, []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatal("missing UTF-8 BOM: Excel would garble Vietnamese")
	}
	rows, err := csv.NewReader(bytes.NewReader(b[3:])).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 4 {
		t.Fatalf("%d rows, want header + 3", len(rows))
	}
	for i, r := range rows {
		if len(r) != len(rows[0]) {
			t.Fatalf("row %d has %d columns, header %d", i, len(r), len(rows[0]))
		}
	}
	idx := map[string]int{}
	for i, h := range rows[0] {
		idx[h] = i
	}
	if rows[2][idx["Bộ kỹ thuật"]] != "Tối ưu (mặc định)" || !strings.Contains(rows[2][idx["Ghi chú"]], "tốt") {
		t.Errorf("Vietnamese or quoting lost: %q / %q", rows[2][idx["Bộ kỹ thuật"]], rows[2][idx["Ghi chú"]])
	}
	if got := rows[2][idx["Nhanh hơn croc gốc (×)"]]; got != "2.00" {
		t.Errorf("speedup %q, want 2.00 (8 s / 4 s, same file)", got)
	}
	if got := rows[1][idx["Nhanh hơn croc gốc (×)"]]; got != "1.00" {
		t.Errorf("baseline speedup %q, want 1.00", got)
	}
	for _, cell := range []string{rows[3][idx["File"]], rows[3][idx["Ghi chú"]]} {
		if !strings.HasPrefix(cell, "'") {
			t.Errorf("cell %q starts with a formula character and must be neutralised", cell)
		}
	}
}

func TestRunsReportHTML(t *testing.T) {
	html := string(runsReport(exportRuns(), reportMeta{GeneratedAt: time.Date(2026, 12, 4, 21, 0, 0, 0, time.UTC),
		OS: "windows/amd64", AppVersion: "test", CrocVersion: "11.5.4"}))
	for _, want := range []string{"test-log-50mb.log", "Tối ưu (mặc định)", "croc gốc", "2,00×", "11.5.4", "<!doctype html>"} {
		if !strings.Contains(html, want) {
			t.Errorf("report lacks %q", want)
		}
	}
	if n := strings.Count(html, "<svg"); n < 4 {
		t.Errorf("%d charts, want at least 4", n)
	}
	if strings.Contains(html, "<script") || strings.Contains(html, "<chuẩn>") {
		t.Error("notes must be HTML-escaped")
	}
	for _, leak := range []string{`D:\`, `C:\`, "/home/"} {
		if strings.Contains(html, leak) {
			t.Errorf("local path leaked: %q", leak)
		}
	}
	if !strings.Contains(html, "@media print") {
		t.Error("no print stylesheet: the report is meant to be printed to PDF")
	}
}

func TestExportRunsWritesFiles(t *testing.T) {
	a := NewApp()
	a.tm.runs = newRunStore("")
	for _, r := range exportRuns() {
		a.tm.runs.Add(r)
	}
	dir := t.TempDir()
	a.settings.DownloadDir = dir
	ids := []string{}
	for _, r := range a.ListRuns() {
		ids = append(ids, r.ID)
	}
	for name, fn := range map[string]func([]string) (string, error){".csv": a.ExportRunsCSV, ".json": a.ExportRunsJSON, ".html": a.ExportRunsReport} {
		p, err := fn(ids)
		if err != nil || !strings.HasSuffix(p, name) {
			t.Fatalf("%s export: %q %v", name, p, err)
		}
		b, err := os.ReadFile(p)
		if err != nil || len(b) == 0 {
			t.Fatalf("%s file empty: %v", name, err)
		}
		if name == ".json" {
			var got []runRecord
			if err := json.Unmarshal(b, &got); err != nil || len(got) != 3 || len(got[0].Series)+len(got[1].Series)+len(got[2].Series) == 0 {
				t.Errorf("json round trip: %v len=%d", err, len(got))
			}
		}
	}
	if _, err := a.ExportRunsCSV([]string{"nope"}); err == nil {
		t.Error("exporting only unknown ids must fail, not write an empty file")
	}
}

func TestGroupingRoundsHalfUpAndSeparatesSides(t *testing.T) {
	a := runRecord{FileName: "f", SizeBytes: 1, RateLimitMbps: 2.5, Side: "send"}
	b := runRecord{FileName: "f", SizeBytes: 1, RateLimitMbps: 3, Side: "send"}
	if groupKey(a) != groupKey(b) {
		t.Error("2.5 and 3 Mbps must group together (round half up, as the screen does)")
	}
	r := runRecord{FileName: "f", SizeBytes: 1, Side: "receive"}
	if groupKey(a) == groupKey(r) {
		t.Error("sender and receiver runs must not share a baseline")
	}
}

func TestReportSurvivesEmptyCodecMixAndNoWire(t *testing.T) {
	r := exportRuns()
	r[1].CodecMix = map[string]int64{"s2": 0}
	r[0].WireBytes = 0
	html := string(runsReport(r, reportMeta{GeneratedAt: time.Now()}))
	if strings.Contains(html, "NaN") || strings.Contains(html, "Inf") {
		t.Fatal("report contains NaN/Inf")
	}
}

func TestTwoExportsInOneSecondDoNotCollide(t *testing.T) {
	a := NewApp()
	a.tm.runs = newRunStore("")
	for _, r := range exportRuns() {
		a.tm.runs.Add(r)
	}
	a.settings.DownloadDir = t.TempDir()
	p1, err1 := a.ExportRunsCSV(nil)
	p2, err2 := a.ExportRunsCSV(nil)
	if err1 != nil || err2 != nil || p1 == p2 {
		t.Fatalf("paths %q %q errs %v %v", p1, p2, err1, err2)
	}
}
