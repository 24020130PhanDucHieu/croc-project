package compress

import "time"

// Decision is one event in the controller's decision log. Only events that
// change or explain behaviour are recorded, never one per chunk.
type Decision struct {
	Seq   int64  `json:"seq"`
	AtMs  int64  `json:"atMs"`  // ms since the controller was created
	Chunk int64  `json:"chunk"` // index of the chunk being chosen when it happened
	Kind  string `json:"kind"`  // start | switch | measure | measure-result | probe | probe-result | entropy | jump | refresh | refresh-result | link
	From  string `json:"from,omitempty"`
	To    string `json:"to,omitempty"`
	// Costs: estimated seconds per raw byte of every measured candidate at the
	// time of the decision; StoredCost is the same for sending uncompressed.
	Costs      map[string]float64 `json:"costs,omitempty"`
	StoredCost float64            `json:"storedCost,omitempty"`
	Link       float64            `json:"link,omitempty"`     // link estimate, bytes/s
	PrevLink   float64            `json:"prevLink,omitempty"` // for kind link
	Entropy    float64            `json:"entropy,omitempty"`  // mean bits/byte, kind entropy
	OldRatio   float64            `json:"oldRatio,omitempty"` // kind jump
	NewRatio   float64            `json:"newRatio,omitempty"`
	Gain       bool               `json:"gain,omitempty"`      // kind probe-result
	ProbeMult  int                `json:"probeMult,omitempty"` // probe interval multiplier after the event
	Count      int                `json:"count,omitempty"`     // merged chunks, kind entropy
	Ratio      float64            `json:"ratio,omitempty"`     // measure-result / refresh-result: measured wire/raw of the sample chunk
	Speed      float64            `json:"speed,omitempty"`     // measure-result / refresh-result: compress speed of the sample, raw bytes/s
}

// CandidateState is the controller's current estimate for one codec.
type CandidateState struct {
	Codec    string  `json:"codec"`
	Ratio    float64 `json:"ratio"` // wire bytes per raw byte (EWMA)
	Speed    float64 `json:"speed"` // raw bytes per second while compressing (EWMA)
	Cost     float64 `json:"cost"`  // estimated seconds per raw byte; 0 when not measured
	Measured bool    `json:"measured"`
}

// Explanation is a snapshot of the cost model the controller decides with.
type Explanation struct {
	Seq        int64            `json:"seq"` // last decision sequence number
	Link       float64          `json:"link"`
	StoredCost float64          `json:"storedCost"`
	Candidates []CandidateState `json:"candidates"`
	Best       string           `json:"best"` // what Choose would pick now, ignoring probes
	ProbeMult  int              `json:"probeMult"`
	StoredRun  int              `json:"storedRun"`
	Config     Config           `json:"config"`
}

// decisionRing bounds the decision log kept in memory.
const decisionRing = 512

// linkEventGap is the minimum number of chunks between two link events, so a
// noisy estimate on a fast link does not flood the log.
const linkEventGap = 32

// record appends a decision. Caller holds c.mu.
func (c *Controller) record(d Decision) {
	c.seq++
	d.Seq = c.seq
	d.Chunk = c.chooseN
	d.AtMs = time.Since(c.t0).Milliseconds()
	if len(c.events) >= decisionRing {
		copy(c.events, c.events[1:])
		c.events = c.events[:len(c.events)-1]
	}
	c.events = append(c.events, d)
}

// costsLocked returns the estimated cost of every measured candidate.
func (c *Controller) costsLocked() map[string]float64 {
	out := make(map[string]float64, len(c.cfg.Candidates))
	if !c.hasLink {
		return out
	}
	for _, k := range c.cfg.Candidates {
		if st := c.stat[k]; st.measured() {
			out[k.String()] = c.cost(st)
		}
	}
	return out
}

// decide records the decision context for a choice. Caller holds c.mu.
func (c *Controller) decide(kind string, from, to Codec) {
	d := Decision{Kind: kind, To: to.String(), Costs: c.costsLocked(), ProbeMult: c.probeMult}
	if kind == "switch" || kind == "refresh" {
		d.From = from.String()
	}
	if c.hasLink {
		d.Link = c.link
		d.StoredCost = 1 / c.link
	}
	c.record(d)
}

// noteChoice records a switch when the regular choice changes. Probes,
// refreshes and first measurements are recorded by their own kinds and do
// not count as the regular choice. Caller holds c.mu.
func (c *Controller) noteChoice(k Codec) {
	if c.hasChoice && c.lastChoice == k {
		return
	}
	first := !c.hasChoice
	from := c.lastChoice
	c.lastChoice, c.hasChoice = k, true
	c.decide("switch", from, k)
	if first {
		c.events[len(c.events)-1].From = "" // the first choice has no predecessor
	}
}

// DecisionsSince returns the decisions newer than seq, oldest first, and how
// many newer decisions were already dropped from the ring.
func (c *Controller) DecisionsSince(seq int64) ([]Decision, int64) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.events) == 0 {
		return nil, 0
	}
	first := c.events[0].Seq
	var dropped int64
	if seq < first-1 {
		dropped = first - 1 - seq
	}
	i := 0
	if seq >= first {
		i = int(seq - first + 1)
	}
	if i >= len(c.events) {
		return nil, dropped
	}
	out := make([]Decision, len(c.events)-i)
	copy(out, c.events[i:])
	return out, dropped
}

// Explain returns the current cost model.
func (c *Controller) Explain() Explanation {
	c.mu.Lock()
	defer c.mu.Unlock()
	e := Explanation{Seq: c.seq, ProbeMult: c.probeMult, StoredRun: c.storedRun, Config: c.cfg, Best: CodecStored.String()}
	if c.hasLink {
		e.Link = c.link
		e.StoredCost = 1 / c.link
	}
	bestCost := e.StoredCost
	for _, k := range c.cfg.Candidates {
		st := c.stat[k]
		cs := CandidateState{Codec: k.String(), Ratio: st.ratio, Speed: st.speed, Measured: st.measured() && c.hasLink}
		if cs.Measured {
			cs.Cost = c.cost(st)
			if cs.Cost < bestCost {
				bestCost, e.Best = cs.Cost, cs.Codec
			}
		}
		e.Candidates = append(e.Candidates, cs)
	}
	return e
}
