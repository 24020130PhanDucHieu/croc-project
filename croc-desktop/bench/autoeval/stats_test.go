package autoeval

import (
	"math"
	"testing"
)

func runs(file string, rate float64, preset string, secs ...float64) []Run {
	var out []Run
	for i, s := range secs {
		out = append(out, Run{File: file, RateMbps: rate, Preset: preset, Rep: i + 1, Seconds: s, WireBytes: 1 << 20, OK: true})
	}
	return out
}

func join(parts ...[]Run) []Run {
	var out []Run
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

func TestMedian(t *testing.T) {
	if got := median([]float64{9, 1, 5}); got != 5 {
		t.Fatalf("odd: %v", got)
	}
	if got := median([]float64{1, 2, 3, 10}); got != 2.5 {
		t.Fatalf("even: %v", got)
	}
}

func TestSummarizeAutoMatchesBest(t *testing.T) {
	rs := join(
		runs("a.log", 1, "toi-uu", 10, 11, 12),
		runs("a.log", 1, "chi-s2", 20, 21, 22),
		runs("a.log", 1, "croc-goc", 40, 41, 42),
	)
	rep := Summarize(rs, []Choice{{File: "a.log", RateMbps: 1, Preset: "toi-uu", Class: "compressible"}})
	if rep.Total != 1 || rep.Within != 1 || len(rep.Violations) != 0 {
		t.Fatalf("%+v", rep)
	}
	c := rep.Cells[0]
	if c.Best != "toi-uu" || c.BestSecs != 11 || c.AutoSecs != 11 || math.Abs(c.VsBest-1) > 1e-9 || !c.Complete {
		t.Fatalf("%+v", c)
	}
	if c.Spread["toi-uu"] != 2.0/11 {
		t.Fatalf("spread %v", c.Spread["toi-uu"])
	}
}

func TestSummarizeFlagsAutoSlowerThanBest(t *testing.T) {
	rs := join(
		runs("v.mp4", 100, "toi-uu", 20, 20, 20),
		runs("v.mp4", 100, "chi-s2", 10, 10, 10),
		runs("v.mp4", 100, "croc-goc", 12, 12, 12),
	)
	rep := Summarize(rs, []Choice{{File: "v.mp4", RateMbps: 100, Preset: "toi-uu"}})
	if rep.Within != 0 || len(rep.Violations) != 1 {
		t.Fatalf("%+v", rep)
	}
	c := rep.Cells[0]
	if c.Within || c.NotWorseThanOrig || c.Best != "chi-s2" || c.VsBest != 2 {
		t.Fatalf("%+v", c)
	}
}

func TestSummarizeToleratesFivePercent(t *testing.T) {
	rs := join(
		runs("x", 10, "toi-uu", 10.4, 10.4, 10.4),
		runs("x", 10, "chi-s2", 10, 10, 10),
		runs("x", 10, "croc-goc", 20, 20, 20),
	)
	rep := Summarize(rs, []Choice{{File: "x", RateMbps: 10, Preset: "toi-uu"}})
	if rep.Within != 1 || len(rep.Violations) != 0 {
		t.Fatalf("4%% slower must pass: %+v", rep)
	}
}

func TestSummarizeIgnoresFailedRunsAndMarksIncomplete(t *testing.T) {
	bad := runs("x", 1, "chi-s2", 1, 1, 1)
	for i := range bad {
		bad[i].OK = false // hash mismatch: the time means nothing
	}
	rs := join(runs("x", 1, "toi-uu", 10, 10, 10), bad, runs("x", 1, "croc-goc", 30, 30, 30))
	rep := Summarize(rs, []Choice{{File: "x", RateMbps: 1, Preset: "toi-uu"}})
	c := rep.Cells[0]
	if c.Best != "toi-uu" || c.Complete {
		t.Fatalf("failed runs must not win and the cell must be incomplete: %+v", c)
	}
}

func TestSummarizeAutoMissingMeasurementIsAViolation(t *testing.T) {
	rs := join(runs("x", 1, "toi-uu", 10), runs("x", 1, "croc-goc", 12))
	rep := Summarize(rs, []Choice{{File: "x", RateMbps: 1, Preset: "chi-s2"}})
	if rep.Within != 0 || len(rep.Violations) != 1 {
		t.Fatalf("%+v", rep)
	}
}
