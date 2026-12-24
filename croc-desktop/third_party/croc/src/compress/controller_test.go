package compress

import (
	"math"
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
	cfg := DefaultConfig()
	cfg.BootstrapLinkCap = cfg.MaxLinkRate // testing cost model directly with 3 samples
	c := NewController(cfg)
	c.Observe(obs(CodecZstd, 0.3, 300e6, 2e9))
	c.Observe(obs(CodecS2, 0.5, 1500e6, 2e9))
	c.Observe(obs(CodecHuffman, 0.6, 800e6, 2e9))
	if got := c.Choose(); got != CodecStored {
		t.Fatalf("2 GB/s link: got codec %d, want stored (CPU slower than the network)", got)
	}
}

func TestLinkBootstrapCappedUnderBufferAbsorption(t *testing.T) {
	cfg := DefaultConfig()
	c := NewController(cfg)
	base := time.Unix(1_000_000_000, 0)
	// Simulate 128 chunks (4 MiB) swallowed by OS/relay TCP buffers in <50 ms.
	for i := 0; i < 128; i++ {
		o := obs(CodecS2, 0.4, 300e6, 2e9)
		o.SendDur = 15 * time.Microsecond
		o.At = base.Add(time.Duration(i) * 300 * time.Microsecond)
		c.Observe(o)
	}
	if got := c.LinkRate(); got > cfg.BootstrapLinkCap*1.001 {
		t.Fatalf("bootstrap LinkRate %.2f MB/s exceeds cap %.2f MB/s", got/1e6, cfg.BootstrapLinkCap/1e6)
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

// ---- link estimate on a wall clock (fake clock, simulated link) ----

// simCodec is the true behaviour of a codec in the simulation.
type simCodec struct {
	ratio float64 // wire bytes per raw byte
	speed float64 // raw bytes per second per connection; 0 = free (stored)
}

// simLink is a TCP-like path: a fluid queue drained at rate bytes/s behind a
// socket buffer. A send returns at once while its bytes fit in the buffer. When
// they do not, it blocks until the buffer has max(n, quantum) bytes free, so a
// blocked writer wakes up to a burst of free space and the next sends return
// instantly: the "instant, then blocked" pattern of a real socket.
type simLink struct {
	rate, buf, quantum float64
	qEnd               float64 // seconds: when everything sent so far has drained
}

func (l *simLink) send(t float64, n float64) (ret float64) {
	backlog := max(0, (l.qEnd-t)*l.rate)
	ret = t
	if backlog+n > l.buf {
		free := max(n, l.quantum)
		ret = max(t, l.qEnd-(l.buf-free)/l.rate)
	}
	l.qEnd = max(l.qEnd, t) + n/l.rate
	return ret
}

var simBase = time.Unix(1_700_000_000, 0)

// legacyLink re-implements the previous link estimator (decayed bytes over
// decayed send time, Alpha 0.2, floor wire/MaxLinkRate) so the same trace can
// be fed to both.
type legacyLink struct{ bytes, secs float64 }

func (e *legacyLink) observe(o Observation) float64 {
	if o.WireBytes <= 0 || o.SendDur <= 0 {
		return e.bytes / max(e.secs, 1e-12)
	}
	dur := max(o.SendDur.Seconds(), float64(o.WireBytes)/2e9)
	e.bytes = e.bytes*0.8 + float64(o.WireBytes)
	e.secs = e.secs*0.8 + dur
	return e.bytes / e.secs
}

type simPoint struct {
	t      float64
	link   float64 // controller estimate after the observation
	legacy float64 // previous estimator on the same trace
	codec  Codec
}

// runSim drives ctrl with conns concurrent senders over l for dur seconds of
// fake time. pick chooses the codec per chunk (nil = ctrl.Choose).
func runSim(ctrl *Controller, l *simLink, conns int, codecs map[Codec]simCodec, dur float64, pick func() Codec) []simPoint {
	type pend struct {
		ret float64
		o   Observation
	}
	pending := make([]pend, conns)
	issue := func(i int, t float64) {
		var k Codec
		if pick != nil {
			k = pick()
		} else {
			k = ctrl.Choose()
		}
		sc := codecs[k]
		ts := t
		o := Observation{Codec: k, RawBytes: chunk, WireBytes: int(float64(chunk) * sc.ratio)}
		if sc.speed > 0 {
			enc := float64(chunk) / sc.speed
			ts += enc
			o.CompressDur = time.Duration(enc * float64(time.Second))
		}
		ret := l.send(ts, float64(o.WireBytes))
		o.SendDur = max(5*time.Microsecond, time.Duration((ret-ts)*float64(time.Second))) // a send call is never free
		pending[i] = pend{ret, o}
	}
	for i := 0; i < conns; i++ {
		issue(i, 0)
	}
	var out []simPoint
	var leg legacyLink
	for {
		w := 0
		for i := range pending {
			if pending[i].ret < pending[w].ret {
				w = i
			}
		}
		p := pending[w]
		if p.ret > dur {
			return out
		}
		p.o.At = simBase.Add(time.Duration(p.ret * float64(time.Second)))
		ctrl.Observe(p.o)
		out = append(out, simPoint{t: p.ret, link: ctrl.LinkRate(), legacy: leg.observe(p.o), codec: p.o.Codec})
		issue(w, p.ret)
	}
}

// steady returns the min and max of f over the points at or after from seconds.
func steady(pts []simPoint, from float64, f func(simPoint) float64) (lo, hi float64) {
	lo = math.Inf(1)
	for _, p := range pts {
		if p.t < from {
			continue
		}
		v := f(p)
		lo, hi = min(lo, v), max(hi, v)
	}
	return lo, hi
}

func within(v, want, tol float64) bool { return math.Abs(v-want) <= tol*want }

// One connection sends stored chunks into a large socket buffer in bursts:
// a wake-up frees 256 KB, a few sends return instantly, then one blocks. The
// true rate is 20 MB/s. The old estimator, which only sees a few chunks of
// send time, swings far from it; the wall-clock window must not.
func TestLinkEstimateBurstySendsSingleConn(t *testing.T) {
	c := NewController(DefaultConfig())
	l := &simLink{rate: 20e6, buf: 8e6, quantum: 256e3}
	pts := runSim(c, l, 1, map[Codec]simCodec{CodecStored: {1, 0}}, 14, func() Codec { return CodecStored })
	lo, hi := steady(pts, 4, func(p simPoint) float64 { return p.link })
	t.Logf("new estimate over t>=4s: min %.1f max %.1f MB/s (true 20)", lo/1e6, hi/1e6)
	if !within(lo, 20e6, 0.15) || !within(hi, 20e6, 0.15) {
		t.Fatalf("estimate range %.1f..%.1f MB/s, want within 15%% of 20", lo/1e6, hi/1e6)
	}
	llo, lhi := steady(pts, 4, func(p simPoint) float64 { return p.legacy })
	t.Logf("old estimate over t>=4s: min %.1f max %.1f MB/s", llo/1e6, lhi/1e6)
	if within(llo, 20e6, 0.15) && within(lhi, 20e6, 0.15) {
		t.Logf("note: the old estimator stays within 15%% in this scenario")
	}
}

// Four connections share 20 MB/s behind big buffers. Each blocked send sees
// only a quarter of the link, and wake-ups arrive in bursts.
func TestLinkEstimateFourConnections(t *testing.T) {
	c := NewController(DefaultConfig())
	l := &simLink{rate: 20e6, buf: 16e6, quantum: 512e3}
	pts := runSim(c, l, 4, map[Codec]simCodec{CodecStored: {1, 0}}, 14, func() Codec { return CodecStored })
	lo, hi := steady(pts, 4, func(p simPoint) float64 { return p.link })
	llo, lhi := steady(pts, 4, func(p simPoint) float64 { return p.legacy })
	t.Logf("new %.1f..%.1f MB/s, old %.1f..%.1f MB/s (true 20)", lo/1e6, hi/1e6, llo/1e6, lhi/1e6)
	if !within(lo, 20e6, 0.15) || !within(hi, 20e6, 0.15) {
		t.Fatalf("estimate range %.1f..%.1f MB/s, want within 15%% of 20", lo/1e6, hi/1e6)
	}
}

// Adaptive run end to end: the controller picks codecs itself on a 20 MB/s
// link with 4 connections and big buffers, on text-like data (S2 ratio 0.2).
// Every candidate is far faster than the link, so compression must win and the
// link estimate must stay near 20 MB/s of WIRE bytes without wild swings.
func TestAdaptiveEndToEndBehindBigBuffers(t *testing.T) {
	c := NewController(DefaultConfig())
	l := &simLink{rate: 20e6, buf: 16e6, quantum: 512e3}
	codecs := map[Codec]simCodec{
		CodecStored: {1, 0}, CodecS2: {0.2, 400e6}, CodecZstd: {0.1, 150e6}, CodecHuffman: {0.55, 300e6},
	}
	pts := runSim(c, l, 4, codecs, 20, nil)
	lo, hi := steady(pts, 6, func(p simPoint) float64 { return p.link })
	t.Logf("wire-rate estimate over t>=6s: %.1f..%.1f MB/s", lo/1e6, hi/1e6)
	// All wire bytes cross the 20 MB/s link, whatever the codec.
	if !within(lo, 20e6, 0.2) || !within(hi, 20e6, 0.2) {
		t.Fatalf("estimate range %.1f..%.1f MB/s, want within 20%% of 20", lo/1e6, hi/1e6)
	}
	stored := 0
	n := 0
	for _, p := range pts {
		if p.t >= 6 {
			n++
			if p.codec == CodecStored {
				stored++
			}
		}
	}
	if float64(stored) > 0.1*float64(n) {
		t.Fatalf("%d of %d chunks stored on a 20 MB/s link with 0.1-0.2 ratios, want <= 10%%", stored, n)
	}
}

// CPU is the bottleneck: one connection, zstd compresses at 30 MB/s (wire 9
// MB/s) while the link could take 100 MB/s. What the wall clock sees (9 MB/s)
// is far below the link, and "compress" looks best at that rate. The
// controller must not stay stuck there: it has to find out the link is idle
// (sends return at once), go to raw sending and converge to the true rate.
func TestLinkConvergesWhenCPUIsTheBottleneck(t *testing.T) {
	c := NewController(DefaultConfig())
	l := &simLink{rate: 100e6, buf: 4e6, quantum: 256e3}
	codecs := map[Codec]simCodec{
		CodecStored: {1, 0}, CodecS2: {0.5, 60e6}, CodecZstd: {0.3, 30e6}, CodecHuffman: {0.6, 50e6},
	}
	// The first 8 s are forced onto zstd (about 7000 chunks) so the controller
	// starts from the trap: it has only seen the CPU-limited 9 MB/s.
	forced := 0
	pick := func() Codec {
		if forced < 7000 {
			forced++
			return CodecZstd
		}
		return c.Choose()
	}
	pts := runSim(c, l, 1, codecs, 60, pick)
	stored := 0
	n := 0
	for _, p := range pts {
		if p.t >= 40 {
			n++
			if p.codec == CodecStored {
				stored++
			}
		}
	}
	lo, hi := steady(pts, 40, func(p simPoint) float64 { return p.link })
	t.Logf("t>=40s: stored %d/%d, estimate %.1f..%.1f MB/s (true 100)", stored, n, lo/1e6, hi/1e6)
	if float64(stored) < 0.8*float64(n) {
		t.Fatalf("stored %d of %d chunks after 40 s, want >= 80%%: stuck compressing on an idle link", stored, n)
	}
	if !within(lo, 100e6, 0.15) {
		t.Fatalf("estimate low %.1f MB/s after convergence, want within 15%% of 100", lo/1e6)
	}
}

// The first chunks of a transfer have no wall-clock history. A link estimate
// must still exist (the old one), and the first chunk is still S2.
func TestLinkExistsBeforeWindowFills(t *testing.T) {
	c := NewController(DefaultConfig())
	if got := c.Choose(); got != CodecS2 {
		t.Fatalf("first chunk %d, want S2", got)
	}
	at := simBase
	for i := 0; i < 5; i++ {
		o := obs(CodecS2, 0.5, 400e6, 20e6)
		at = at.Add(2 * time.Millisecond)
		o.At = at
		c.Observe(o)
	}
	got := c.LinkRate()
	if got <= 0 {
		t.Fatalf("no link estimate after 5 chunks in 10 ms, want the old estimator's value")
	}
	if !within(got, 20e6, 0.05) {
		t.Fatalf("early estimate %.1f MB/s, want the old estimator's 20", got/1e6)
	}
}

// The hand-over from the old to the new estimator must be smooth: on a 20 MB/s
// trace, once the window has counted for 0.5 s, consecutive
// estimates never differ by more than 25%. (Before that the old estimator is
// all there is, and it is as unstable as ever behind a big buffer.)
func TestLinkEstimateIsSmooth(t *testing.T) {
	c := NewController(DefaultConfig())
	l := &simLink{rate: 20e6, buf: 8e6, quantum: 256e3}
	pts := runSim(c, l, 4, map[Codec]simCodec{CodecStored: {1, 0}}, 8, func() Codec { return CodecStored })
	worst, at := 1.0, 0.0
	for i := 1; i < len(pts); i++ {
		if pts[i-1].t < 1 || pts[i-1].link <= 0 {
			continue
		}
		r := pts[i].link / pts[i-1].link
		if v := max(r, 1/r); v > worst {
			worst, at = v, pts[i].t
		}
	}
	t.Logf("largest step between consecutive estimates after 1 s: x%.3f at t=%.2f s", worst, at)
	if worst > 1.25 {
		t.Fatalf("estimate jumped x%.2f between two chunks at t=%.2f s, want smooth (<= 1.25)", worst, at)
	}
}

// An observation without At uses the real clock: the whole existing suite
// feeds microsecond-spaced observations and must keep the old behaviour.
func TestObservationWithoutAtUsesOldEstimate(t *testing.T) {
	c := NewController(DefaultConfig())
	for i := 0; i < 100; i++ {
		c.Observe(obs(CodecS2, 0.5, 430e6, 125e3))
	}
	if got := c.LinkRate(); !within(got, 125e3, 0.02) {
		t.Fatalf("LinkRate %.0f, want 125000", got)
	}
}

// Two codecs whose costs differ by a few percent must not trade places chunk
// after chunk: switching needs a clear margin.
func TestNoSwitchOnMarginalDifference(t *testing.T) {
	c := primed(1e6, 0.30, 0.50, 0.60)
	first := c.Choose()
	if first == CodecStored {
		t.Fatalf("setup: want a compressing choice, got stored")
	}
	// make the other codec just 4% cheaper than the current one
	var other Codec
	for _, k := range c.cfg.Candidates {
		if k != first {
			other = k
			break
		}
	}
	cur := c.cost(c.stat[first])
	st := c.stat[other]
	// choose ratio so that cost(other) = 0.96*cur
	st.ratio = (0.96*cur - 1/st.speed) * c.link
	if st.ratio <= 0 {
		t.Skip("cannot build a marginal case from these speeds")
	}
	if got := c.Choose(); got != first {
		t.Fatalf("switched to %d for a 4%% gain, want to stay on %d", got, first)
	}
	st.ratio = (0.5*cur - 1/st.speed) * c.link
	if st.ratio > 0 {
		if got := c.Choose(); got != other {
			t.Fatalf("did not switch to %d for a 50%% gain (got %d)", other, got)
		}
	}
}
