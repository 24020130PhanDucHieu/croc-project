package compress

import (
	"strings"
	"testing"
	"time"
)

const chunk = 32776 // 8-byte offset header + 32 KiB, as croc sends it

// obs builds an observation for a codec with a given ratio, compress speed
// (raw bytes/s) and link speed (wire bytes/s).
func obs(codec Codec, ratio, compressBps, linkBps float64) Observation {
	wire := int(float64(chunk) * ratio)
	o := Observation{Codec: codec, RawBytes: chunk, WireBytes: wire}
	if compressBps > 0 {
		o.CompressDur = time.Duration(float64(chunk) / compressBps * float64(time.Second))
	}
	if linkBps > 0 {
		o.SendDur = time.Duration(float64(wire) / linkBps * float64(time.Second))
	}
	return o
}

// primed returns a controller that has measured every candidate at the given
// link speed, so Choose compares costs instead of exploring.
func primed(linkBps float64, zstdRatio, s2Ratio, huffRatio float64) *Controller {
	c := NewController(DefaultConfig())
	c.Observe(obs(CodecZstd, zstdRatio, 300e6, linkBps))
	c.Observe(obs(CodecS2, s2Ratio, 1500e6, linkBps))
	c.Observe(obs(CodecHuffman, huffRatio, 800e6, linkBps))
	return c
}

func TestChooseSlowLinkCompressible(t *testing.T) {
	c := primed(1e6, 0.3, 0.5, 0.6)
	if got := c.Choose(); got != CodecZstd {
		t.Fatalf("slow link, compressible: got codec %d, want zstd", got)
	}
}

func TestChooseFastLinkStored(t *testing.T) {
	c := primed(2e9, 0.3, 0.5, 0.6)
	if got := c.Choose(); got != CodecStored {
		t.Fatalf("2 GB/s link: got codec %d, want stored (CPU slower than the network)", got)
	}
}

func TestChooseIncompressibleStored(t *testing.T) {
	c := primed(1e6, 1.0, 1.0, 1.0)
	if got := c.Choose(); got != CodecStored {
		t.Fatalf("incompressible: got codec %d, want stored", got)
	}
}

func TestProbeAfterStoredRun(t *testing.T) {
	cfg := DefaultConfig()
	cfg.ProbeEvery = 5
	c := NewController(cfg)
	for _, o := range []Observation{
		obs(CodecZstd, 1.0, 300e6, 1e6), obs(CodecS2, 1.0, 1500e6, 1e6), obs(CodecHuffman, 1.0, 800e6, 1e6),
	} {
		c.Observe(o)
	}
	for i := 0; i < 5; i++ {
		if got := c.Choose(); got != CodecStored {
			t.Fatalf("chunk %d: got %d, want stored", i, got)
		}
	}
	if got := c.Choose(); got == CodecStored {
		t.Fatal("after ProbeEvery stored chunks the controller must probe a codec")
	}
	if got := c.Choose(); got != CodecStored {
		t.Fatalf("after a probe the run restarts: got %d, want stored", got)
	}
}

func TestProbeRefreshesRatioAndSwitchesBack(t *testing.T) {
	c := primed(1e6, 1.0, 1.0, 1.0) // looks incompressible
	// The data becomes compressible: feed probes that show ratio 0.2.
	for i := 0; i < 20; i++ {
		c.Observe(obs(CodecZstd, 0.2, 300e6, 1e6))
		c.Observe(obs(CodecS2, 0.4, 1500e6, 1e6))
	}
	if got := c.Choose(); got == CodecStored {
		t.Fatal("ratio estimates improved; controller must stop storing")
	}
}

func TestNoLinkSampleDefaultsS2(t *testing.T) {
	c := NewController(DefaultConfig())
	if got := c.Choose(); got != CodecS2 {
		t.Fatalf("no measurements: got %d, want s2", got)
	}
}

func TestExploresUnmeasuredCandidate(t *testing.T) {
	c := NewController(DefaultConfig())
	c.Observe(obs(CodecStored, 1.0, 0, 1e6)) // link known, no codec measured yet
	if got := c.Choose(); got == CodecStored {
		t.Fatal("an unmeasured candidate must be tried once")
	}
}

func TestZeroDurationsNoDivideByZero(t *testing.T) {
	c := NewController(DefaultConfig())
	c.Observe(Observation{Codec: CodecZstd, RawBytes: chunk, WireBytes: 100})
	c.Observe(Observation{Codec: CodecStored})
	got := c.Choose()
	if got > CodecZstd {
		t.Fatalf("invalid codec %d", got)
	}
}

func TestStatsAccumulate(t *testing.T) {
	c := NewController(DefaultConfig())
	c.Observe(obs(CodecZstd, 0.5, 300e6, 1e6))
	c.Observe(obs(CodecZstd, 0.5, 300e6, 1e6))
	c.Observe(obs(CodecStored, 1.0, 0, 1e6))
	s := c.Stats()
	if s.RawBytes != 3*chunk {
		t.Errorf("RawBytes %d, want %d", s.RawBytes, 3*chunk)
	}
	if want := int64(2*(chunk/2) + chunk); s.WireBytes != want {
		t.Errorf("WireBytes %d, want %d", s.WireBytes, want)
	}
	if s.PerCodec[CodecZstd] != 2*chunk || s.PerCodec[CodecStored] != chunk {
		t.Errorf("PerCodec %v, want zstd=%d stored=%d", s.PerCodec, 2*chunk, chunk)
	}
}

// A few sends return in microseconds because a TCP buffer absorbed them. They
// say nothing about the link: they must neither inflate the link estimate nor
// push the choice away from zstd, the best codec at 125 KB/s for this data.
func TestLinkEstimateSurvivesFastOutliers(t *testing.T) {
	c := primed(125e3, 0.34, 0.475, 0.6)
	notZstd := 0
	for i := 0; i < 200; i++ {
		o := obs(CodecZstd, 0.34, 183e6, 125e3) // a send that blocked at the true rate
		if i%5 == 4 {
			o.SendDur = 6 * time.Microsecond // absorbed by a buffer
		}
		c.Observe(o)
		if i >= 150 && c.Choose() != CodecZstd {
			notZstd++
		}
	}
	if notZstd > 10 {
		t.Fatalf("zstd not chosen for %d of the last 50 chunks, want at most 10", notZstd)
	}
	if got := c.LinkRate(); got > 4*125e3 {
		t.Fatalf("link estimate %.3g B/s, want at most 4x the true 125000 despite fast outliers", got)
	}
}

func TestLinkEstimateCappedWhenAllSendsAbsorbed(t *testing.T) {
	c := NewController(DefaultConfig())
	for i := 0; i < 100; i++ {
		o := obs(CodecS2, 0.5, 430e6, 125e3)
		o.SendDur = 6 * time.Microsecond
		c.Observe(o)
		c.Choose()
	}
	got := c.LinkRate()
	if got <= 0 || got > DefaultConfig().MaxLinkRate*1.001 {
		t.Fatalf("LinkRate %.3g, want in (0, %.3g]", got, DefaultConfig().MaxLinkRate)
	}
}

func TestLinkEstimateMatchesSteadyRate(t *testing.T) {
	c := NewController(DefaultConfig())
	for i := 0; i < 100; i++ {
		c.Observe(obs(CodecS2, 0.5, 430e6, 125e3))
	}
	got := c.LinkRate()
	if got < 125e3*0.98 || got > 125e3*1.02 {
		t.Fatalf("LinkRate %.0f, want within 2%% of 125000", got)
	}
}

func TestLinkEstimateIgnoresZeroSendDuration(t *testing.T) {
	c := NewController(DefaultConfig())
	c.Observe(Observation{Codec: CodecS2, RawBytes: chunk, WireBytes: 100, CompressDur: time.Microsecond})
	if got := c.LinkRate(); got != 0 {
		t.Fatalf("LinkRate %v after a sample with SendDur 0, want 0 (unknown)", got)
	}
}

// altRun drives a controller over 32-chunk blocks alternating text and random
// data on a 10 Mbps link, with per-codec true ratios and encode speeds. It
// returns the total modelled time, the oracle's time, and the share of
// text-block chunks (after the first full cycle) that used the best codec.
func altRun(cfg Config, chunks int) (total, oracle time.Duration, textBestShare float64) {
	const link = 1.25e6
	ratioText := map[Codec]float64{CodecStored: 1, CodecHuffman: 0.6, CodecS2: 0.475, CodecZstd: 0.34}
	speed := map[Codec]float64{CodecHuffman: 504e6, CodecS2: 431e6, CodecZstd: 183e6}
	ctrl := NewController(cfg)
	cost := func(c Codec, text bool) float64 {
		ratio := 1.0
		if text {
			ratio = ratioText[c]
		}
		t := ratio * chunk / link
		if c != CodecStored {
			t += chunk / speed[c]
		}
		return t
	}
	textBuf := []byte(strings.Repeat("the quick brown fox jumps over the lazy dog. ", 800))
	randBuf := randomChunk()
	var tot, orc float64
	var textChunks, textBest int
	for i := 0; i < chunks; i++ {
		text := (i/32)%2 == 0
		buf := randBuf
		if text {
			buf = textBuf
		}
		c := ctrl.ChooseFor(buf)
		ratio := 1.0
		if text {
			ratio = ratioText[c]
		}
		wire := int(float64(chunk) * ratio)
		o := Observation{Codec: c, RawBytes: chunk, WireBytes: wire, SendDur: time.Duration(float64(wire) / link * float64(time.Second))}
		if c != CodecStored {
			o.CompressDur = time.Duration(float64(chunk) / speed[c] * float64(time.Second))
		}
		ctrl.Observe(o)
		tot += cost(c, text)
		best := 1e9
		for _, k := range []Codec{CodecStored, CodecHuffman, CodecS2, CodecZstd} {
			if v := cost(k, text); v < best {
				best = v
			}
		}
		orc += best
		if text && i >= 64 {
			textChunks++
			if c == CodecZstd {
				textBest++
			}
		}
	}
	return time.Duration(tot * float64(time.Second)), time.Duration(orc * float64(time.Second)), float64(textBest) / float64(textChunks)
}

func TestAlternatingBlocksStayNearOracle(t *testing.T) {
	total, oracle, share := altRun(DefaultConfig(), 512)
	regret := float64(total)/float64(oracle) - 1
	t.Logf("regret %.1f%%, zstd share of text chunks %.0f%%", regret*100, share*100)
	if regret > 0.10 {
		t.Fatalf("regret %.1f%% on alternating text/random blocks, want <= 10%%", regret*100)
	}
	if share < 0.55 {
		t.Fatalf("zstd used for %.0f%% of text-block chunks, want >= 55%%", share*100)
	}
}

func TestProbeRotatesThroughCandidates(t *testing.T) {
	c := primed(1e6, 1.0, 1.0, 1.0) // nothing compresses: stored is best
	c.cfg.ProbeEvery = 4
	c.cfg.ProbeBackoffMax = 1 // isolate rotation from back-off
	seen := map[Codec]int{}
	for i := 0; i < 60; i++ {
		k := c.Choose()
		if k != CodecStored {
			seen[k]++
			c.Observe(obs(k, 1.0, 400e6, 1e6)) // the probe reports it still does not compress
		} else {
			c.Observe(obs(CodecStored, 1.0, 0, 1e6))
		}
	}
	for _, k := range []Codec{CodecS2, CodecZstd, CodecHuffman} {
		if seen[k] < 2 {
			t.Fatalf("candidate %d probed %d times in 60 chunks (probes %v), want each probed at least twice", k, seen[k], seen)
		}
	}
}

func TestRatioJumpMakesOtherCodecsUnmeasured(t *testing.T) {
	c := primed(125e3, 0.34, 0.475, 0.6)
	c.Observe(obs(CodecZstd, 1.0, 183e6, 125e3)) // the data stopped compressing
	got := c.Choose()
	if got == CodecStored || got == CodecZstd {
		t.Fatalf("after a ratio jump Choose returned %d, want another codec re-measured first", got)
	}
}

func TestRefreshReMeasuresOldestCodecWhileCompressing(t *testing.T) {
	c := primed(1e6, 0.3, 0.5, 0.6) // slow link, zstd is the cheapest
	c.cfg.RefreshEvery = 8
	var refreshed Codec
	n := 0
	for i := 0; i < 20 && n == 0; i++ {
		k := c.Choose()
		c.Observe(obs(k, 0.3, 300e6, 1e6))
		for _, d := range c.events {
			if d.Kind == "refresh" {
				n++
				if d.From != CodecZstd.String() {
					t.Fatalf("refresh recorded From=%q, want the chosen codec zstd", d.From)
				}
				if d.To == CodecZstd.String() || d.To == CodecStored.String() {
					t.Fatalf("refresh re-measured %q, want another candidate", d.To)
				}
				refreshed = k
			}
		}
	}
	if n != 1 {
		t.Fatalf("got %d refresh events in 20 chunks with RefreshEvery=8, want 1", n)
	}
	if refreshed == CodecZstd || refreshed == CodecStored {
		t.Fatalf("the refreshed chunk used %d, want a different codec than the chosen one", refreshed)
	}
}

func TestRefreshPicksLeastRecentlyMeasured(t *testing.T) {
	c := primed(1e6, 0.3, 0.5, 0.6) // measured order: zstd, S2, Huffman
	c.cfg.RefreshEvery = 1
	if got := c.Choose(); got != CodecS2 && got != CodecHuffman {
		t.Fatalf("refresh chose %d, want a codec other than zstd", got)
	}
	// zstd was measured first, so among the others S2 is the oldest
	c2 := primed(1e6, 0.3, 0.5, 0.6)
	c2.cfg.RefreshEvery = 1
	if got := c2.Choose(); got != CodecS2 {
		t.Fatalf("refresh chose %d, want S2 (measured before Huffman)", got)
	}
}

func TestFirstChunkLoggedAsStart(t *testing.T) {
	c := NewController(DefaultConfig())
	if got := c.Choose(); got != CodecS2 {
		t.Fatalf("first chunk: got %d, want S2", got)
	}
	c.Choose() // still no link: must not log a second start
	starts := 0
	for _, d := range c.events {
		if d.Kind == "start" {
			starts++
		}
	}
	if starts != 1 {
		t.Fatalf("got %d start events, want 1", starts)
	}
}

func TestMeasureAndRefreshResultsAreLogged(t *testing.T) {
	c := NewController(DefaultConfig())
	c.cfg.RefreshEvery = 2
	if k := c.Choose(); k != CodecS2 {
		t.Fatalf("first chunk %d, want S2", k)
	}
	c.Observe(obs(CodecS2, 0.5, 1500e6, 1e6))
	for i := 0; i < 30; i++ {
		k := c.Choose()
		c.Observe(obs(k, 0.4, 500e6, 1e6))
	}
	counts := map[string]int{}
	for _, d := range c.events {
		counts[d.Kind]++
		if d.Kind == "measure-result" || d.Kind == "refresh-result" {
			if d.Ratio <= 0 || d.Speed <= 0 || d.To == "" {
				t.Fatalf("%s lacks the sample numbers: %+v", d.Kind, d)
			}
		}
	}
	if counts["measure-result"] < 2 {
		t.Fatalf("got %d measure-result events, want one per measured codec: %v", counts["measure-result"], counts)
	}
	if counts["refresh-result"] < 1 {
		t.Fatalf("no refresh-result event: %v", counts)
	}
}

func TestJumpEventCarriesCostTable(t *testing.T) {
	c := primed(125e3, 0.34, 0.475, 0.6)
	c.Observe(obs(CodecZstd, 1.0, 183e6, 125e3))
	for _, d := range c.events {
		if d.Kind == "jump" && len(d.Costs) == 0 {
			t.Fatal("jump event has no cost table")
		}
	}
}
