// Command codecs measures each chunk codec's ratio and speed on every dataset
// kind, using croc's real chunk size. Output feeds the benchmark report.
package main

import (
	"fmt"
	"os"
	"time"

	"croc-desktop/bench/datasets"
	"github.com/schollz/croc/v11/src/compress"
)

const chunk = 32*1024 + 8 // 8-byte offset header + TCP_BUFFER_SIZE/2

func main() {
	dir, err := os.MkdirTemp("", "codecs-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	fmt.Printf("%-7s %-8s %8s %12s %12s\n", "kind", "codec", "ratio", "encode MB/s", "decode MB/s")
	for _, kind := range datasets.AllKinds {
		path, err := datasets.Generate(dir, kind, 16<<20)
		if err != nil {
			panic(err)
		}
		data, _ := os.ReadFile(path)
		for _, codec := range []compress.Codec{compress.CodecStored, compress.CodecHuffman, compress.CodecS2, compress.CodecZstd} {
			var wire int
			var enc, dec []byte
			frames := make([][]byte, 0, len(data)/chunk+1)
			t0 := time.Now()
			for off := 0; off < len(data); off += chunk {
				end := min(off+chunk, len(data))
				enc = compress.EncodeChunk(codec, enc, data[off:end])
				wire += len(enc)
				frames = append(frames, append([]byte(nil), enc...))
			}
			encDur := time.Since(t0)
			t1 := time.Now()
			for _, f := range frames {
				dec, err = compress.DecodeChunk(dec, f, chunk+8)
				if err != nil {
					panic(err)
				}
			}
			decDur := time.Since(t1)
			mb := float64(len(data)) / 1e6
			fmt.Printf("%-7s %-8s %8.3f %12.0f %12.0f\n", kind, codec, float64(wire)/float64(len(data)), mb/encDur.Seconds(), mb/decDur.Seconds())
		}
		os.Remove(path)
	}
}
