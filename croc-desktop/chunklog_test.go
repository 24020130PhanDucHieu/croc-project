package main

import (
	"sync"
	"testing"

	"github.com/schollz/croc/v11/src/compress"
	"github.com/schollz/croc/v11/src/croc"
)

func mkRec(seq int64, codec string) croc.ChunkRecord {
	return croc.ChunkRecord{Seq: seq, Codec: codec, Raw: 32768, Wire: 1000, Entropy: -1, CompressUs: 5, SendUs: 7}
}

func TestChunkLogPagesCoverEverything(t *testing.T) {
	l := newEvidenceLog(1_000_000, 200_000)
	for i := int64(1); i <= 2500; i++ {
		c := "s2"
		if i%5 == 0 {
			c = "zstd"
		}
		l.addChunk(mkRec(i, c))
	}
	var got []int64
	for off := 0; off < 2500; off += 500 {
		p := l.chunkPage(off, 500, "")
		if p.Total != 2500 || p.Filtered != 2500 || p.Truncated || len(p.Rows) != 500 {
			t.Fatalf("page %d: %+v", off, p)
		}
		for _, r := range p.Rows {
			got = append(got, r.Seq)
		}
	}
	for i, s := range got {
		if s != int64(i+1) {
			t.Fatalf("index %d has seq %d", i, s)
		}
	}
	if len(got) != 2500 {
		t.Fatal(len(got))
	}
	z := l.chunkPage(0, 500, "zstd")
	if z.Filtered != 500 || len(z.Rows) != 500 || z.Rows[0].Seq != 5 || z.Rows[0].Codec != "zstd" {
		t.Fatalf("filter: %+v", z.Rows[0])
	}
	if l.chunkPage(0, 10, "all").Filtered != 2500 || l.chunkPage(0, 10, "nope").Filtered != 0 {
		t.Fatal("all/unknown filter")
	}
	if p := l.chunkPage(99999, 10, ""); len(p.Rows) != 0 || p.Total != 2500 {
		t.Fatalf("out of range: %+v", p)
	}
	if p := l.chunkPage(-5, 10, ""); len(p.Rows) != 10 || p.Rows[0].Seq != 1 {
		t.Fatalf("negative offset: %+v", p)
	}
	if p := l.chunkPage(0, 100000, ""); len(p.Rows) != 500 {
		t.Fatalf("limit clamp: %d", len(p.Rows))
	}
	if p := l.chunkPage(0, 0, ""); len(p.Rows) != 1 {
		t.Fatalf("limit min: %d", len(p.Rows))
	}
}

func TestChunkLogCap(t *testing.T) {
	l := newEvidenceLog(100, 50)
	for i := int64(1); i <= 110; i++ {
		l.addChunk(mkRec(i, "s2"))
	}
	p := l.chunkPage(0, 500, "")
	if p.Total != 100 || p.Dropped != 10 || !p.Truncated || p.Rows[0].Seq != 11 || p.Rows[99].Seq != 110 {
		t.Fatalf("%+v dropped=%d", p.Rows[0], p.Dropped)
	}
	l.addMissedChunks(3)
	if l.chunkPage(0, 1, "").Dropped != 13 {
		t.Fatal("missed not counted")
	}
}

func TestDecisionLog(t *testing.T) {
	l := newEvidenceLog(10, 5)
	for i := int64(1); i <= 8; i++ {
		k := "switch"
		if i%2 == 0 {
			k = "link"
		}
		l.addDecision(compress.Decision{Seq: i, Kind: k})
	}
	p := l.decisionPage(0, 500, "")
	if p.Total != 5 || p.Dropped != 3 || !p.Truncated || p.Rows[0].Seq != 4 {
		t.Fatalf("%+v", p)
	}
	if f := l.decisionPage(0, 500, "link"); f.Filtered != 3 || len(f.Rows) != 3 {
		t.Fatalf("%+v", f)
	}
	// merged entropy event replaces the last one
	l.addDecision(compress.Decision{Seq: 8, Kind: "link", Count: 9})
	if q := l.decisionPage(0, 500, ""); q.Total != 5 || q.Rows[4].Count != 9 {
		t.Fatalf("%+v", q)
	}
	// a gap in seq is reported as dropped
	l2 := newEvidenceLog(10, 50)
	l2.addDecision(compress.Decision{Seq: 1, Kind: "start"})
	l2.addDecision(compress.Decision{Seq: 5, Kind: "start"})
	if l2.decisionPage(0, 5, "").Dropped != 3 {
		t.Fatal("gap")
	}
}

func TestChunkLogConcurrent(t *testing.T) {
	l := newEvidenceLog(1000, 100)
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		for i := int64(1); i <= 5000; i++ {
			l.addChunk(mkRec(i, "s2"))
			l.addDecision(compress.Decision{Seq: i, Kind: "link"})
		}
	}()
	go func() {
		defer wg.Done()
		for i := 0; i < 2000; i++ {
			l.chunkPage(0, 500, "s2")
			l.decisionPage(0, 500, "link")
		}
	}()
	wg.Wait()
	if l.chunkPage(0, 1, "").Total != 1000 {
		t.Fatal("total")
	}
}
