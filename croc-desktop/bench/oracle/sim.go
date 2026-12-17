// Package oracle replays croc's per-chunk codec decisions offline.
//
// Every chunk of a dataset is encoded once with every codec (real sizes, real
// encode times). The real compress.Controller is then replayed against a
// modelled link and compared with an oracle that knows every chunk's cost, and
// with fixed-codec baselines. Model: one connection, each chunk is encoded and
// then sent serially; the link drains at a constant rate behind a fluid buffer.
package oracle

import (
	"sort"
	"time"

	"github.com/schollz/croc/v11/src/compress"
)

// ChunkBytes is what croc encodes per chunk: an 8-byte offset plus 32 KiB.
const ChunkBytes = 32*1024 + 8

// Chunk is one chunk's measured cost under every codec, indexed by compress.Codec.
type Chunk struct {
	Raw  int
	Wire [4]int
	Enc  [4]time.Duration
}

// Link models the network: a constant drain rate (0 = unlimited) behind a
// buffer. Send returns at once while the backlog fits in BufferBytes and blocks
// until it fits otherwise, like a TCP socket buffer.
type Link struct {
	BytesPerSec float64
	BufferBytes int
}

// Result is the outcome of one simulated transfer.
type Result struct {
	Total time.Duration // until the last byte has left the link
	Mix   [4]int        // chunks per codec
}

// simEpoch is the fake clock's origin: observations carry At = simEpoch + the
// simulated time, so the controller's wall-clock link estimate runs on
// simulated time, not on how fast this replay executes.
var simEpoch = time.Unix(1_700_000_000, 0)

func secs(f float64) time.Duration { return time.Duration(f * float64(time.Second)) }

type linkState struct {
	l    Link
	qEnd time.Duration // when everything sent so far has drained
}

// send puts n bytes on the link at time t and returns when the call returns.
func (s *linkState) send(t time.Duration, n int) time.Duration {
	if s.l.BytesPerSec <= 0 {
		return t
	}
	start := max(s.qEnd, t)
	s.qEnd = start + secs(float64(n)/s.l.BytesPerSec)
	buffered := secs(float64(s.l.BufferBytes) / s.l.BytesPerSec)
	return max(t, s.qEnd-buffered)
}

// run executes the serial model. pick chooses the codec for chunk i; observe,
// if non-nil, sees what the sender would have measured.
func run(chunks []Chunk, l Link, pick func(i int) compress.Codec, observe func(compress.Observation)) Result {
	var res Result
	st := linkState{l: l}
	var t time.Duration
	for i, ch := range chunks {
		c := pick(i)
		t += ch.Enc[c]
		ret := st.send(t, ch.Wire[c])
		if observe != nil {
			o := compress.Observation{Codec: c, RawBytes: ch.Raw, WireBytes: ch.Wire[c], SendDur: ret - t, At: simEpoch.Add(ret)}
			if c != compress.CodecStored {
				o.CompressDur = ch.Enc[c]
			}
			observe(o)
		}
		t = ret
		res.Mix[c]++
	}
	res.Total = max(t, st.qEnd)
	return res
}

// runLanes is run with several sender lanes (croc's parallel data connections)
// that encode independently but share one link. The next chunk goes to the lane
// that frees up first; pick and observe see chunks in that order.
func runLanes(chunks []Chunk, l Link, lanes int, pick func(i int) compress.Codec, observe func(compress.Observation)) Result {
	if lanes < 1 {
		lanes = 1
	}
	var res Result
	st := linkState{l: l}
	free := make([]time.Duration, lanes)
	var last time.Duration
	for i, ch := range chunks {
		k := 0
		for j := range free {
			if free[j] < free[k] {
				k = j
			}
		}
		c := pick(i)
		t := free[k] + ch.Enc[c]
		ret := st.send(t, ch.Wire[c])
		if observe != nil {
			o := compress.Observation{Codec: c, RawBytes: ch.Raw, WireBytes: ch.Wire[c], SendDur: ret - t, At: simEpoch.Add(ret)}
			if c != compress.CodecStored {
				o.CompressDur = ch.Enc[c]
			}
			observe(o)
		}
		free[k] = ret
		last = max(last, ret)
		res.Mix[c]++
	}
	res.Total = max(last, st.qEnd)
	return res
}

// FixedLanes sends every chunk with one codec over several lanes.
func FixedLanes(chunks []Chunk, l Link, lanes int, c compress.Codec) Result {
	return runLanes(chunks, l, lanes, func(int) compress.Codec { return c }, nil)
}

// BestFixedLanes is the fastest of the four fixed codecs over several lanes: the
// reference the multi-lane replay is compared with (no per-chunk oracle there).
func BestFixedLanes(chunks []Chunk, l Link, lanes int) Result {
	best := FixedLanes(chunks, l, lanes, compress.CodecStored)
	for c := compress.CodecS2; c <= compress.CodecZstd; c++ {
		if f := FixedLanes(chunks, l, lanes, c); f.Total < best.Total {
			best = f
		}
	}
	return best
}

// ReplayLanes runs the real controller over several lanes on the modelled link.
func ReplayLanes(chunks []Chunk, l Link, lanes int, cfg compress.Config) Result {
	ctrl := compress.NewController(cfg)
	return runLanes(chunks, l, lanes, func(int) compress.Codec { return ctrl.Choose() }, ctrl.Observe)
}

// Fixed sends every chunk with one codec.
func Fixed(chunks []Chunk, l Link, c compress.Codec) Result {
	return run(chunks, l, func(int) compress.Codec { return c }, nil)
}

// Oracle is the best of two strategies that both know every chunk's cost: the
// per-chunk greedy choice minimising encode time plus wire time, and each fixed
// codec. With no buffer the greedy choice is exactly optimal (costs add up);
// with a buffer, encode and drain overlap, so taking the best of both keeps the
// result no worse than any fixed codec.
func Oracle(chunks []Chunk, l Link) Result {
	greedy := run(chunks, l, func(i int) compress.Codec {
		best, bestCost := compress.CodecStored, time.Duration(-1)
		for c := compress.CodecStored; c <= compress.CodecZstd; c++ {
			cost := chunks[i].Enc[c]
			if l.BytesPerSec > 0 {
				cost += secs(float64(chunks[i].Wire[c]) / l.BytesPerSec)
			}
			if bestCost < 0 || cost < bestCost {
				best, bestCost = c, cost
			}
		}
		return best
	}, nil)
	best := greedy
	for c := compress.CodecStored; c <= compress.CodecZstd; c++ {
		if f := Fixed(chunks, l, c); f.Total < best.Total {
			best = f
		}
	}
	return best
}

// Replay runs the real controller against the modelled link.
func Replay(chunks []Chunk, l Link, cfg compress.Config) Result {
	res, _ := ReplayTrace(chunks, l, cfg)
	return res
}

// ReplayTrace is Replay that also returns every observation the controller saw.
func ReplayTrace(chunks []Chunk, l Link, cfg compress.Config) (Result, []compress.Observation) {
	ctrl := compress.NewController(cfg)
	trace := make([]compress.Observation, 0, len(chunks))
	res := run(chunks, l, func(int) compress.Codec { return ctrl.Choose() }, func(o compress.Observation) {
		ctrl.Observe(o)
		trace = append(trace, o)
	})
	return res, trace
}

// Profile encodes every chunk of data with every codec and keeps the median
// encode time of repeats runs, so one slow run does not distort a chunk.
func Profile(data []byte, repeats int) []Chunk {
	if repeats < 1 {
		repeats = 1
	}
	var chunks []Chunk
	var dst []byte
	times := make([]time.Duration, repeats)
	for off := 0; off < len(data); off += ChunkBytes {
		src := data[off:min(off+ChunkBytes, len(data))]
		ch := Chunk{Raw: len(src)}
		for c := compress.CodecStored; c <= compress.CodecZstd; c++ {
			for r := range times {
				t0 := tick()
				dst = compress.EncodeChunk(c, dst, src)
				times[r] = elapsed(t0)
			}
			ch.Wire[c] = len(dst)
			sort.Slice(times, func(a, b int) bool { return times[a] < times[b] })
			ch.Enc[c] = times[repeats/2]
		}
		chunks = append(chunks, ch)
	}
	return chunks
}
