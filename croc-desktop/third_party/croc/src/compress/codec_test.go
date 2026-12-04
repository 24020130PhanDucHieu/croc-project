package compress

import (
	"bytes"
	"crypto/rand"
	"errors"
	"strings"
	"testing"
)

var allCodecs = []Codec{CodecStored, CodecHuffman, CodecS2, CodecZstd}

func samples() map[string][]byte {
	random := make([]byte, 32776)
	rand.Read(random)
	return map[string][]byte{
		"empty":  {},
		"1byte":  {42},
		"text":   []byte(strings.Repeat("the quick brown fox jumps over the lazy dog. ", 800))[:32776],
		"random": random,
	}
}

func TestRoundTripAllCodecs(t *testing.T) {
	for _, codec := range allCodecs {
		for name, src := range samples() {
			frame := EncodeChunk(codec, nil, src)
			if len(frame) == 0 || Codec(frame[0]) != codec {
				t.Fatalf("codec %d %s: frame does not start with the codec byte", codec, name)
			}
			got, err := DecodeChunk(nil, frame, int64(len(src))+8)
			if err != nil {
				t.Fatalf("codec %d %s: %v", codec, name, err)
			}
			if !bytes.Equal(got, src) {
				t.Fatalf("codec %d %s: round trip mismatch", codec, name)
			}
		}
	}
}

func TestDecodeUnknownCodec(t *testing.T) {
	_, err := DecodeChunk(nil, []byte{200, 1, 2, 3}, 1024)
	if !errors.Is(err, ErrUnknownCodec) {
		t.Fatalf("got %v, want ErrUnknownCodec", err)
	}
	if _, err := DecodeChunk(nil, nil, 1024); err == nil {
		t.Fatal("empty frame must be an error")
	}
}

func TestDecodeRespectsMaxOut(t *testing.T) {
	src := bytes.Repeat([]byte("a"), 100000)
	for _, codec := range []Codec{CodecHuffman, CodecS2, CodecZstd} {
		frame := EncodeChunk(codec, nil, src)
		_, err := DecodeChunk(nil, frame, 1000)
		if err == nil {
			t.Fatalf("codec %d: expected an error for output above maxOut", codec)
		}
	}
	frame := EncodeChunk(CodecStored, nil, src)
	if _, err := DecodeChunk(nil, frame, 1000); !errors.Is(err, ErrDecompressedSizeExceeded) {
		t.Fatalf("stored: got %v, want ErrDecompressedSizeExceeded", err)
	}
}

func TestHuffmanFrameMatchesLegacy(t *testing.T) {
	src := samples()["text"]
	frame := EncodeChunk(CodecHuffman, nil, src)
	if !bytes.Equal(frame[1:], CompressTo(nil, src)) {
		t.Fatal("Huffman payload must equal the legacy CompressTo output")
	}
}

func TestCompressibleDataShrinks(t *testing.T) {
	src := samples()["text"]
	for _, codec := range []Codec{CodecS2, CodecZstd} {
		if n := len(EncodeChunk(codec, nil, src)); n >= len(src)/2 {
			t.Errorf("codec %d: %d bytes for %d bytes of repetitive text", codec, n, len(src))
		}
	}
}

func TestDecodeCorruptPayloadDoesNotPanic(t *testing.T) {
	for _, codec := range []Codec{CodecHuffman, CodecS2, CodecZstd} {
		frame := EncodeChunk(codec, nil, samples()["text"])
		for i := 1; i < len(frame); i += 7 {
			frame[i] ^= 0xff
		}
		DecodeChunk(nil, frame, 1<<20) // any result is fine; it must not panic
	}
}

func TestCodecString(t *testing.T) {
	want := map[Codec]string{CodecStored: "stored", CodecHuffman: "huffman", CodecS2: "s2", CodecZstd: "zstd", Codec(9): "unknown"}
	for c, s := range want {
		if c.String() != s {
			t.Errorf("Codec(%d).String() = %q, want %q", c, c.String(), s)
		}
	}
}

func TestZstdBestRoundTrip(t *testing.T) {
	text := bytes.Repeat([]byte("the quick brown fox jumps over the lazy dog and runs away. "), 700)
	rnd := make([]byte, 32776)
	rand.Read(rnd)
	for name, src := range map[string][]byte{"text": text, "random": rnd, "empty": {}} {
		frame := EncodeChunk(CodecZstdBest, nil, src)
		if frame[0] != byte(CodecZstdBest) {
			t.Fatalf("%s: frame header %d, want %d", name, frame[0], CodecZstdBest)
		}
		got, err := DecodeChunk(nil, frame, 1<<20)
		if err != nil || !bytes.Equal(got, src) {
			t.Fatalf("%s: round trip failed: %v", name, err)
		}
	}
	best := EncodeChunk(CodecZstdBest, nil, text)
	fast := EncodeChunk(CodecZstd, nil, text)
	if len(best) > len(fast) {
		t.Errorf("zstd-best frame %d bytes, larger than zstd-fastest %d", len(best), len(fast))
	}
	if CodecZstdBest.String() != "zstd-best" {
		t.Errorf("String() = %q", CodecZstdBest.String())
	}
}
