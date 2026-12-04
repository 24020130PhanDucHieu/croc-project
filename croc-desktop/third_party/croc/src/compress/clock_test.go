package compress

import "testing"

// A 32 KiB s2 encode takes about 10-100 µs. Go's default clock on Windows ticks
// at about 0.5 ms, so most readings of such short work would be 0.
func TestElapsedResolvesShortWork(t *testing.T) {
	src := make([]byte, 32776)
	for i := range src {
		src[i] = byte(i % 251)
	}
	var dst []byte
	zero := 0
	const n = 2000
	for i := 0; i < n; i++ {
		t0 := Tick()
		dst = EncodeChunk(CodecS2, dst, src)
		d := Elapsed(t0)
		if d < 0 {
			t.Fatalf("negative duration %v", d)
		}
		if d == 0 {
			zero++
		}
	}
	if frac := float64(zero) / n; frac > 0.05 {
		t.Fatalf("%.1f%% of short measurements read 0 (timer too coarse), want < 5%%", frac*100)
	}
}

func TestElapsedMonotonic(t *testing.T) {
	t0 := Tick()
	prev := Elapsed(t0)
	for i := 0; i < 1000; i++ {
		cur := Elapsed(t0)
		if cur < prev {
			t.Fatalf("clock went backwards: %v after %v", cur, prev)
		}
		prev = cur
	}
}
