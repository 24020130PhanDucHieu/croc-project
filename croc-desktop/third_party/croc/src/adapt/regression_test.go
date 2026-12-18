package adapt

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSampleEveryChunkWhenNIsOne(t *testing.T) {
	text := bytes.Repeat([]byte("the quick brown fox jumps over the lazy dog\n"), 800)[:DefaultChunkSize]
	for n, want := range map[int]uint64{1: 64, 2: 32, 16: 4} {
		c := NewController(Config{Mode: ModeV2, EnableT3: true, FixedBWMbps: 50, SampleEvery: n}, 4, 4, false, 0)
		s := NewWorkerScratch()
		for i := 0; i < 64; i++ {
			if _, _, err := c.ProcessChunkInto(s, text, int64(i)*DefaultChunkSize); err != nil {
				t.Fatal(err)
			}
		}
		if got := c.rrSeq.Load(); got != want {
			t.Errorf("SampleEvery=%d: %d samples, want %d", n, got, want)
		}
	}
}

func TestChunkLogKeepsEveryFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "log.csv")
	cfg := Config{Mode: ModeV2, EnableT3: true, FixedBWMbps: 50, LogChunks: true, LogFile: path}
	for _, chunks := range []int{10, 2} {
		c := NewController(cfg, 4, 4, false, 0)
		s := NewWorkerScratch()
		for i := 0; i < chunks; i++ {
			if _, _, err := c.ProcessChunkInto(s, make([]byte, DefaultChunkSize), int64(i)*DefaultChunkSize); err != nil {
				t.Fatal(err)
			}
		}
		c.Close()
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if lines := bytes.Count(b, []byte("\n")); lines != 13 {
		t.Fatalf("log has %d lines, want 1 header + 12 rows", lines)
	}
}

func TestLogFlagWithoutFileNameStillLogs(t *testing.T) {
	t.Setenv("CROC_ADAPT_LOG", "1")
	t.Setenv("CROC_ADAPT_LOG_FILE", "")
	if got := LoadConfigFromEnv().LogFile; got == "" {
		t.Fatal("CROC_ADAPT_LOG=1 produced no log file name")
	}
}

func TestInheritFromKeepsLearnedState(t *testing.T) {
	cfg := Config{Mode: ModeV2, EnableT2: true, EnableT3: true}
	first := NewController(cfg, 4, 4, false, 0)
	start := time.Now()
	// A fully blocked link moving 1 MiB in one second.
	first.net.RecordWriteAt(0, 1<<20, time.Second, start.Add(time.Second))
	learned := first.NetSnapshot()
	if !learned.HasRealSample {
		t.Fatal("no sample recorded")
	}

	next := NewController(cfg, 4, 4, false, 0)
	next.InheritFrom(first)
	if got := next.NetSnapshot(); !got.HasRealSample || got.EffBandwidthBps != learned.EffBandwidthBps {
		t.Fatalf("estimate not carried over: %+v want %+v", got, learned)
	}
	if next.stats != first.stats {
		t.Fatal("codec statistics not carried over")
	}

	// v1 is an ablation baseline and must keep its original per-file behavior.
	v1 := NewController(Config{Mode: ModeV1}, 4, 4, false, 0)
	v1.InheritFrom(first)
	if v1.net == first.net {
		t.Fatal("v1 inherited v2 state")
	}
}
