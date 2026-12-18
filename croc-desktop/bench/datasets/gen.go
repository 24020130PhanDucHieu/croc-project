// Package datasets generates deterministic-size benchmark files of known
// compressibility.
package datasets

import (
	"archive/zip"
	"bufio"
	"bytes"
	cryptorand "crypto/rand"
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
)

// Kind names a dataset type.
type Kind string

const (
	Text          Kind = "text"   // English-like words: very compressible
	Log           Kind = "log"    // structured log lines: very compressible
	Random        Kind = "random" // crypto/rand bytes: incompressible
	ZipStored     Kind = "zip"    // valid zip holding random bytes: incompressible
	MixedHalfHalf Kind = "mixed"  // first half text, second half random
	// Alt alternates 1 MiB blocks of text and random data, starting with text: a
	// file whose compressibility keeps changing.
	Alt Kind = "alt"
	// ManyFiles is a folder of small text files (4-44 KiB each) in a few
	// subfolders: transfer time is dominated by per-file overhead, not bytes.
	ManyFiles Kind = "manyfiles"
)

// AllKinds lists every kind in a stable order.
var AllKinds = []Kind{Text, Log, Random, ZipStored, MixedHalfHalf}

// Generate writes a file of exactly size bytes into dir and returns its path.
// For ManyFiles it writes a folder of about size bytes and returns the folder.
func Generate(dir string, kind Kind, size int64) (string, error) {
	if kind == ManyFiles {
		return generateManyFiles(dir, size)
	}
	path := filepath.Join(dir, fmt.Sprintf("%s-%d.bin", kind, size))
	f, err := os.Create(path)
	if err != nil {
		return "", err
	}
	w := bufio.NewWriterSize(f, 1<<20)
	switch kind {
	case Text:
		err = writeText(w, size)
	case Log:
		err = writeLog(w, size)
	case Random:
		err = writeRandom(w, size)
	case MixedHalfHalf:
		if err = writeText(w, size/2); err == nil {
			err = writeRandom(w, size-size/2)
		}
	case ZipStored:
		err = writeZip(w, size)
	case Alt:
		err = writeAlt(w, size)
	default:
		err = fmt.Errorf("unknown kind %q", kind)
	}
	if err == nil {
		err = w.Flush()
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		os.Remove(path)
		return "", err
	}
	return path, nil
}

var words = func() []string {
	base := "the of and to in is that for it as was with be by on not he this are or his from at which but have an had they you were their one all we can her has there been if more when will would who so no"
	var out []string
	cur := ""
	for _, c := range base + " " {
		if c == ' ' {
			if cur != "" {
				out = append(out, cur)
				cur = ""
			}
			continue
		}
		cur += string(c)
	}
	// Extend the vocabulary with deterministic pseudo-words.
	r := rand.New(rand.NewPCG(1, 2))
	for i := 0; i < 400; i++ {
		n := 4 + r.IntN(7)
		b := make([]byte, n)
		for j := range b {
			b[j] = byte('a' + r.IntN(26))
		}
		out = append(out, string(b))
	}
	return out
}()

func writeText(w io.Writer, n int64) error {
	r := rand.New(rand.NewPCG(3, 4))
	var buf bytes.Buffer
	var written int64
	for written < n {
		buf.Reset()
		for buf.Len() < 64<<10 {
			buf.WriteString(words[r.IntN(len(words))])
			if r.IntN(12) == 0 {
				buf.WriteString(".\n")
			} else {
				buf.WriteByte(' ')
			}
		}
		chunk := buf.Bytes()
		if int64(len(chunk)) > n-written {
			chunk = chunk[:n-written]
		}
		if _, err := w.Write(chunk); err != nil {
			return err
		}
		written += int64(len(chunk))
	}
	return nil
}

func writeLog(w io.Writer, n int64) error {
	r := rand.New(rand.NewPCG(5, 6))
	services := []string{"auth", "billing", "search", "gateway", "storage"}
	levels := []string{"INFO", "INFO", "INFO", "WARN", "ERROR"}
	var buf bytes.Buffer
	var written int64
	for i := 0; written < n; i++ {
		buf.Reset()
		for buf.Len() < 64<<10 {
			fmt.Fprintf(&buf, "2026-12-01T10:%02d:%02d.%03dZ %s service=%s request_id=%08x latency_ms=%d status=%d\n",
				(i/3600)%60, (i/60)%60, i%1000, levels[r.IntN(len(levels))],
				services[r.IntN(len(services))], r.Uint32(), 1+r.IntN(900), 200+100*r.IntN(4))
			i++
		}
		chunk := buf.Bytes()
		if int64(len(chunk)) > n-written {
			chunk = chunk[:n-written]
		}
		if _, err := w.Write(chunk); err != nil {
			return err
		}
		written += int64(len(chunk))
	}
	return nil
}

func writeRandom(w io.Writer, n int64) error {
	_, err := io.CopyN(w, cryptoReader{}, n)
	return err
}

type cryptoReader struct{}

func (cryptoReader) Read(p []byte) (int, error) { return cryptorand.Read(p) }

// zipOverhead is the number of bytes a stored zip adds around its payload.
func zipOverhead() (int64, error) {
	var b bytes.Buffer
	if err := zipOf(&b, 1); err != nil {
		return 0, err
	}
	return int64(b.Len()) - 1, nil
}

func zipOf(w io.Writer, payload int64) error {
	zw := zip.NewWriter(w)
	fw, err := zw.CreateHeader(&zip.FileHeader{Name: "data.bin", Method: zip.Store})
	if err != nil {
		return err
	}
	if err := writeRandom(fw, payload); err != nil {
		return err
	}
	return zw.Close()
}

func writeZip(w io.Writer, size int64) error {
	ov, err := zipOverhead()
	if err != nil {
		return err
	}
	if size <= ov {
		return fmt.Errorf("size %d too small for a zip (overhead %d)", size, ov)
	}
	return zipOf(w, size-ov)
}

// writeAlt interleaves 1 MiB blocks of text and random data, text first.
func writeAlt(w io.Writer, size int64) error {
	const block = 1 << 20
	var text, rnd bytes.Buffer
	if err := writeText(&text, size); err != nil {
		return err
	}
	if err := writeRandom(&rnd, size); err != nil {
		return err
	}
	for off, i := int64(0), 0; off < size; off, i = off+block, i+1 {
		end := min(off+block, size)
		src := text.Bytes()
		if i%2 == 1 {
			src = rnd.Bytes()
		}
		if _, err := w.Write(src[off:end]); err != nil {
			return err
		}
	}
	return nil
}
