package main

import (
	"strings"
	"testing"

	"github.com/schollz/croc/v11/src/croc"
)

// Samples taken from real runs of sampleData on D:\croc-test (this laptop).
var (
	sampleLog = dataSample{Bytes: 1 << 20, TotalBytes: 50 << 20, Files: 1, Entropy: 5.08,
		S2Ratio: 0.36, S2MBps: 273, ZstdRatio: 0.23, ZstdMBps: 33}
	sampleWAV = dataSample{Bytes: 1 << 20, TotalBytes: 32 << 20, Files: 1, Entropy: 7.36,
		S2Ratio: 1.00, S2MBps: 2903, ZstdRatio: 0.93, ZstdMBps: 34}
	sampleRandom = dataSample{Bytes: 1 << 20, TotalBytes: 40 << 20, Files: 1, Entropy: 7.99,
		S2Ratio: 1.00, S2MBps: 3204, ZstdRatio: 1.00, ZstdMBps: 218}
	sampleCode = dataSample{Bytes: 1 << 20, TotalBytes: 20 << 20, Files: 1, Entropy: 5.01,
		S2Ratio: 0.08, S2MBps: 2049, ZstdRatio: 0.02, ZstdMBps: 126}
)

func TestDecideTinyUsesDefaults(t *testing.T) {
	s := sampleLog
	s.TotalBytes, s.Bytes = 300<<10, 300<<10
	a := decideTechnique(s, 5, true)
	if a.Class != "tiny" || a.Tech != croc.DefaultTechnique() || a.Reason == "" {
		t.Fatalf("%+v", a)
	}
}

func TestDecideRandomSkipsStrongCompression(t *testing.T) {
	for _, known := range []bool{true, false} {
		a := decideTechnique(sampleRandom, 5, known)
		if a.Class != "incompressible" || a.Tech.ZstdBest || !a.Tech.EntropySkip || !a.Tech.Adaptive || a.Reason == "" {
			t.Fatalf("known=%v %+v", known, a)
		}
	}
}

func TestDecideSameLogDiffersWithLinkSpeed(t *testing.T) {
	slow := decideTechnique(sampleLog, 1, true) // 1 MB/s: strong zstd pays off
	if slow.Class != "compressible" || !slow.Tech.ZstdBest {
		t.Fatalf("slow link: %+v", slow)
	}
	for _, l := range []float64{10, 100} { // fast link: the CPU is the bottleneck
		fast := decideTechnique(sampleLog, l, true)
		if fast.Tech.ZstdBest || !fast.Tech.Adaptive {
			t.Fatalf("link %.0f MB/s: %+v", l, fast)
		}
	}
}

func TestDecideWAVDoesNotUseStrongZstd(t *testing.T) {
	// the case that made "Tối ưu" 2x slower than croc gốc: 7% gain at 34 MB/s
	for _, l := range []float64{1.3, 10, 100} {
		a := decideTechnique(sampleWAV, l, true)
		if a.Class != "light" || a.Tech.ZstdBest {
			t.Fatalf("link %.1f MB/s: %+v", l, a)
		}
	}
	if a := decideTechnique(sampleWAV, 0, false); a.Tech.ZstdBest {
		t.Fatalf("unknown link must not enable strong zstd for the WAV: %+v", a)
	}
}

func TestDecideUnknownLinkMinimisesRegret(t *testing.T) {
	a := decideTechnique(sampleLog, 0, false)
	if !a.Tech.ZstdBest {
		t.Fatalf("log with unknown link: strong zstd loses 5%% at worst but gains 30%% on slow links: %+v", a)
	}
	if a.Reason == "" || a.LinkMBps != 0 {
		t.Fatalf("%+v", a)
	}
}

func TestDecideEchoesLinkAndNeverPicksPipeline(t *testing.T) {
	for _, s := range []dataSample{sampleLog, sampleWAV, sampleRandom, sampleCode} {
		for _, l := range []float64{0.5, 1, 10, 100, 1000} {
			a := decideTechnique(s, l, true)
			if a.Tech.Pipeline || a.Reason == "" || a.LinkMBps != l || !a.Tech.Adaptive {
				t.Fatalf("%+v link %v: %+v", s, l, a)
			}
		}
	}
}

func TestDecideInvalidMeasurementFallsBackToDefaults(t *testing.T) {
	s := sampleLog
	s.S2MBps = 0
	a := decideTechnique(s, 5, true)
	if a.Tech != croc.DefaultTechnique() || a.Class != "unknown" || a.Reason == "" {
		t.Fatalf("%+v", a)
	}
	if a := decideTechnique(dataSample{}, 5, true); a.Class != "unknown" && a.Class != "tiny" {
		t.Fatalf("empty sample: %+v", a)
	}
}

func TestDecideInvalidLinkCountsAsUnknown(t *testing.T) {
	a := decideTechnique(sampleLog, -3, true)
	if a.LinkMBps != 0 || !a.Tech.ZstdBest {
		t.Fatalf("a non-positive link speed must be treated as unknown: %+v", a)
	}
}

func TestDecideRepackOnSlowLink(t *testing.T) {
	s := sampleRandom
	s.TotalBytes = 40 << 20
	s.RepackBytes = 40 << 20
	s.RepackRatio = 0.5
	s.RepackMBps = 10

	a := decideTechnique(s, 1, true)
	if !a.Repack {
		t.Fatalf("expected Repack=true on slow link, got %+v", a)
	}
	wantSaving := float64(40<<20) * 0.5
	if a.RepackSaving != wantSaving {
		t.Fatalf("RepackSaving = %.0f, want %.0f", a.RepackSaving, wantSaving)
	}
	if !strings.Contains(a.Reason, "phiên bản") || !strings.Contains(a.Reason, "từng byte") {
		t.Fatalf("Reason must mention receiver version and non-byte-identical restore: %q", a.Reason)
	}
}

func TestDecideNoRepackOnFastLink(t *testing.T) {
	s := sampleRandom
	s.TotalBytes = 40 << 20
	s.RepackBytes = 40 << 20
	s.RepackRatio = 0.5
	s.RepackMBps = 2

	a := decideTechnique(s, 100, true)
	if a.Repack {
		t.Fatalf("expected Repack=false on fast link, got %+v", a)
	}
}

func TestDecideNoRepackWhenRatioAbove085(t *testing.T) {
	s := sampleRandom
	s.TotalBytes = 40 << 20
	s.RepackBytes = 40 << 20
	s.RepackRatio = 0.86
	s.RepackMBps = 20

	a := decideTechnique(s, 1, true)
	if a.Repack {
		t.Fatalf("expected Repack=false when RepackRatio > 0.85, got %+v", a)
	}
}

func TestDecideNoRepackWhenTiny(t *testing.T) {
	s := sampleRandom
	s.Bytes = 512 << 10
	s.TotalBytes = 512 << 10
	s.RepackBytes = 512 << 10
	s.RepackRatio = 0.4
	s.RepackMBps = 20

	a := decideTechnique(s, 1, true)
	if a.Repack {
		t.Fatalf("expected Repack=false when tiny (< 1 MiB), got %+v", a)
	}
}
