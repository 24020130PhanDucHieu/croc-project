// Command oracle reports how far the real controller is from an oracle that
// knows every chunk's cost, on a modelled link. See package doc for the model.
package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"croc-desktop/bench/datasets"
	"croc-desktop/bench/oracle"
	"github.com/schollz/croc/v11/src/compress"
)

// kindAlt is a synthetic dataset: 1 MiB blocks alternating text and random,
// a harder case for the controller than a single switch.
const kindAlt datasets.Kind = "alt"

func main() {
	var (
		kindsArg   = flag.String("kinds", "all", "dataset kinds (comma list or 'all'; 'alt' = alternating text/random blocks)")
		ratesArg   = flag.String("rates", "1,10,50,500,1000,0", "link rates in Mbit/s, 0 = unlimited")
		sizesArg   = flag.String("sizes", "16", "dataset sizes in MiB (comma list, fractions allowed)")
		bufferArg  = flag.String("buffer", "0,262144", "link buffer sizes in bytes (comma list)")
		repeats    = flag.Int("repeats", 5, "encode repeats per chunk and codec (median is used)")
		dir        = flag.String("dir", `D:\croc-bench`, "scratch directory")
		lanes      = flag.Int("lanes", 1, "parallel sender lanes; >1 prints serial-vs-pipeline controller models against the best fixed codec")
		progress   = flag.Bool("v", false, "print progress to stderr")
		kindsList  []datasets.Kind
		ratesList  []float64
		sizesList  []float64
		bufferList []int
	)
	flag.Parse()

	if *kindsArg == "all" {
		kindsList = append(append(kindsList, datasets.AllKinds...), kindAlt)
	} else {
		for _, s := range split(*kindsArg) {
			kindsList = append(kindsList, datasets.Kind(s))
		}
	}
	for _, s := range split(*ratesArg) {
		ratesList = append(ratesList, parseF(s))
	}
	for _, s := range split(*sizesArg) {
		sizesList = append(sizesList, parseF(s))
	}
	for _, s := range split(*bufferArg) {
		bufferList = append(bufferList, int(parseF(s)))
	}
	if err := os.MkdirAll(*dir, 0o755); err != nil {
		fatal(err)
	}

	if *lanes > 1 {
		fmt.Printf("%-8s %7s %6s %9s | %9s %9s %9s | %9s %9s\n", "kind", "MiB", "Mbps", "buffer", "bestfix s", "serial s", "pipeln s", "serial/bf", "pipeln/bf")
	} else {
		fmt.Printf("%-8s %7s %6s %9s | %9s %9s %9s %9s %9s %9s | %8s | %s\n",
		"kind", "MiB", "Mbps", "buffer", "oracle s", "ctrl s", "huff s", "s2 s", "zstd s", "stored s", "regret", "ctrl mix st/hf/s2/zs")
	}
	for _, kind := range kindsList {
		for _, mib := range sizesList {
			data, err := dataset(*dir, kind, int64(mib*(1<<20)))
			if err != nil {
				fatal(err)
			}
			if *progress {
				fmt.Fprintf(os.Stderr, "profiling %s %.2f MiB\n", kind, mib)
			}
			chunks := oracle.Profile(data, *repeats)
			for _, mbps := range ratesList {
				for _, buf := range bufferList {
					l := oracle.Link{BytesPerSec: mbps * 1e6 / 8, BufferBytes: buf}
					if *lanes > 1 {
						bf := oracle.BestFixedLanes(chunks, l, *lanes).Total.Seconds()
						ser := oracle.ReplayLanes(chunks, l, *lanes, compress.DefaultConfig()).Total.Seconds()
						pc := compress.DefaultConfig()
						pc.Pipeline = true
						pip := oracle.ReplayLanes(chunks, l, *lanes, pc).Total.Seconds()
						fmt.Printf("%-8s %7.2f %6g %9d | %9.3f %9.3f %9.3f | %9.3f %9.3f\n", kind, mib, mbps, buf, bf, ser, pip, ser/bf, pip/bf)
						continue
					}
					o := oracle.Oracle(chunks, l)
					c := oracle.Replay(chunks, l, compress.DefaultConfig())
					fx := func(cd compress.Codec) float64 { return oracle.Fixed(chunks, l, cd).Total.Seconds() }
					// With no network time the oracle total is only encode time, a few
					// milliseconds, so a percentage would be meaningless there.
					regret := "n/a"
					if o.Total >= 20*time.Millisecond {
						regret = fmt.Sprintf("%.1f%%", (c.Total.Seconds()/o.Total.Seconds()-1)*100)
					}
					fmt.Printf("%-8s %7.2f %6g %9d | %9.3f %9.3f %9.3f %9.3f %9.3f %9.3f | %8s | %d/%d/%d/%d\n",
						kind, mib, mbps, buf, o.Total.Seconds(), c.Total.Seconds(),
						fx(compress.CodecHuffman), fx(compress.CodecS2), fx(compress.CodecZstd), fx(compress.CodecStored), regret,
						c.Mix[0], c.Mix[1], c.Mix[2], c.Mix[3])
				}
			}
		}
	}
}

// dataset returns size bytes of the given kind, read into memory.
func dataset(dir string, kind datasets.Kind, size int64) ([]byte, error) {
	if size < 1 {
		return nil, nil
	}
	if kind == kindAlt {
		return alternating(dir, size)
	}
	path, err := datasets.Generate(dir, kind, size)
	if err != nil {
		return nil, err
	}
	defer os.Remove(path)
	return os.ReadFile(path)
}

// alternating builds 1 MiB blocks of text, random, text, random, ...
func alternating(dir string, size int64) ([]byte, error) {
	const block = 1 << 20
	text, err := dataset(dir, datasets.Text, size)
	if err != nil {
		return nil, err
	}
	rnd, err := dataset(dir, datasets.Random, size)
	if err != nil {
		return nil, err
	}
	out := make([]byte, 0, size)
	for off, i := int64(0), 0; off < size; off, i = off+block, i+1 {
		end := min(off+block, size)
		if i%2 == 0 {
			out = append(out, text[off:end]...)
		} else {
			out = append(out, rnd[off:end]...)
		}
	}
	return out, nil
}

func split(s string) []string {
	var out []string
	for _, p := range strings.Split(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}

func parseF(s string) float64 {
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		fatal(err)
	}
	return v
}

func fatal(err error) {
	fmt.Fprintln(os.Stderr, err)
	os.Exit(1)
}
