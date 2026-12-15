package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"time"

	"croc-desktop/repack"
	"github.com/klauspost/compress/s2"
	"github.com/klauspost/compress/zstd"
	"github.com/schollz/croc/v11/src/compress"
)

// Limits of the pre-send analysis: it must stay cheap and never block a send.
const (
	sampleChunk      = 32 << 10 // croc's chunk size, so the codecs are timed the way they run
	sampleBudget     = 1 << 20  // bytes read in total
	sampleMaxFiles   = 200      // files looked at when walking a folder
	sampleMaxChosen      = sampleBudget / sampleChunk
	measureMinTime       = 15 * time.Millisecond // keep timing above the clock's resolution
	measureMaxPasses     = 256
	repackSampleMaxFiles = 3
	repackSampleMaxSize  = 8 << 20 // 8 MiB
	repackWireSample     = 8 << 20 // bytes of a raw pack compressed to estimate wire size
)

// dataSample describes what a small, spread-out sample of the files looks
// like to the codecs croc-desktop can use.
type dataSample struct {
	Bytes      int64   `json:"bytes"`      // raw bytes actually sampled
	TotalBytes int64   `json:"totalBytes"` // size of the files that were seen
	Files      int     `json:"files"`
	Entropy    float64 `json:"entropy"`   // bits/byte, weighted by file size
	S2Ratio    float64 `json:"s2Ratio"`   // compressed/raw, capped at 1 (stored fallback)
	S2MBps     float64 `json:"s2MBps"`    // measured on this CPU, MB = 1e6 bytes
	ZstdRatio   float64 `json:"zstdRatio"` // the stronger zstd level
	ZstdMBps    float64 `json:"zstdMBps"`
	RepackRatio float64 `json:"repackRatio"` // packed/original over sampled zip files, 0 when none
	RepackMBps  float64 `json:"repackMBps"`
	RepackBytes int64   `json:"repackBytes"`
	Truncated   bool    `json:"truncated"` // limits or the deadline cut the sample short
}

type sampleFile struct {
	path string
	size int64
}

type sampleChunkData struct {
	data   []byte
	weight float64 // file size / bytes sampled from that file
}

// sampleData reads a few chunks spread over the files (head, middle and tail,
// not just the start), then measures entropy, ratio and speed of S2 and zstd.
func sampleData(paths []string, deadline time.Duration) (dataSample, error) {
	start := time.Now()
	expired := func() bool { return time.Since(start) >= deadline }
	var out dataSample

	var files []sampleFile
	var topLevelFiles []sampleFile
	add := func(p string, st fs.FileInfo) bool {
		if !st.Mode().IsRegular() || st.Size() == 0 {
			return true
		}
		if len(files) >= sampleMaxFiles {
			out.Truncated = true
			return false
		}
		files = append(files, sampleFile{p, st.Size()})
		return true
	}
walk:
	for _, p := range paths {
		if expired() {
			out.Truncated = true
			break
		}
		st, err := os.Lstat(p)
		if err != nil {
			return out, err
		}
		if !st.IsDir() {
			if st.Mode().IsRegular() && st.Size() > 0 {
				topLevelFiles = append(topLevelFiles, sampleFile{p, st.Size()})
			}
			if !add(p, st) {
				break walk
			}
			continue
		}
		stop := false
		_ = filepath.WalkDir(p, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil // unreadable entries are skipped, not fatal
			}
			if expired() {
				out.Truncated = true
				stop = true
				return fs.SkipAll
			}
			info, err := d.Info()
			if err != nil || d.Type()&fs.ModeSymlink != 0 {
				return nil
			}
			if !add(path, info) {
				stop = true
				return fs.SkipAll
			}
			return nil
		})
		if stop {
			break walk
		}
	}
	if len(files) == 0 {
		return out, nil
	}

	// too many files to read a chunk from each: take an even spread of them
	if len(files) > sampleMaxChosen {
		out.Truncated = true
		chosen := make([]sampleFile, 0, sampleMaxChosen)
		for i := 0; i < sampleMaxChosen; i++ {
			chosen = append(chosen, files[i*len(files)/sampleMaxChosen])
		}
		out.Files, out.TotalBytes = len(files), 0
		for _, f := range files {
			out.TotalBytes += f.size
		}
		files = chosen
	} else {
		out.Files = len(files)
		for _, f := range files {
			out.TotalBytes += f.size
		}
	}

	var sumChosen int64
	for _, f := range files {
		sumChosen += f.size
	}
	var chunks []sampleChunkData
	for _, f := range files {
		if expired() {
			out.Truncated = true
			break
		}
		n := int(float64(sampleBudget) * float64(f.size) / float64(sumChosen) / sampleChunk)
		if n < 1 {
			n = 1
		}
		if maxN := int((f.size + sampleChunk - 1) / sampleChunk); n > maxN {
			n = maxN
		}
		got, err := readSpread(f, n)
		if err != nil || len(got) == 0 {
			continue
		}
		var read int64
		for _, c := range got {
			read += int64(len(c))
		}
		if out.Bytes+read > sampleBudget {
			out.Truncated = true
			break
		}
		out.Bytes += read
		w := float64(f.size) / float64(read)
		for _, c := range got {
			chunks = append(chunks, sampleChunkData{c, w})
		}
	}
	if len(chunks) == 0 {
		return out, nil
	}

	var wRaw, wEntropy float64
	raw := make([][]byte, len(chunks))
	for i, c := range chunks {
		raw[i] = c.data
		wr := c.weight * float64(len(c.data))
		wRaw += wr
		wEntropy += wr * compress.Entropy(c.data)
	}
	out.Entropy = wEntropy / wRaw

	s2buf := make([]byte, s2.MaxEncodedLen(sampleChunk))
	s2Sizes, s2Speed := measureCodec(raw, func(src []byte) int { return len(s2.Encode(s2buf, src)) })
	out.S2Ratio, out.S2MBps = weightedRatio(chunks, s2Sizes), s2Speed

	enc, err := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedBetterCompression),
		zstd.WithEncoderConcurrency(1), zstd.WithZeroFrames(true))
	if err != nil {
		return out, err
	}
	defer enc.Close()
	zbuf := make([]byte, 0, sampleChunk*2)
	zSizes, zSpeed := measureCodec(raw, func(src []byte) int { return len(enc.EncodeAll(src, zbuf[:0])) })
	out.ZstdRatio, out.ZstdMBps = weightedRatio(chunks, zSizes), zSpeed
	out.RepackBytes, out.RepackRatio, out.RepackMBps = sampleRepack(topLevelFiles, expired)
	return out, nil
}

// sampleRepack estimates repack compression ratio and throughput by packing up
// to repackSampleMaxFiles zip-based files (<= 8 MiB each) into a temp directory.
func sampleRepack(files []sampleFile, expired func() bool) (repackBytes int64, ratio float64, mbps float64) {
	var candidates []sampleFile
	for _, f := range files {
		if expired() {
			break
		}
		ok, err := repack.Detect(f.path)
		if err != nil || !ok {
			continue
		}
		repackBytes += f.size
		if f.size <= repackSampleMaxSize && len(candidates) < repackSampleMaxFiles {
			candidates = append(candidates, f)
		}
	}
	if len(candidates) == 0 {
		return repackBytes, 0, 0
	}

	tmpDir, err := os.MkdirTemp("", "croc-repack-sample-*")
	if err != nil {
		return repackBytes, 0, 0
	}
	defer os.RemoveAll(tmpDir)

	var origSum, packedSum int64
	var elapsed time.Duration
	for i, f := range candidates {
		if expired() {
			break
		}
		tmpPack := filepath.Join(tmpDir, fmt.Sprintf("sample-%d.crocpack", i))
		t0 := time.Now()
		_, err := repack.Pack(f.path, tmpPack)
		if err != nil {
			continue
		}
		elapsed += time.Since(t0)
		st, err := os.Stat(tmpPack)
		_ = os.Remove(tmpPack)
		if err != nil {
			continue
		}
		origSum += f.size
		packedSum += st.Size()
	}
	if origSum == 0 {
		return repackBytes, 0, 0
	}
	secs := elapsed.Seconds()
	if secs <= 0 {
		secs = 1e-9
	}
	return repackBytes, float64(packedSum) / float64(origSum), float64(origSum) / secs / 1e6
}

// packWireSize estimates what a raw pack costs on the wire: the pack is not
// compressed on disk, so the transport codecs (S2 / zstd, whichever is smaller)
// are applied to its first repackWireSample bytes and the ratio extrapolated.
func packWireSize(path string) (int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return 0, err
	}
	buf := make([]byte, repackWireSample)
	n, err := io.ReadFull(f, buf)
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return 0, err
	}
	if n == 0 {
		return st.Size(), nil
	}
	buf = buf[:n]
	s2Size := len(s2.EncodeBetter(nil, buf))
	enc, err := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedBetterCompression), zstd.WithEncoderConcurrency(1))
	if err != nil {
		return 0, err
	}
	defer enc.Close()
	best := s2Size
	if z := len(enc.EncodeAll(buf, nil)); z < best {
		best = z
	}
	return int64(float64(st.Size()) * float64(best) / float64(n)), nil
}

// readSpread reads n chunks evenly spread over the file: the first at the
// start, the last at the end, the rest in between.
func readSpread(f sampleFile, n int) ([][]byte, error) {
	h, err := os.Open(f.path)
	if err != nil {
		return nil, err
	}
	defer h.Close()
	size := int64(sampleChunk)
	if f.size < size {
		size = f.size
	}
	var out [][]byte
	for i := 0; i < n; i++ {
		var pos int64
		if n > 1 {
			pos = (f.size - size) * int64(i) / int64(n-1)
		}
		buf := make([]byte, size)
		got, err := h.ReadAt(buf, pos)
		if got == 0 {
			if err == nil || errors.Is(err, os.ErrClosed) {
				continue
			}
			return out, err
		}
		out = append(out, buf[:got])
	}
	return out, nil
}

// measureCodec runs encode over every chunk and returns each compressed size
// and the speed in MB/s. The chunks are encoded repeatedly until enough time
// has passed to trust the clock.
func measureCodec(chunks [][]byte, encode func(src []byte) int) (sizes []int, mbps float64) {
	var rawTotal int64
	for _, c := range chunks {
		rawTotal += int64(len(c))
	}
	sizes = make([]int, len(chunks))
	t0 := time.Now()
	passes := 0
	for {
		for i, c := range chunks {
			n := encode(c)
			if passes == 0 {
				sizes[i] = n
			}
		}
		passes++
		if time.Since(t0) >= measureMinTime || passes >= measureMaxPasses {
			break
		}
	}
	elapsed := time.Since(t0).Seconds()
	if elapsed <= 0 {
		elapsed = 1e-9
	}
	return sizes, float64(rawTotal) * float64(passes) / elapsed / 1e6
}

// weightedRatio is compressed/raw weighted by how much of the files each chunk
// stands for. A chunk that does not shrink is sent as stored, so it counts as 1.
func weightedRatio(chunks []sampleChunkData, sizes []int) float64 {
	var num, den float64
	for i, c := range chunks {
		raw := float64(len(c.data))
		num += c.weight * math.Min(float64(sizes[i]), raw)
		den += c.weight * raw
	}
	if den == 0 {
		return 1
	}
	return num / den
}
