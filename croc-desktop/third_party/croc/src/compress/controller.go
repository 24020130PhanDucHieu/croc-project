package compress

import (
	"math"
	"sync"
	"time"
)

// Config tunes a Controller. Zero fields take the DefaultConfig value.
type Config struct {
	// Candidates are the codecs the controller may pick besides CodecStored.
	Candidates []Codec
	// ProbeEvery: after this many consecutive stored chunks, try the candidate
	// measured longest ago, so a stretch of incompressible data cannot hide that
	// the data became compressible again. Probes rotate through the candidates.
	ProbeEvery int
	// RefreshEvery: while compressing, re-measure the least recently measured
	// other candidate every this many chunks, so its estimates do not go stale.
	RefreshEvery int
	// RatioJump: when a codec's measured ratio differs from its estimate by more
	// than this, the data has changed; the other codecs' ratios are discarded
	// and re-measured at once instead of being averaged in slowly.
	RatioJump float64
	// Alpha is the EWMA weight of a new sample, in (0, 1].
	Alpha float64
	// MaxLinkRate caps the link rate (bytes/s). It limits what a single send may
	// claim (a send absorbed by a TCP buffer returns in microseconds and would
	// otherwise look like an unbounded link) and the wall-clock estimate after
	// it has been raised because the link looked idle (see linkwindow.go).
	MaxLinkRate float64
	// BootstrapLinkCap caps the send-time link estimate before the wall-clock
	// window reaches linkMinSpan. Without it, OS/relay socket buffers absorb
	// the first several MB in microseconds and make the controller think the
	// link is >1 GB/s, dumping compressible files uncompressed.
	BootstrapLinkCap float64
	// EntropySkip: ChooseFor sends a chunk stored, without probing, when its
	// order-0 entropy (bits per byte) is at or above this value.
	EntropySkip float64
	// ProbeBackoffMax caps how far an unprofitable probe stretches the interval
	// between probes: the wait doubles after each probe that shows no gain, up
	// to ProbeEvery*ProbeBackoffMax, and resets after a probe that pays off.
	ProbeBackoffMax int
	// Pipeline switches the cost model from serial (compress, then send:
	// 1/speed + ratio/link per raw byte) to pipelined (compression overlaps the
	// send, so the slower stage decides: max(1/speed, ratio/link)). croc sends
	// over several connections at once, which is closer to the pipelined model.
	Pipeline bool
	// SwitchMargin: the regular choice moves away from the codec used for the
	// previous chunk only when the new one is estimated to cost at least this
	// fraction less per raw byte (0.12 = 12%). It stops two near-equal codecs
	// from trading places on estimate noise. A negative value disables it.
	SwitchMargin float64
}

// DefaultConfig returns the controller defaults.
func DefaultConfig() Config {
	return Config{
		Candidates:   []Codec{CodecS2, CodecZstd, CodecHuffman},
		ProbeEvery:   8,
		RefreshEvery: 64,
		RatioJump:    0.3,
		Alpha:            0.2,
		MaxLinkRate:      2e9,
		BootstrapLinkCap: 20e6, // 160 Mbps conservative cap until window matures

		EntropySkip:     7.9,
		ProbeBackoffMax: 8,
		Pipeline:        false,
		SwitchMargin:    0.12,
	}
}

// Observation reports what happened to one chunk.
type Observation struct {
	Codec       Codec
	RawBytes    int           // bytes before encoding
	WireBytes   int           // bytes handed to the link after encoding
	CompressDur time.Duration // time spent encoding (zero for stored)
	SendDur     time.Duration // time the send call took
	// At is when the send returned. Zero means "now" on the real clock; tests and
	// simulations set it to drive the link estimate with a fake clock.
	At time.Time
}

// Stats summarises what a Controller has seen.
type Stats struct {
	RawBytes  int64
	WireBytes int64
	// PerCodec is the raw bytes handled by each codec.
	PerCodec map[Codec]int64
	// Chunks is the number of chunks observed.
	Chunks int64
	// EntropySkips counts chunks ChooseFor stored on entropy alone.
	EntropySkips int64
	// Probes counts probes Choose made while storing.
	Probes int64
	// LinkRate is the current link estimate in bytes/s, 0 while unknown.
	LinkRate float64
}

type codecStat struct {
	ratio    float64 // wire bytes per raw byte
	speed    float64 // raw bytes per second
	hasRatio bool
	hasSpeed bool
	lastTick int64 // Observe count when this codec was last measured
}

func (s *codecStat) measured() bool { return s.hasRatio && s.hasSpeed }

// Controller picks a codec per chunk to minimise estimated time per raw byte:
// for a codec k, 1/speed_k + ratio_k/link; for stored, 1/link. It learns
// speed, ratio and link rate from Observe. Safe for concurrent use.
type Controller struct {
	mu          sync.Mutex
	cfg         Config
	link        float64 // wire bytes per second the controller plans with
	linkBytes   float64 // decayed sum of wire bytes over sends that took time
	linkTime    float64 // decayed sum of send seconds (clamped, see Observe)
	hasLink     bool
	win         linkRing
	stat        map[Codec]*codecStat
	storedRun   int
	compressRun int // chunks sent compressed since the last refresh
	tick        int64
	started     bool // the first (unmeasured) chunk was logged
	// probeMult scales ProbeEvery: it doubles while probes show no gain (up to
	// ProbeBackoffMax) and resets to 1 when compression pays. probing is set
	// when the last Choose returned a probe and cleared by its Observe.
	// skipped records that the last ChooseFor stored a chunk on entropy alone.
	probeMult int
	probing   bool
	skipped   bool
	raw, wire int64
	perCodec  map[Codec]int64
	chunks    int64
	skips     int64
	probes    int64

	// decision log (see explain.go)
	t0          time.Time
	events      []Decision
	seq         int64
	chooseN     int64 // chunks chosen so far, the Chunk index of decisions
	lastChoice  Codec // last regular (non-probe, non-refresh) choice
	hasChoice   bool
	linkAtEvent float64        // link estimate when the last link event was recorded
	linkEventAt int64          // chooseN at the last link event
	measuring   map[Codec]bool // first measurement requested, result not observed yet
	refreshing  map[Codec]bool // refresh requested, result not observed yet
}

// NewController returns a controller; zero Config fields use defaults.
func NewController(cfg Config) *Controller {
	d := DefaultConfig()
	if len(cfg.Candidates) == 0 {
		cfg.Candidates = d.Candidates
	}
	if cfg.ProbeEvery <= 0 {
		cfg.ProbeEvery = d.ProbeEvery
	}
	if cfg.RefreshEvery <= 0 {
		cfg.RefreshEvery = d.RefreshEvery
	}
	if cfg.RatioJump <= 0 {
		cfg.RatioJump = d.RatioJump
	}
	if cfg.Alpha <= 0 || cfg.Alpha > 1 {
		cfg.Alpha = d.Alpha
	}
	if cfg.MaxLinkRate <= 0 {
		cfg.MaxLinkRate = d.MaxLinkRate
	}
	if cfg.BootstrapLinkCap <= 0 {
		cfg.BootstrapLinkCap = d.BootstrapLinkCap
	}
	if cfg.EntropySkip <= 0 {
		cfg.EntropySkip = d.EntropySkip
	}
	if cfg.ProbeBackoffMax <= 0 {
		cfg.ProbeBackoffMax = d.ProbeBackoffMax
	}
	if cfg.SwitchMargin == 0 {
		cfg.SwitchMargin = d.SwitchMargin
	}
	c := &Controller{t0: time.Now(), cfg: cfg, stat: map[Codec]*codecStat{}, perCodec: map[Codec]int64{}, probeMult: 1}
	for _, k := range cfg.Candidates {
		c.stat[k] = &codecStat{}
	}
	return c
}

func (c *Controller) ewma(old, sample float64, have bool) float64 {
	if !have {
		return sample
	}
	return old + c.cfg.Alpha*(sample-old)
}

// Observe records the outcome of one chunk.
func (c *Controller) Observe(o Observation) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.chunks++
	c.raw += int64(o.RawBytes)
	c.wire += int64(o.WireBytes)
	c.perCodec[o.Codec] += int64(o.RawBytes)

	if c.updateLink(o) {
		c.hasLink = true
		if c.linkAtEvent == 0 {
			c.linkAtEvent = c.link
		} else if math.Abs(c.link-c.linkAtEvent)/c.linkAtEvent > 0.2 &&
			(c.linkEventAt == 0 || c.chooseN-c.linkEventAt >= linkEventGap) {
			c.record(Decision{Kind: "link", Link: c.link, PrevLink: c.linkAtEvent, StoredCost: 1 / c.link})
			c.linkAtEvent = c.link
			c.linkEventAt = max(c.chooseN, 1)
		}
	}
	st := c.stat[o.Codec]
	if st == nil || o.RawBytes <= 0 {
		return
	}
	wasMeasuring, wasRefreshing := c.measuring[o.Codec], c.refreshing[o.Codec]
	delete(c.measuring, o.Codec)
	delete(c.refreshing, o.Codec)
	c.tick++
	st.lastTick = c.tick
	if o.WireBytes > 0 {
		sample := float64(o.WireBytes) / float64(o.RawBytes)
		if st.hasRatio && math.Abs(sample-st.ratio) > c.cfg.RatioJump {
			// The data changed character: trust the new sample and make every
			// other codec's ratio unmeasured so Choose re-measures them next.
			c.record(Decision{Kind: "jump", To: o.Codec.String(), OldRatio: st.ratio, NewRatio: sample, Costs: c.costsLocked()})
			st.ratio = sample
			for k, other := range c.stat {
				if k != o.Codec {
					other.hasRatio = false
				}
			}
		} else {
			st.ratio = c.ewma(st.ratio, sample, st.hasRatio)
		}
		st.hasRatio = true
	}
	if o.CompressDur > 0 {
		st.speed = c.ewma(st.speed, float64(o.RawBytes)/o.CompressDur.Seconds(), st.hasSpeed)
		st.hasSpeed = true
	}
	if (wasMeasuring || wasRefreshing) && o.WireBytes > 0 && o.CompressDur > 0 {
		// Evidence for the log: what this one sample chunk actually measured.
		kind := "measure-result"
		if wasRefreshing {
			kind = "refresh-result"
		}
		d := Decision{Kind: kind, To: o.Codec.String(), Ratio: float64(o.WireBytes) / float64(o.RawBytes),
			Speed: float64(o.RawBytes) / o.CompressDur.Seconds(), Costs: c.costsLocked()}
		if c.hasLink {
			d.Link, d.StoredCost = c.link, 1/c.link
		}
		c.record(d)
	}
	if c.probing && o.Codec != CodecStored {
		// The probe has been measured: back off if compression still does not
		// beat storing, otherwise return to the base probe interval.
		c.probing = false
		gain := c.compressionPays()
		if gain {
			c.probeMult = 1
		} else {
			c.probeMult = min(c.probeMult*2, c.cfg.ProbeBackoffMax)
		}
		d := Decision{Kind: "probe-result", To: o.Codec.String(), Gain: gain, ProbeMult: c.probeMult, Costs: c.costsLocked()}
		if c.hasLink {
			d.Link, d.StoredCost = c.link, 1/c.link
		}
		c.record(d)
	}
}

// compressionPays reports whether any measured candidate is estimated to beat
// storing. Caller holds c.mu.
func (c *Controller) compressionPays() bool {
	if !c.hasLink {
		return false
	}
	for _, k := range c.cfg.Candidates {
		st := c.stat[k]
		if st.measured() && c.cost(st) < 1/c.link {
			return true
		}
	}
	return false
}

// cost is the estimated time per raw byte of sending through codec stats st.
// Caller holds c.mu.
func (c *Controller) cost(st *codecStat) float64 {
	wire := st.ratio / c.link
	if c.cfg.Pipeline {
		return max(1/st.speed, wire)
	}
	return 1/st.speed + wire
}

// bestCandidate returns the candidate with the lowest estimated time per raw
// byte and that cost. All candidates must be measured. Caller holds c.mu.
func (c *Controller) bestCandidate() (Codec, float64) {
	cand, candCost := c.cfg.Candidates[0], math.Inf(1)
	for _, k := range c.cfg.Candidates {
		st := c.stat[k]
		if cost := c.cost(st); cost < candCost {
			cand, candCost = k, cost
		}
	}
	return cand, candCost
}

// ChooseFor is Choose with a cheap pre-check on the chunk itself: a chunk whose
// byte entropy is at or above Config.EntropySkip looks already compressed or
// random, so it is stored at once without consulting or advancing the probe
// schedule; the first low-entropy chunk after such a stretch triggers a probe.
// Everything else behaves exactly as Choose.
func (c *Controller) ChooseFor(chunk []byte) Codec {
	k, _ := c.ChooseForEntropy(chunk)
	return k
}

// ChooseForEntropy is ChooseFor that also returns the chunk's entropy.
// Consecutive skipped chunks are logged as one entropy decision.
func (c *Controller) ChooseForEntropy(chunk []byte) (Codec, float64) {
	h := Entropy(chunk)
	skip := h >= c.cfg.EntropySkip
	c.mu.Lock()
	wasSkipped := c.skipped
	c.skipped = skip
	if skip {
		c.skips++
		c.chooseN++
		if n := len(c.events); wasSkipped && n > 0 && c.events[n-1].Kind == "entropy" {
			e := &c.events[n-1]
			e.Entropy = (e.Entropy*float64(e.Count) + h) / float64(e.Count+1)
			e.Count++
		} else {
			c.record(Decision{Kind: "entropy", To: CodecStored.String(), Entropy: h, Count: 1})
		}
	}
	if !skip && wasSkipped {
		// The data just stopped looking random: re-test compression now rather
		// than after the remaining stored run (entropy as a change detector).
		c.probeMult = 1
		c.storedRun = c.cfg.ProbeEvery
	}
	c.mu.Unlock()
	if skip {
		return CodecStored, h
	}
	return c.Choose(), h
}

// LinkRate returns the current link-rate estimate in bytes per second, or 0
// while it is unknown. Exposed for tests and diagnostics.
func (c *Controller) LinkRate() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.hasLink {
		return 0
	}
	return c.link
}

// Choose returns the codec for the next chunk.
func (c *Controller) Choose() Codec {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.chooseN++
	if !c.hasLink {
		if !c.started {
			c.started = true
			c.record(Decision{Kind: "start", To: CodecS2.String()})
		}
		return CodecS2 // nothing measured yet: cheap and almost always a win
	}
	for _, k := range c.cfg.Candidates { // measure every candidate once
		if !c.stat[k].measured() {
			c.storedRun = 0
			if !c.measuring[k] { // concurrent senders may ask again before the result
				if c.measuring == nil {
					c.measuring = map[Codec]bool{}
				}
				c.measuring[k] = true
				c.decide("measure", CodecStored, k)
			}
			return k
		}
	}
	storedCost := 1 / c.link
	best, bestCost := CodecStored, storedCost
	cand, candCost := c.bestCandidate()
	if candCost < bestCost {
		best, bestCost = cand, candCost
	}
	if c.hasChoice && best != c.lastChoice && c.cfg.SwitchMargin > 0 {
		// Stay on the previous codec unless the new one is clearly cheaper.
		if prev, ok := c.choiceCost(c.lastChoice, storedCost); ok && bestCost > prev*(1-c.cfg.SwitchMargin) {
			best = c.lastChoice
		}
	}
	if best != CodecStored {
		c.storedRun = 0
		c.probeMult = 1
		c.compressRun++
		c.noteChoice(best)
		if c.compressRun >= c.cfg.RefreshEvery {
			c.compressRun = 0
			if k, ok := c.oldest(best); ok {
				if c.refreshing == nil {
					c.refreshing = map[Codec]bool{}
				}
				c.refreshing[k] = true
				c.decide("refresh", best, k)
				return k
			}
		}
		return best
	}
	c.compressRun = 0
	if c.storedRun >= c.cfg.ProbeEvery*c.probeMult {
		c.storedRun = 0
		c.probing = true
		c.probes++
		k, ok := c.oldest(CodecStored)
		if !ok {
			k = cand
		}
		c.decide("probe", CodecStored, k)
		return k
	}
	c.noteChoice(CodecStored)
	c.storedRun++
	return CodecStored
}

// choiceCost is the estimated time per raw byte of sending through k, and
// whether k is known well enough to say. Caller holds c.mu.
func (c *Controller) choiceCost(k Codec, storedCost float64) (float64, bool) {
	if k == CodecStored {
		return storedCost, true
	}
	st := c.stat[k]
	if st == nil || !st.measured() {
		return 0, false
	}
	return c.cost(st), true
}

// oldest returns the candidate measured longest ago, skipping skip. Ties go to
// the earlier candidate in the configured order. Caller holds c.mu.
func (c *Controller) oldest(skip Codec) (Codec, bool) {
	var best Codec
	found := false
	var bestTick int64
	for _, k := range c.cfg.Candidates {
		if k == skip {
			continue
		}
		if t := c.stat[k].lastTick; !found || t < bestTick {
			best, bestTick, found = k, t, true
		}
	}
	return best, found
}

// Stats returns a snapshot of the totals seen so far.
func (c *Controller) Stats() Stats {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := Stats{RawBytes: c.raw, WireBytes: c.wire, PerCodec: make(map[Codec]int64, len(c.perCodec)),
		Chunks: c.chunks, EntropySkips: c.skips, Probes: c.probes}
	if c.hasLink {
		s.LinkRate = c.link
	}
	for k, v := range c.perCodec {
		s.PerCodec[k] = v
	}
	return s
}
