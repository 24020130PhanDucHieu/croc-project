package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeTemp(t *testing.T, dir, name string, data []byte) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func textBytes(n int) []byte {
	phrase := []byte("the quick brown fox jumps over the lazy dog 0123456789\n")
	return bytes.Repeat(phrase, n/len(phrase)+1)[:n]
}

func randBytes(n int, seed int64) []byte {
	b := make([]byte, n)
	rand.New(rand.NewSource(seed)).Read(b)
	return b
}

func TestSampleCompressibleText(t *testing.T) {
	p := writeTemp(t, t.TempDir(), "a.log", textBytes(2<<20))
	s, err := sampleData([]string{p}, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if s.S2Ratio >= 0.2 || s.ZstdRatio >= 0.2 {
		t.Fatalf("text must compress well, got s2 %.2f zstd %.2f", s.S2Ratio, s.ZstdRatio)
	}
	if s.Entropy > 6 {
		t.Fatalf("entropy %.2f too high for text", s.Entropy)
	}
	if s.S2MBps <= 0 || s.ZstdMBps <= 0 {
		t.Fatalf("speeds must be measured: s2 %.1f zstd %.1f MB/s", s.S2MBps, s.ZstdMBps)
	}
	if s.TotalBytes != 2<<20 || s.Files != 1 || s.Bytes > 1<<20 {
		t.Fatalf("unexpected sample %+v", s)
	}
}

func TestSampleRandomIsIncompressible(t *testing.T) {
	p := writeTemp(t, t.TempDir(), "r.bin", randBytes(2<<20, 1))
	s, err := sampleData([]string{p}, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if s.Entropy < 7.9 || s.S2Ratio < 0.97 {
		t.Fatalf("random data: entropy %.2f s2 ratio %.2f", s.Entropy, s.S2Ratio)
	}
}

func TestSampleLooksPastTheHead(t *testing.T) {
	// compressible first third, random rest: a head-only sample would lie
	data := append(textBytes(1<<20), randBytes(2<<20, 2)...)
	p := writeTemp(t, t.TempDir(), "mixed.bin", data)
	s, err := sampleData([]string{p}, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if s.S2Ratio < 0.5 {
		t.Fatalf("must sample the middle and tail too, s2 ratio %.2f", s.S2Ratio)
	}
}

func TestSampleFolderIsCapped(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 500; i++ {
		writeTemp(t, dir, fmt.Sprintf("f%03d.txt", i), textBytes(2048))
	}
	s, err := sampleData([]string{dir}, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if s.Files > 200 || s.Bytes > 1<<20 || !s.Truncated {
		t.Fatalf("folder must be capped: %+v", s)
	}
}

func TestSampleWeightsByBytes(t *testing.T) {
	// a big random file next to many tiny compressible ones: the big file rules
	dir := t.TempDir()
	writeTemp(t, dir, "big.bin", randBytes(8<<20, 3))
	for i := 0; i < 20; i++ {
		writeTemp(t, dir, fmt.Sprintf("t%02d.txt", i), textBytes(1024))
	}
	s, err := sampleData([]string{dir}, 5*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if s.S2Ratio < 0.9 {
		t.Fatalf("sample must be weighted by bytes, s2 ratio %.2f", s.S2Ratio)
	}
}

func TestSampleEmptyAndMissing(t *testing.T) {
	dir := t.TempDir()
	empty := writeTemp(t, dir, "empty", nil)
	s, err := sampleData([]string{empty}, time.Second)
	if err != nil || s.Bytes != 0 {
		t.Fatalf("empty file: %+v err %v", s, err)
	}
	if _, err := sampleData([]string{filepath.Join(dir, "gone")}, time.Second); err == nil {
		t.Fatal("a missing path must be an error")
	}
	if s, err := sampleData(nil, time.Second); err != nil || s.Bytes != 0 {
		t.Fatalf("no paths: %+v err %v", s, err)
	}
}

func TestSampleDeadlineTruncates(t *testing.T) {
	dir := t.TempDir()
	for i := 0; i < 20; i++ {
		writeTemp(t, dir, fmt.Sprintf("f%02d.bin", i), randBytes(256<<10, int64(i)))
	}
	s, err := sampleData([]string{dir}, time.Nanosecond)
	if err != nil {
		t.Fatal(err)
	}
	if !s.Truncated {
		t.Fatal("an expired deadline must mark the sample truncated")
	}
}

func TestSampleRepackIgnoresFilesInsideFolders(t *testing.T) {
	dir := t.TempDir()
	makePackableXlsx(t, filepath.Join(dir, "a.xlsx"))
	makePackableXlsx(t, filepath.Join(dir, "b.xlsx"))

	s, err := sampleData([]string{dir}, 5*time.Second)
	if err != nil {
		t.Fatalf("sampleData: %v", err)
	}
	if s.RepackBytes != 0 {
		t.Fatalf("expected RepackBytes == 0 for folder contents, got %d", s.RepackBytes)
	}
	advice := decideTechnique(s, 1, true)
	if advice.Repack {
		t.Fatalf("expected advice.Repack == false for folder contents, got %+v", advice)
	}
}

func TestSampleRepackCountsTopLevelFiles(t *testing.T) {
	dir := t.TempDir()
	xlsx := filepath.Join(dir, "top.xlsx")
	makePackableXlsx(t, xlsx)

	s, err := sampleData([]string{xlsx}, 5*time.Second)
	if err != nil {
		t.Fatalf("sampleData: %v", err)
	}
	if s.RepackBytes <= 0 {
		t.Fatalf("expected RepackBytes > 0 for directly selected xlsx, got %d", s.RepackBytes)
	}
}
