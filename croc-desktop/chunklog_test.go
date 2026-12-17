package main

import (
	"os"
	"path/filepath"
	"strings"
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

func decAt(seq, chunk int64, kind, to string) compress.Decision {
	return compress.Decision{Seq: seq, Chunk: chunk, Kind: kind, To: to, AtMs: seq * 100,
		Costs: map[string]float64{"s2": 1e-8}}
}

func TestDecisionSeqAndTag(t *testing.T) {
	l := newEvidenceLog(1000, 100)
	l.addDecision(decAt(1, 1, "start", "s2"))
	l.addDecision(decAt(2, 3, "measure", "zstd"))
	l.addDecision(decAt(3, 5, "switch", "zstd"))
	l.addDecision(decAt(4, 8, "probe", "s2"))
	l.addDecision(decAt(5, 10, "refresh", "s2"))
	l.addDecision(decAt(6, 12, "switch", "stored"))
	for i := int64(1); i <= 14; i++ {
		r := mkRec(i, "s2")
		if i == 13 {
			r.Codec, r.Entropy = "stored", 7.95
		}
		l.addChunk(r)
	}
	want := map[int64][2]interface{}{
		1: {int64(1), ""}, 2: {int64(1), ""}, 3: {int64(1), "measure"}, 4: {int64(1), ""},
		5: {int64(3), ""}, 7: {int64(3), ""}, 8: {int64(3), "probe"}, 10: {int64(3), "refresh"},
		11: {int64(3), ""}, 12: {int64(6), ""}, 13: {int64(6), "entropy"},
	}
	p := l.chunkPage(0, 500, "")
	for _, r := range p.Rows {
		if w, ok := want[r.Seq]; ok && (r.DecisionSeq != w[0].(int64) || r.Tag != w[1].(string)) {
			t.Errorf("chunk %d: got decisionSeq=%d tag=%q want %v", r.Seq, r.DecisionSeq, r.Tag, w)
		}
	}
	// no choosing decision at all -> 0
	l2 := newEvidenceLog(10, 10)
	l2.addChunk(mkRec(1, "s2"))
	if r := l2.chunkPage(0, 5, "").Rows[0]; r.DecisionSeq != 0 || r.Tag != "" {
		t.Fatalf("empty: %+v", r)
	}
}

func TestDecisionTerminalPage(t *testing.T) {
	l := newEvidenceLog(10, 100)
	l.addDecision(decAt(1, 1, "start", "s2"))
	l.addDecision(decAt(2, 3, "switch", "zstd"))
	l.addDecision(decAt(3, 5, "probe", "s2"))
	p := l.terminalPage(0, 10, "", "")
	if p.Total != 3 || p.Filtered != 3 || len(p.Lines) != 3 {
		t.Fatalf("%+v", p)
	}
	for i, ln := range p.Lines {
		d := l.decs[i]
		if ln.Text != formatDecision(d) || ln.Seq != d.Seq || ln.AtMs != d.AtMs || ln.Chunk != d.Chunk {
			t.Fatalf("line %d: %+v", i, ln)
		}
	}
	if p := l.terminalPage(0, 10, "probe", ""); p.Filtered != 1 || p.Lines[0].Kind != "probe" {
		t.Fatalf("kind: %+v", p)
	}
	if p := l.terminalPage(0, 10, "all", "SWITCH"); p.Filtered != 1 || p.Lines[0].Kind != "switch" {
		t.Fatalf("query: %+v", p)
	}
	if p := l.terminalPage(50, 10, "", ""); p.Lines == nil || len(p.Lines) != 0 {
		t.Fatalf("out of range: %+v", p)
	}
	if d, ok := l.decisionBySeq(2); !ok || d.Kind != "switch" {
		t.Fatal("bySeq")
	}
	if _, ok := l.decisionBySeq(99); ok {
		t.Fatal("bySeq missing")
	}
}

func TestExportDecisionLog(t *testing.T) {
	l := newEvidenceLog(10, 100)
	for i := int64(1); i <= 5; i++ {
		l.addDecision(decAt(i, i, "probe", "s2"))
	}
	path := filepath.Join(t.TempDir(), "d.log")
	if err := writeDecisionLog(path, l); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	lines := strings.Split(strings.TrimRight(string(b), "\n"), "\n")
	if len(lines) != 5 || !strings.HasPrefix(lines[0], "[00:00:00.100] ") || !strings.HasPrefix(lines[4], "[00:00:00.500] ") {
		t.Fatalf("%q", lines)
	}
	if fmtAtMs(3723004) != "01:02:03.004" {
		t.Fatal(fmtAtMs(3723004))
	}
}
