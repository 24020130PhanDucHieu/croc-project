package compress

import (
	"errors"
	"fmt"
	"sync"

	"github.com/klauspost/compress/s2"
	"github.com/klauspost/compress/zstd"
)

// Codec identifies how a chunk payload is encoded. The value is the first
// byte of a framed chunk (see EncodeChunk).
type Codec byte

const (
	// CodecStored sends the bytes unchanged.
	CodecStored Codec = 0
	// CodecHuffman is the legacy flate.HuffmanOnly encoding croc has always used.
	CodecHuffman Codec = 1
	// CodecS2 is the klauspost s2 block format (LZ4 class: very fast, modest ratio).
	CodecS2 Codec = 2
	// CodecZstd is zstd at its fastest level (better ratio, slower).
	CodecZstd Codec = 3
	// CodecZstdBest is zstd at its "better compression" level: a higher ratio
	// than CodecZstd for more CPU, worth it on slow links. A sender may use it
	// only after the receiver echoed adaptive-chunk-compression-v2.
	CodecZstdBest Codec = 4
)

// String returns a short lowercase name, used in stats shown to the user.
func (c Codec) String() string {
	switch c {
	case CodecStored:
		return "stored"
	case CodecHuffman:
		return "huffman"
	case CodecS2:
		return "s2"
	case CodecZstd:
		return "zstd"
	case CodecZstdBest:
		return "zstd-best"
	default:
		return "unknown"
	}
}

// ErrUnknownCodec means a frame started with a codec byte this build does not know.
var ErrUnknownCodec = errors.New("unknown compression codec")

// zstdDecodeMemory bounds the memory one zstd frame may claim. Chunks are
// 32 KiB, so this leaves generous room without letting a hostile frame
// request a huge allocation.
const zstdDecodeMemory = 1 << 20

var (
	zstdEncoder = func() *zstd.Encoder {
		e, err := zstd.NewWriter(nil,
			zstd.WithEncoderLevel(zstd.SpeedFastest),
			zstd.WithEncoderConcurrency(4),
			zstd.WithZeroFrames(true))
		if err != nil {
			panic(err)
		}
		return e
	}()
	zstdDecoder = func() *zstd.Decoder {
		d, err := zstd.NewReader(nil,
			zstd.WithDecoderConcurrency(4),
			zstd.WithDecoderMaxMemory(zstdDecodeMemory))
		if err != nil {
			panic(err)
		}
		return d
	}()
	zstdBestEncoder = func() *zstd.Encoder {
		e, err := zstd.NewWriter(nil,
			zstd.WithEncoderLevel(zstd.SpeedBetterCompression),
			zstd.WithEncoderConcurrency(4),
			zstd.WithZeroFrames(true))
		if err != nil {
			panic(err)
		}
		return e
	}()
	scratchPool = sync.Pool{New: func() any { b := make([]byte, 0, 64<<10); return &b }}
)

// EncodeChunk returns a frame: one codec byte followed by the payload. It
// reuses dst's backing array when it is large enough.
func EncodeChunk(codec Codec, dst, src []byte) []byte {
	dst = append(dst[:0], byte(codec))
	switch codec {
	case CodecHuffman:
		sp := scratchPool.Get().(*[]byte)
		*sp = CompressTo(*sp, src)
		dst = append(dst, *sp...)
		scratchPool.Put(sp)
		return dst
	case CodecS2:
		sp := scratchPool.Get().(*[]byte)
		if need := s2.MaxEncodedLen(len(src)); cap(*sp) < need {
			*sp = make([]byte, 0, need)
		}
		enc := s2.Encode((*sp)[:cap(*sp)], src)
		dst = append(dst, enc...)
		scratchPool.Put(sp)
		return dst
	case CodecZstd:
		return zstdEncoder.EncodeAll(src, dst)
	case CodecZstdBest:
		return zstdBestEncoder.EncodeAll(src, dst)
	default: // CodecStored; an unknown codec is sent as stored, and framed as such
		dst[0] = byte(CodecStored)
		return append(dst, src...)
	}
}

// DecodeChunk reverses EncodeChunk. The decoded size never exceeds maxOut:
// larger output returns ErrDecompressedSizeExceeded.
func DecodeChunk(dst, frame []byte, maxOut int64) ([]byte, error) {
	if len(frame) == 0 {
		return nil, errors.New("empty chunk frame")
	}
	payload := frame[1:]
	switch Codec(frame[0]) {
	case CodecStored:
		if int64(len(payload)) > maxOut {
			return nil, ErrDecompressedSizeExceeded
		}
		return append(dst[:0], payload...), nil
	case CodecHuffman:
		return DecompressTo(dst, payload, maxOut)
	case CodecS2:
		n, err := s2.DecodedLen(payload)
		if err != nil {
			return nil, fmt.Errorf("s2 header: %w", err)
		}
		if int64(n) > maxOut {
			return nil, ErrDecompressedSizeExceeded
		}
		if cap(dst) < n {
			dst = make([]byte, n)
		}
		out, err := s2.Decode(dst[:n], payload)
		if err != nil {
			return nil, fmt.Errorf("s2 decode: %w", err)
		}
		return out, nil
	case CodecZstd, CodecZstdBest:
		out, err := zstdDecoder.DecodeAll(payload, dst[:0])
		if err != nil {
			return nil, fmt.Errorf("zstd decode: %w", err)
		}
		if int64(len(out)) > maxOut {
			return nil, ErrDecompressedSizeExceeded
		}
		return out, nil
	default:
		return nil, fmt.Errorf("%w: %d", ErrUnknownCodec, frame[0])
	}
}
