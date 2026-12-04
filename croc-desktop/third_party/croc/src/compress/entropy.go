package compress

import "math"

// Entropy returns the order-0 Shannon entropy of b in bits per byte, in [0, 8].
// Values near 8 mean the bytes look uniformly random (already compressed or
// encrypted data). It says little about how compressible low-entropy data is:
// text sits near 4.5 bits yet LZ-style codecs do far better than that, so use
// it only to rule compression out, never to rank codecs.
func Entropy(b []byte) float64 {
	if len(b) == 0 {
		return 0
	}
	var hist [256]int
	for _, v := range b {
		hist[v]++
	}
	n := float64(len(b))
	var h float64
	for _, c := range hist {
		if c == 0 {
			continue
		}
		p := float64(c) / n
		h -= p * math.Log2(p)
	}
	return h
}
