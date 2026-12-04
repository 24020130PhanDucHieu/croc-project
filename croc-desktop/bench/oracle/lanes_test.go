package oracle

import (
	"strings"
	"testing"

	"github.com/schollz/croc/v11/src/compress"
)

func TestReplayLanesOneLaneMatchesSerial(t *testing.T) {
	data := []byte(strings.Repeat("the quick brown fox jumps over the lazy dog. ", 40000))
	chunks := Profile(data, 1)
	l := Link{BytesPerSec: 1.25e6, BufferBytes: 262144}
	serial := Replay(chunks, l, compress.DefaultConfig())
	one := ReplayLanes(chunks, l, 1, compress.DefaultConfig())
	if serial.Total != one.Total || serial.Mix != one.Mix {
		t.Fatalf("1 lane %v %v differs from serial %v %v", one.Total, one.Mix, serial.Total, serial.Mix)
	}
}

func TestMoreLanesNeverSlowerThanOneOnFastLink(t *testing.T) {
	data := []byte(strings.Repeat("the quick brown fox jumps over the lazy dog. ", 40000))
	chunks := Profile(data, 1)
	l := Link{BytesPerSec: 500e6 / 8, BufferBytes: 262144}
	one := FixedLanes(chunks, l, 1, compress.CodecS2).Total
	four := FixedLanes(chunks, l, 4, compress.CodecS2).Total
	if four > one {
		t.Fatalf("4 lanes (%v) slower than 1 (%v)", four, one)
	}
}
