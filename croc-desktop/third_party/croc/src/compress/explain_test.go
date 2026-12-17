package compress

import (
	"math"
	"strings"
	"testing"
	"time"
)

func kinds(ds []Decision) []string {
	out := make([]string, len(ds))
	for i, d := range ds {
		out[i] = d.Kind
	}
	return out
}

func lastOf(ds []Decision, kind string) *Decision {
	for i := len(ds) - 1; i >= 0; i-- {
		if ds[i].Kind == kind {
			return &ds[i]
		}
	}
	return nil
}

func TestSwitchEmittedOncePerChangeWithAllCosts(t *testing.T) {
	c := primed(1e6, 0.3, 0.5, 0.6) // slow link, zstd-ish wins
	seq0 := c.Explain().Seq
	for i := 0; i < 5; i++ {
		c.Choose()
	}
	ds, _ := c.DecisionsSince(seq0)
	switches := 0
	for _, d := range ds {
		if d.Kind == "switch" {
			switches++
			if len(d.Costs) != len(c.cfg.Candidates) {
				t.Errorf("switch costs %v: want every candidate", d.Costs)
			}
			if d.StoredCost <= 0 || d.Link <= 0 {
				t.Errorf("switch lacks stored cost / link: %+v", d)
			}
			if d.To == "" || d.To == d.From {
				t.Errorf("switch %s -> %s", d.From, d.To)
			}
		}
	}
	if switches != 1 {
		t.Fatalf("5 identical choices produced %d switch events (%v), want 1", switches, kinds(ds))
	}
}

func TestProbeAndProbeResult(t *testing.T) {
	c := primed(1e6, 1.0, 1.0, 1.0) // nothing compresses → stored, then probes
	var got Codec
	for i := 0; i < 64; i++ {
		got = c.Choose()
		if got != CodecStored {
			break
		}
		c.Observe(obs(CodecStored, 1.0, 0, 1e6))
	}
	if got == CodecStored {
		t.Fatal("no probe within 64 chunks")
	}
	c.Observe(obs(got, 1.0, 1000e6, 1e6)) // probe shows no gain
	ds, _ := c.DecisionsSince(0)
	p := lastOf(ds, "probe")
	r := lastOf(ds, "probe-result")
	if p == nil || r == nil {
		t.Fatalf("decisions %v: want probe and probe-result", kinds(ds))
	}
	if r.Gain || r.ProbeMult != 2 {
		t.Errorf("probe-result %+v: want no gain and back-off ×2", *r)
	}
}

func TestEntropySkipsMergeIntoOneEvent(t *testing.T) {
	c := primed(1e6, 0.3, 0.5, 0.6)
	seq0 := c.Explain().Seq
	for i := 0; i < 100; i++ {
		if k, h := c.ChooseForEntropy(randomChunk()); k != CodecStored || h < 7.9 {
			t.Fatalf("random chunk: codec %d entropy %.2f", k, h)
		}
	}
	ds, _ := c.DecisionsSince(seq0)
	if len(ds) != 1 || ds[0].Kind != "entropy" || ds[0].Count != 100 {
		t.Fatalf("decisions %+v: want one entropy event with Count 100", ds)
	}
	if ds[0].Entropy < 7.9 || ds[0].Entropy > 8 {
		t.Errorf("mean entropy %.3f", ds[0].Entropy)
	}
}

func TestRatioJumpEvent(t *testing.T) {
	c := primed(1e6, 0.3, 0.5, 0.6)
	seq0 := c.Explain().Seq
	c.Observe(obs(CodecZstd, 0.98, 300e6, 1e6)) // estimate was 0.5 for zstd
	ds, _ := c.DecisionsSince(seq0)
	j := lastOf(ds, "jump")
	if j == nil {
		t.Fatalf("decisions %v: want a jump", kinds(ds))
	}
	if math.Abs(j.NewRatio-0.98) > 1e-3 || j.OldRatio >= j.NewRatio || j.To != "zstd" {
		t.Errorf("jump %+v", *j)
	}
}

func TestDecisionsSinceReportsDropped(t *testing.T) {
	c := primed(1e6, 0.3, 0.5, 0.6)
	text := []byte(strings.Repeat("compressible line of text. ", 1300))
	for i := 0; i < 2*(decisionRing+100); i++ {
		// alternate random/text: every random chunk after text opens a new
		// entropy event (text chunks keep the same codec and record nothing)
		if i%2 == 0 {
			c.ChooseForEntropy(randomChunk())
		} else {
			c.ChooseForEntropy(text)
		}
	}
	ds, dropped := c.DecisionsSince(0)
	if len(ds) > decisionRing || dropped == 0 {
		t.Fatalf("len %d dropped %d: want ring-bounded with drops reported", len(ds), dropped)
	}
	for i := 1; i < len(ds); i++ {
		if ds[i].Seq != ds[i-1].Seq+1 {
			t.Fatalf("seq gap at %d: %d -> %d", i, ds[i-1].Seq, ds[i].Seq)
		}
	}
	newer, _ := c.DecisionsSince(ds[len(ds)-2].Seq)
	if len(newer) != 1 {
		t.Errorf("DecisionsSince(last-1) returned %d, want 1", len(newer))
	}
}

func TestExplainMatchesCostModel(t *testing.T) {
	c := primed(1e6, 0.3, 0.5, 0.6)
	e := c.Explain()
	if e.Link != c.LinkRate() || math.Abs(e.StoredCost-1/e.Link) > 1e-15 {
		t.Fatalf("link %v stored %v", e.Link, e.StoredCost)
	}
	best := math.Inf(1)
	for _, cs := range e.Candidates {
		if !cs.Measured {
			t.Fatalf("%s not measured", cs.Codec)
		}
		want := 1/cs.Speed + cs.Ratio/e.Link
		if math.Abs(cs.Cost-want) > 1e-12 {
			t.Errorf("%s cost %v want %v", cs.Codec, cs.Cost, want)
		}
		if cs.Cost < best {
			best = cs.Cost
		}
	}
	if e.Config.EntropySkip != 7.9 || e.Config.ProbeEvery != 8 {
		t.Errorf("config not exposed: %+v", e.Config)
	}
	_ = best
}

func TestMeasureLoggedOncePerCodecUntilObserved(t *testing.T) {
	c := NewController(DefaultConfig())
	c.Observe(obs(CodecS2, 0.5, 1e9, 1e6)) // link known, s2 measured; zstd, huffman not
	for i := 0; i < 4; i++ {               // four connections ask before the first result returns
		c.Choose()
	}
	ds, _ := c.DecisionsSince(0)
	n := 0
	for _, d := range ds {
		if d.Kind == "measure" && d.To == "zstd" {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d measure events for zstd before it was observed, want 1 (%v)", n, kinds(ds))
	}
}

func TestLinkEventsRateLimited(t *testing.T) {
	c := primed(1e6, 0.3, 0.5, 0.6)
	seq0 := c.Explain().Seq
	for i := 0; i < 64; i++ { // the estimate swings ±50% every chunk
		bw := 1e6
		if i%2 == 0 {
			bw = 3e6
		}
		c.Choose()
		c.Observe(obs(CodecZstd, 0.3, 300e6, bw))
	}
	ds, _ := c.DecisionsSince(seq0)
	links := 0
	for _, d := range ds {
		if d.Kind == "link" {
			links++
		}
	}
	if links > 3 {
		t.Fatalf("%d link events over 64 chunks, want at most one per %d chunks", links, linkEventGap)
	}
}

func TestDecisionAtMsMonotonic(t *testing.T) {
	c := primed(1e6, 0.3, 0.5, 0.6)
	for i := 0; i < 50; i++ {
		c.Choose()
		time.Sleep(time.Millisecond)
	}
	evs, _ := c.DecisionsSince(0)
	if len(evs) == 0 {
		t.Fatal("no decisions")
	}
	var prev int64
	for _, d := range evs {
		if d.AtMs < prev {
			t.Fatalf("AtMs went backwards: %d after %d", d.AtMs, prev)
		}
		prev = d.AtMs
	}
}
