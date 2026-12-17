package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func stepTitles(steps []processStep) string {
	var b strings.Builder
	for _, s := range steps {
		b.WriteString(s.Title + "|")
	}
	return b.String()
}

func TestExplainAnalysisKnownLinkHasCostTable(t *testing.T) {
	s := sampleLog
	s.TotalBytes = 50 << 20
	a := decideTechnique(s, 5, true)
	a.LinkSource = "lịch sử"
	steps := explainAnalysis(s, 5, true, 0, a)
	titles := stepTitles(steps)
	for _, want := range []string{"Lấy mẫu dữ liệu", "Tốc độ link", "Phân loại dữ liệu", "Bảng chi phí", "Kết quả"} {
		if !strings.Contains(titles, want) {
			t.Fatalf("missing step %q in %s", want, titles)
		}
	}
	for _, st := range steps {
		if strings.HasPrefix(st.Title, "Bảng chi phí") {
			if len(st.Rows) != 3 {
				t.Fatalf("cost table rows = %d, want 3 (stored, light, full)", len(st.Rows))
			}
			best := 0
			for _, r := range st.Rows {
				if r.Best {
					best++
				}
			}
			if best != 1 {
				t.Fatalf("exactly one row must be marked best, got %d", best)
			}
		}
	}
}

func TestExplainAnalysisUnknownLinkListsGrid(t *testing.T) {
	s := sampleLog
	s.TotalBytes = 50 << 20
	a := decideTechnique(s, 0, false)
	steps := explainAnalysis(s, 0, false, 0, a)
	for _, st := range steps {
		if strings.Contains(st.Title, "các mức link giả định") {
			if len(st.Rows) != len(unknownLinkGrid) {
				t.Fatalf("rows = %d, want %d", len(st.Rows), len(unknownLinkGrid))
			}
			return
		}
	}
	t.Fatalf("no grid step in %s", stepTitles(steps))
}

func TestExplainAnalysisIncludesRepackWhenSampled(t *testing.T) {
	s := sampleRandom
	s.TotalBytes = 40 << 20
	s.RepackBytes = 40 << 20
	s.RepackRatio = 0.5
	s.RepackMBps = 10
	a := decideTechnique(s, 1, true)
	steps := explainAnalysis(s, 1, true, 0, a)
	if !strings.Contains(stepTitles(steps), "Giải nén rồi nén lại: bật") {
		t.Fatalf("repack step missing: %s", stepTitles(steps))
	}
}

func TestExplainDoesNotChangeDecision(t *testing.T) {
	s := sampleLog
	s.TotalBytes = 50 << 20
	a := decideTechnique(s, 5, true)
	before := a.Tech
	_ = explainAnalysis(s, 5, true, 0, a)
	if a.Tech != before {
		t.Fatal("explainAnalysis must not alter the advice")
	}
}

func TestStageAndRestoreEmitSteps(t *testing.T) {
	dir := t.TempDir()
	xlsx := filepath.Join(dir, "report.xlsx")
	makePackableXlsx(t, xlsx)

	var got []processStep
	sink := stepSink(func(s processStep) { got = append(got, s) })
	staged, cleanup, err := stageRepackLogged([]string{xlsx}, sink)
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	if len(got) != 1 || got[0].Phase != "repack" || got[0].Level != "ok" || len(got[0].Rows) != 4 || got[0].At == 0 {
		t.Fatalf("unexpected repack steps: %+v", got)
	}

	recv := t.TempDir()
	pack := filepath.Join(recv, filepath.Base(staged[0]))
	b, _ := os.ReadFile(staged[0])
	if err := os.WriteFile(pack, b, 0o644); err != nil {
		t.Fatal(err)
	}
	got = nil
	restored, failed := restoreRepackedLogged(recv, []string{filepath.Base(pack)}, nil, sink)
	if len(failed) != 0 || len(restored) != 1 {
		t.Fatalf("restore: %v %v", restored, failed)
	}
	if len(got) != 1 || got[0].Phase != "restore" || got[0].Level != "ok" {
		t.Fatalf("unexpected restore steps: %+v", got)
	}
}

func TestRestoreFailureIsLogged(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "bad.xlsx.crocpack"), []byte("not a pack"), 0o644); err != nil {
		t.Fatal(err)
	}
	var got []processStep
	_, failed := restoreRepackedLogged(dir, []string{"bad.xlsx.crocpack"}, nil, func(s processStep) { got = append(got, s) })
	if len(failed) != 1 || len(got) != 1 || got[0].Level != "warn" {
		t.Fatalf("failed=%v steps=%+v", failed, got)
	}
}

func TestNilSinkIsSafe(t *testing.T) {
	var s stepSink
	s.send("repack", "ok", "x", "y") // must not panic
}
