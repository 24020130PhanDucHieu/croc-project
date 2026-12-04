package compress

import "testing"

func TestStatsCountsSkipsAndProbes(t *testing.T) {
	c := primed(1e6, 1.0, 1.0, 1.0) // nothing compresses: stored, probes later
	for i := 0; i < 3; i++ {
		c.ChooseFor(randomChunk())
	}
	if s := c.Stats(); s.EntropySkips != 3 {
		t.Fatalf("EntropySkips %d, want 3", s.EntropySkips)
	}
	probed := false
	for i := 0; i < 4*c.cfg.ProbeEvery*c.cfg.ProbeBackoffMax && !probed; i++ {
		got := c.Choose()
		if got != CodecStored {
			probed = true
			c.Observe(obs(got, 1.0, 1000e6, 1e6))
		} else {
			c.Observe(obs(CodecStored, 1.0, 0, 1e6))
		}
	}
	s := c.Stats()
	if !probed || s.Probes < 1 {
		t.Fatalf("probed=%v Probes=%d, want at least one probe", probed, s.Probes)
	}
	if s.LinkRate != c.LinkRate() || s.LinkRate <= 0 {
		t.Errorf("LinkRate %v, want %v (>0)", s.LinkRate, c.LinkRate())
	}
	if s.Chunks <= 0 {
		t.Errorf("Chunks %d, want > 0", s.Chunks)
	}
}
