package compress

import (
	"crypto/rand"
	"strings"
	"testing"
)

func TestEntropyBounds(t *testing.T) {
	if e := Entropy(make([]byte, 4096)); e != 0 {
		t.Errorf("zeros entropy %.3f, want 0", e)
	}
	r := make([]byte, 32768)
	rand.Read(r)
	if e := Entropy(r); e <= 7.9 {
		t.Errorf("random entropy %.3f, want > 7.9", e)
	}
	text := []byte(strings.Repeat("the quick brown fox jumps over the lazy dog and keeps running. ", 200))
	if e := Entropy(text); e < 3 || e > 6 {
		t.Errorf("text entropy %.3f, want within [3,6]", e)
	}
	if e := Entropy(nil); e != 0 {
		t.Errorf("empty entropy %.3f, want 0", e)
	}
}

func randomChunk() []byte {
	b := make([]byte, 32776)
	rand.Read(b)
	return b
}

func TestChooseForSkipsHighEntropy(t *testing.T) {
	c := primed(1e6, 0.3, 0.5, 0.6) // slow link, compressible history
	before := c.storedRun
	if got := c.ChooseFor(randomChunk()); got != CodecStored {
		t.Fatalf("random chunk: got %d, want stored", got)
	}
	if c.storedRun != before {
		t.Errorf("entropy skip must not touch the probe counter: %d -> %d", before, c.storedRun)
	}
}

func TestChooseForAllZerosStillCompresses(t *testing.T) {
	c := primed(1e6, 0.3, 0.5, 0.6)
	if got := c.ChooseFor(make([]byte, 32776)); got == CodecStored {
		t.Fatal("zeros are compressible: must not be skipped by the entropy check")
	}
}

func TestProbeBackoffGrowsThenResets(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ProbeEvery = 2
	cfg.ProbeBackoffMax = 8
	c := NewController(cfg)
	c.Observe(obs(CodecZstd, 1.0, 300e6, 1e6))
	c.Observe(obs(CodecS2, 1.0, 1500e6, 1e6))
	c.Observe(obs(CodecHuffman, 1.0, 800e6, 1e6))
	var gaps []int
	gap := 0
	for len(gaps) < 6 {
		got := c.Choose()
		if got == CodecStored {
			gap++
			c.Observe(obs(CodecStored, 1.0, 0, 1e6))
			continue
		}
		gaps = append(gaps, gap)
		gap = 0
		c.Observe(obs(got, 1.0, 1000e6, 1e6)) // probe shows no gain
	}
	if !(gaps[1] > gaps[0] && gaps[2] > gaps[1]) {
		t.Errorf("probe gaps %v: want strictly growing at first", gaps)
	}
	if max := cfg.ProbeEvery * cfg.ProbeBackoffMax; gaps[5] != max {
		t.Errorf("probe gaps %v: want cap %d", gaps, max)
	}
	for {
		got := c.Choose()
		if got != CodecStored {
			c.Observe(obs(got, 0.1, 1000e6, 1e6)) // probe pays off
			break
		}
		c.Observe(obs(CodecStored, 1.0, 0, 1e6))
	}
	if c.probeMult != 1 {
		t.Errorf("probeMult %d after a profitable probe, want reset to 1", c.probeMult)
	}
}

func TestChooseForProbesWhenRandomBecomesText(t *testing.T) {
	c := primed(1e6, 1.0, 1.0, 1.0) // history says nothing compresses
	for i := 0; i < 3; i++ {
		if got := c.ChooseFor(randomChunk()); got != CodecStored {
			t.Fatalf("random chunk %d: got %d, want stored", i, got)
		}
	}
	text := []byte(strings.Repeat("the quick brown fox jumps over the lazy dog. ", 800))
	if got := c.ChooseFor(text); got == CodecStored {
		t.Fatal("first low-entropy chunk after random data must probe compression at once")
	}
}

func TestPipelineCostDisagreesWithSerial(t *testing.T) {
	seed := func(pipeline bool) *Controller {
		cfg := DefaultConfig()
		cfg.Pipeline = pipeline
		cfg.BootstrapLinkCap = cfg.MaxLinkRate // testing cost model directly at 200 MB/s with 3 samples
		c := NewController(cfg)
		for _, k := range []Codec{CodecS2, CodecZstd, CodecHuffman} {
			c.Observe(obs(k, 0.5, 250e6, 200e6)) // serial 0.0065 vs stored 0.005; pipeline 0.004
		}
		return c
	}
	if got := seed(false).Choose(); got != CodecStored {
		t.Errorf("serial model: got %d, want stored", got)
	}
	if got := seed(true).Choose(); got == CodecStored {
		t.Errorf("pipeline model: got stored, want a compressing codec")
	}
}
