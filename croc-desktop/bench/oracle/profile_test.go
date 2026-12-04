package oracle

import (
	"bytes"
	"testing"

	"github.com/schollz/croc/v11/src/compress"
)

// A 32 KiB s2 encode takes about 10-100 µs. The default Go clock on Windows
// ticks at about 0.5 ms, so Profile must use a finer timer, otherwise almost
// every measured encode time is 0 and the whole simulation is meaningless.
func TestProfileMeasuresShortEncodes(t *testing.T) {
	data := bytes.Repeat([]byte("adaptive compression profile test line. "), 100000) // about 4 MB
	chunks := Profile(data, 3)
	if len(chunks) < 100 {
		t.Fatalf("got %d chunks, want about %d", len(chunks), len(data)/ChunkBytes)
	}
	zero := 0
	for _, c := range chunks {
		if c.Enc[compress.CodecS2] == 0 {
			zero++
		}
	}
	if frac := float64(zero) / float64(len(chunks)); frac > 0.01 {
		t.Fatalf("%.0f%% of s2 encode times measured as 0 (timer too coarse), want < 1%%", frac*100)
	}
}

func TestProfileWireSizesMatchEncoder(t *testing.T) {
	data := bytes.Repeat([]byte("x"), ChunkBytes+100)
	chunks := Profile(data, 1)
	if len(chunks) != 2 || chunks[0].Raw != ChunkBytes || chunks[1].Raw != 100 {
		t.Fatalf("chunking wrong: %+v", chunks)
	}
	want := len(compress.EncodeChunk(compress.CodecZstd, nil, data[:ChunkBytes]))
	if chunks[0].Wire[compress.CodecZstd] != want {
		t.Fatalf("wire %d, want %d", chunks[0].Wire[compress.CodecZstd], want)
	}
}
