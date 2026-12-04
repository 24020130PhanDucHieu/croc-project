package autoeval

import (
	"strings"
	"testing"
)

func TestReadRunsAndChoices(t *testing.T) {
	runs, err := ReadRuns(strings.NewReader("file,rate_mbps,preset,rep,seconds,wire_bytes,ok\na.bin,10,croc-goc,1,2.5,1000,true\na.bin,10,toi-uu,1,2.0,900,false\n"))
	if err != nil || len(runs) != 2 {
		t.Fatalf("runs = %v, err = %v", runs, err)
	}
	if runs[0] != (Run{File: "a.bin", RateMbps: 10, Preset: "croc-goc", Rep: 1, Seconds: 2.5, WireBytes: 1000, OK: true}) || runs[1].OK {
		t.Errorf("unexpected runs: %+v", runs)
	}
	choices, err := ReadChoices(strings.NewReader("file,rate_mbps,preset,class,analyze_s,reason\na.bin,10,toi-uu,text,0.04,\"vì sao, có dấu phẩy\"\n"))
	if err != nil || len(choices) != 1 {
		t.Fatalf("choices = %v, err = %v", choices, err)
	}
	if c := choices[0]; c.Preset != "toi-uu" || c.Class != "text" || c.AnalyzeSecs != 0.04 || c.Reason != "vì sao, có dấu phẩy" {
		t.Errorf("unexpected choice: %+v", c)
	}
}

func TestReadRejectsMalformed(t *testing.T) {
	if _, err := ReadRuns(strings.NewReader("file,rate_mbps,preset,rep,seconds,wire_bytes,ok\na,x,p,1,1,1,true\n")); err == nil {
		t.Error("a non-numeric rate must be an error, not a silent zero")
	}
	if _, err := ReadRuns(strings.NewReader("file,rate_mbps\na,1\n")); err == nil {
		t.Error("a short row must be an error")
	}
}

func TestMergeLaterOverridesSameCell(t *testing.T) {
	ra := []Run{{File: "a", RateMbps: 1, Preset: "p", Seconds: 9}, {File: "b", RateMbps: 1, Preset: "p", Seconds: 3}}
	ca := []Choice{{File: "a", RateMbps: 1, Preset: "p"}, {File: "b", RateMbps: 1, Preset: "p"}}
	rb := []Run{{File: "a", RateMbps: 1, Preset: "p", Seconds: 2}}
	cb := []Choice{{File: "a", RateMbps: 1, Preset: "q"}}
	runs, choices := Merge(ra, ca, rb, cb)
	if len(runs) != 2 || len(choices) != 2 {
		t.Fatalf("runs=%v choices=%v", runs, choices)
	}
	for _, r := range runs {
		if r.File == "a" && r.Seconds != 2 {
			t.Errorf("cell a/1 kept the old run: %+v", r)
		}
	}
	for _, c := range choices {
		if c.File == "a" && c.Preset != "q" {
			t.Errorf("cell a/1 kept the old choice: %+v", c)
		}
	}
}

func TestMarkdownListsEveryCellAndViolation(t *testing.T) {
	rep := Summarize(
		[]Run{
			{File: "f", RateMbps: 1, Preset: "croc-goc", Rep: 1, Seconds: 10, OK: true},
			{File: "f", RateMbps: 1, Preset: "toi-uu", Rep: 1, Seconds: 5, OK: true},
		},
		[]Choice{{File: "f", RateMbps: 1, Preset: "croc-goc", Class: "text"}})
	md := Markdown(rep)
	for _, want := range []string{"| f |", "croc-goc", "toi-uu", "0/1", "Vi phạm"} {
		if !strings.Contains(md, want) {
			t.Errorf("markdown lacks %q:\n%s", want, md)
		}
	}
}
