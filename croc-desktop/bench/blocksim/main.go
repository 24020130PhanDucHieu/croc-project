// Command blocksim measures how the compression block size changes the
// compressed size and speed, per dataset and codec. It answers whether the
// "block size adapted to entropy" idea (Dolev et al., 2016) is worth building
// into croc before changing the protocol: if larger blocks do not shrink the
// data noticeably, the fixed 32 KiB chunk is already good enough.
//
//	go run ./bench/blocksim -mib 16 > bench/results/blocksim.txt
package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"time"

	"croc-desktop/bench/datasets"

	"github.com/schollz/croc/v11/src/compress"
)

func entropy(b []byte) float64 { return compress.Entropy(b) }

func main() {
	mib := flag.Int("mib", 16, "dataset size in MiB")
	flag.Parse()
	dir, err := os.MkdirTemp("", "blocksim-")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	sizes := []int{8 << 10, 16 << 10, 32 << 10, 64 << 10, 128 << 10, 256 << 10}
	codecs := []compress.Codec{compress.CodecS2, compress.CodecZstd}
	kinds := []datasets.Kind{datasets.Text, datasets.Log, datasets.Alt, datasets.MixedHalfHalf, datasets.Random, datasets.ZipStored}

	fmt.Printf("%-7s %-5s", "data", "codec")
	for _, s := range sizes {
		fmt.Printf(" | %4dK ratio  MB/s", s>>10)
	}
	fmt.Printf(" | best/32K  oracle/32K\n")
	for _, k := range kinds {
		path, err := datasets.Generate(dir, k, int64(*mib)<<20)
		if err != nil {
			panic(err)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			panic(err)
		}
		for _, c := range codecs {
			wire := make([]int64, len(sizes))
			secs := make([]float64, len(sizes))
			// perSeg[i][j]: compressed bytes of segment j (256 KiB) at size i
			seg := 256 << 10
			nseg := (len(data) + seg - 1) / seg
			perSeg := make([][]int64, len(sizes))
			var dst []byte
			for i, bs := range sizes {
				perSeg[i] = make([]int64, nseg)
				t0 := time.Now()
				for off := 0; off < len(data); off += bs {
					end := min(off+bs, len(data))
					dst = compress.EncodeChunk(c, dst, data[off:end])
					wire[i] += int64(len(dst))
					perSeg[i][off/seg] += int64(len(dst))
				}
				secs[i] = time.Since(t0).Seconds()
			}
			fmt.Printf("%-7s %-5s", k, c)
			best := wire[0]
			for i := range sizes {
				fmt.Printf(" | %11.3f %5.0f", float64(wire[i])/float64(len(data)), float64(len(data))/secs[i]/1e6)
				best = min(best, wire[i])
			}
			// oracle: per 256 KiB segment, the best block size (upper bound for an
			// entropy-driven choice)
			var oracle int64
			for j := 0; j < nseg; j++ {
				m := int64(math.MaxInt64)
				for i := range sizes {
					m = min(m, perSeg[i][j])
				}
				oracle += m
			}
			fmt.Printf(" | %8.3f  %8.3f\n", float64(best)/float64(wire[2]), float64(oracle)/float64(wire[2]))
		}
	}
	_ = entropy
}
