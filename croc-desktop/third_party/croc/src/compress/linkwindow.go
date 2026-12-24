package compress

import (
	"math"
	"time"
)

// The link rate is measured on the wall clock: wire bytes that really left in a
// sliding window, divided by the window's length. The time one send call blocks
// is a poor ruler: a socket or relay buffer of a few hundred KB to a few MB
// absorbs sends at once (they look infinitely fast) and then blocks one send
// for a whole refill (it looks slow), and with several connections each blocked
// send sees only its share of the link. A window longer than the time the
// buffers need to drain sees none of that.
const (
	// linkWindow is the span the rate is averaged over. Buffers of up to ~20 MB
	// drain well inside it at 10 MB/s and faster.
	linkWindow = 2 * time.Second
	// linkMinSpan and linkMinChunks: before the window holds this much, the
	// send-time estimate is used alone; its weight then fades out until the
	// window is full.
	linkMinSpan   = 500 * time.Millisecond
	linkMinChunks = 16
	// linkIdleBusy: when the sends of a full window kept the connections
	// blocked for less than this fraction of the wall-clock span, the link was
	// not the bottleneck (the producer, e.g. compression, was) and the measured
	// rate is only a lower bound. The estimate is then raised, doubling every
	// linkWindow while this holds (up to linkIdleBoost), until the controller
	// tries sending raw and the link shows its real speed.
	linkIdleBusy = 0.5
	// linkIdleBoost caps that raise at this multiple of the measured rate: a
	// nudge large enough to make a CPU-bound controller try raw sending when it
	// pays, small enough that a transfer whose producer is simply slower than
	// the link is not talked into abandoning a codec that wins by a wide margin.
	linkIdleBoost = 4.0
)

// linkEpoch anchors the real clock; Tick is opaque (QueryPerformanceCounter on
// Windows), so nanoseconds come from Elapsed.
var linkEpoch = Tick()

func clockNow() int64 { return int64(Elapsed(linkEpoch)) }

type linkRec struct{ t, wire, send int64 } // ns, bytes, ns

// linkRing keeps the chunks that completed in the last linkWindow. recs[head]
// is the anchor: it marks where the span starts, its own bytes are not counted.
type linkRing struct {
	recs       []linkRec
	head       int
	wire, send int64 // sums over recs[head+1:]
	last       int64
	unsat      bool
	unsatSince int64
}

func (w *linkRing) reset() {
	w.recs, w.head, w.wire, w.send = w.recs[:0], 0, 0, 0
	w.unsat = false
}

func (w *linkRing) add(t, wire, send int64) {
	if len(w.recs) > w.head && t-w.last > int64(linkWindow) {
		w.reset() // a pause (between files, a stalled link): the old data is stale
	}
	if t < w.last {
		t = w.last // concurrent senders may report slightly out of order
	}
	w.last = t
	w.recs = append(w.recs, linkRec{t, wire, send})
	if len(w.recs)-w.head > 1 {
		w.wire += wire
		w.send += send
	}
	for len(w.recs)-w.head >= 2 && w.recs[w.head+1].t <= t-int64(linkWindow) {
		w.head++
		a := w.recs[w.head]
		w.wire -= a.wire
		w.send -= a.send
	}
	if w.head > 1024 && w.head*2 > len(w.recs) {
		n := copy(w.recs, w.recs[w.head:])
		w.recs, w.head = w.recs[:n], 0
	}
}

// measure returns the wire rate over the window, the fraction of the span the
// sends were blocked (summed over connections), the span, and the number of
// chunks counted.
func (w *linkRing) measure() (rate, busy float64, span time.Duration, n int) {
	n = len(w.recs) - w.head - 1
	if n < 1 {
		return 0, 0, 0, 0
	}
	sp := w.last - w.recs[w.head].t
	if sp <= 0 {
		return 0, 0, 0, 0
	}
	s := float64(sp) / 1e9
	return float64(w.wire) / s, float64(w.send) / float64(sp), time.Duration(sp), n
}

// updateLink folds one observation into the link estimate and reports whether
// the controller has an estimate afterwards. Caller holds c.mu.
func (c *Controller) updateLink(o Observation) bool {
	if o.WireBytes <= 0 {
		return c.hasLink
	}
	if o.SendDur > 0 {
		// Send-time estimate: decayed sum of bytes / decayed sum of send time. A
		// send absorbed by a TCP buffer adds almost no time, so it cannot
		// dominate. Its duration is clamped so it cannot claim more than
		// MaxLinkRate. Only a bootstrap now, see the window below.
		dur := o.SendDur.Seconds()
		if floor := float64(o.WireBytes) / c.cfg.MaxLinkRate; dur < floor {
			dur = floor
		}
		decay := 1 - c.cfg.Alpha
		c.linkBytes = c.linkBytes*decay + float64(o.WireBytes)
		c.linkTime = c.linkTime*decay + dur
	}
	var t int64
	if o.At.IsZero() {
		t = clockNow()
	} else {
		t = o.At.UnixNano()
	}
	c.win.add(t, int64(o.WireBytes), int64(o.SendDur))

	hasOld := c.linkTime > 0
	rate, busy, span, n := c.win.measure()
	if n < linkMinChunks || span < linkMinSpan {
		if !hasOld {
			return c.hasLink
		}
		c.link = min(c.linkBytes/c.linkTime, c.cfg.BootstrapLinkCap)
		return true
	}
	est := rate
	if span >= linkWindow {
		if busy < linkIdleBusy {
			if !c.win.unsat {
				c.win.unsat, c.win.unsatSince = true, c.win.last
			}
			est *= min(linkIdleBoost, math.Exp2(float64(c.win.last-c.win.unsatSince)/float64(linkWindow)))
		} else {
			c.win.unsat = false
		}
	}
	est = min(est, c.cfg.MaxLinkRate)
	if !hasOld || span >= linkWindow {
		c.link = est
		return true
	}
	// Fade from the send-time estimate to the window, geometrically so a
	// 10x gap between them is crossed in even steps.
	f := float64(span-linkMinSpan) / float64(linkWindow-linkMinSpan)
	old := min(c.linkBytes/c.linkTime, c.cfg.BootstrapLinkCap)
	c.link = math.Exp((1-f)*math.Log(old) + f*math.Log(est))
	return true
}
