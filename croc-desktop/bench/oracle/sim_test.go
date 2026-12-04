package oracle

import (
	"math/rand/v2"
	"testing"
	"time"

	"github.com/schollz/croc/v11/src/compress"
)

const chunkBytes = 32776

// table builds n chunks with the given per-codec ratio and encode time.
// Index = compress.Codec (0 stored, 1 huffman, 2 s2, 3 zstd).
func table(n int, ratio [4]float64, enc [4]time.Duration) []Chunk {
	cs := make([]Chunk, n)
	for i := range cs {
		cs[i].Raw = chunkBytes
		for c := 0; c < 4; c++ {
			cs[i].Wire[c] = int(float64(chunkBytes) * ratio[c])
			cs[i].Enc[c] = enc[c]
		}
	}
	return cs
}

func TestOracleNeverWorseThanAnyFixed(t *testing.T) {
	r := rand.New(rand.NewPCG(1, 2))
	for trial := 0; trial < 20; trial++ {
		cs := make([]Chunk, 60)
		for i := range cs {
			cs[i].Raw = chunkBytes
			for c := 0; c < 4; c++ {
				ratio := 0.2 + 0.8*r.Float64()
				if c == 0 {
					ratio = 1
				}
				cs[i].Wire[c] = int(float64(chunkBytes) * ratio)
				cs[i].Enc[c] = time.Duration(1+r.IntN(400)) * time.Microsecond
			}
		}
		for _, rate := range []float64{0, 1e5, 1e6, 1e7, 1e9} {
			l := Link{BytesPerSec: rate}
			o := Oracle(cs, l).Total
			for c := compress.CodecStored; c <= compress.CodecZstd; c++ {
				if f := Fixed(cs, l, c).Total; o > f+time.Microsecond {
					t.Fatalf("trial %d rate %g: oracle %v worse than fixed codec %d %v", trial, rate, o, c, f)
				}
			}
		}
	}
}

func TestRandomDataRegretIsZero(t *testing.T) {
	// Nothing compresses: every codec's output equals its input.
	cs := table(400, [4]float64{1, 1, 1, 1}, [4]time.Duration{5 * time.Microsecond, 80 * time.Microsecond, 40 * time.Microsecond, 150 * time.Microsecond})
	l := Link{BytesPerSec: 1e6}
	o := Oracle(cs, l).Total
	c := Replay(cs, l, compress.DefaultConfig()).Total
	if regret := float64(c)/float64(o) - 1; regret > 0.02 {
		t.Fatalf("regret %.3f on incompressible data, want <= 0.02 (oracle %v, controller %v)", regret, o, c)
	}
}

func TestEmptyAndTiny(t *testing.T) {
	l := Link{BytesPerSec: 1e6}
	if got := Oracle(nil, l).Total; got != 0 {
		t.Fatalf("empty oracle total %v, want 0", got)
	}
	if got := Replay(nil, l, compress.DefaultConfig()).Total; got != 0 {
		t.Fatalf("empty replay total %v, want 0", got)
	}
	one := table(1, [4]float64{1, 0.6, 0.5, 0.3}, [4]time.Duration{time.Microsecond, 60 * time.Microsecond, 30 * time.Microsecond, 150 * time.Microsecond})
	for name, res := range map[string]Result{
		"oracle": Oracle(one, l), "replay": Replay(one, l, compress.DefaultConfig()), "fixed": Fixed(one, l, compress.CodecS2),
	} {
		if res.Total <= 0 {
			t.Fatalf("%s on one chunk: total %v, want > 0", name, res.Total)
		}
	}
}

func TestUnlimitedLinkNoDivideByZero(t *testing.T) {
	cs := table(50, [4]float64{1, 0.6, 0.5, 0.3}, [4]time.Duration{time.Microsecond, 60 * time.Microsecond, 30 * time.Microsecond, 150 * time.Microsecond})
	l := Link{BytesPerSec: 0}
	o := Oracle(cs, l)
	if o.Mix[compress.CodecStored] != 50 {
		t.Fatalf("unlimited link: oracle mix %v, want all 50 chunks stored (cheapest to encode)", o.Mix)
	}
	if o.Total != 50*time.Microsecond {
		t.Fatalf("unlimited link: oracle total %v, want 50µs (encode time only)", o.Total)
	}
	_ = Replay(cs, l, compress.DefaultConfig()) // must not panic or hang
}

func TestBufferHidesLinkRate(t *testing.T) {
	cs := table(100, [4]float64{1, 0.6, 0.5, 0.3}, [4]time.Duration{time.Microsecond, 60 * time.Microsecond, 30 * time.Microsecond, 150 * time.Microsecond})
	l := Link{BytesPerSec: 1e6, BufferBytes: 1 << 30} // buffer far larger than the data
	res, trace := ReplayTrace(cs, l, compress.DefaultConfig())
	if len(trace) != len(cs) {
		t.Fatalf("trace has %d observations, want %d", len(trace), len(cs))
	}
	for i, o := range trace {
		if o.SendDur != 0 {
			t.Fatalf("chunk %d: SendDur %v, want 0 while the buffer absorbs everything", i, o.SendDur)
		}
	}
	if res.Total <= 0 {
		t.Fatalf("total %v, want > 0: the link still has to drain", res.Total)
	}
}
