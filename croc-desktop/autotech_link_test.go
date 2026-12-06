package main

import (
	"fmt"
	"math"
	"testing"
	"time"
)

const testRelay = "100.107.116.19:9009"

// run builds a finished send run on testRelay: wire MiB moved in seconds.
func run(i int, wireMiB, seconds float64, mod func(*runRecord)) runRecord {
	r := runRecord{
		ID:            fmt.Sprintf("r%d", i),
		StartedAt:     time.Date(2026, 12, 5, 1, i, 0, 0, time.UTC), // larger i = newer
		Source:        "truyền",
		Side:          "send",
		FileName:      "a.log",
		SizeBytes:     50 << 20,
		TechniqueName: "Tối ưu (mặc định)",
		DurationMs:    int64(seconds * 1000),
		WireBytes:     int64(wireMiB * (1 << 20)),
		MBps:          50 / seconds,
		Status:        "completed",
		Relay:         testRelay,
	}
	if mod != nil {
		mod(&r)
	}
	return r
}

func near(a, b float64) bool { return math.Abs(a-b) < 0.01 }

// the upload limit is not a link speed: it never feeds the estimate
func TestEstimateLinkIgnoresTheUploadLimit(t *testing.T) {
	s := Settings{RelayAddress: testRelay, ThrottleUpload: "2m"}
	if _, _, known := estimateLink(s, nil); known {
		t.Fatal("a limit alone must not make the link known")
	}
	if got := limitMBps(s); !near(got, 2) {
		t.Fatalf("limit %v", got)
	}
	runs := []runRecord{run(1, 20, 5, nil), run(2, 20, 5, nil), run(3, 20, 5, nil)}
	mbps, _, known := estimateLink(s, runs)
	if !known || !near(mbps, 20*(1<<20)/5.0/1e6) {
		t.Fatalf("history must still give the link: %.2f %v", mbps, known)
	}
}

func TestEstimateLinkFromRecentRuns(t *testing.T) {
	s := Settings{RelayAddress: testRelay}
	runs := []runRecord{run(1, 10, 10, nil), run(2, 20, 5, nil)}
	mbps, src, known := estimateLink(s, runs)
	// fewer than three runs: the fastest observed one bounds the link from below
	want := 20 * (1 << 20) / 5.0 / 1e6
	if !known || src != "lần gửi trước" || !near(mbps, want) {
		t.Fatalf("got %.2f want %.2f %q %v", mbps, want, src, known)
	}
}

func TestEstimateLinkIgnoresRunsThatSayNothing(t *testing.T) {
	s := Settings{RelayAddress: testRelay}
	runs := []runRecord{
		run(1, 50, 5, func(r *runRecord) { r.Relay = "other:9009" }),
		run(2, 50, 5, func(r *runRecord) { r.Status = "error" }),
		run(3, 50, 5, func(r *runRecord) { r.Status = "cancelled" }),
		run(4, 50, 0.5, nil), // too short to measure a link
		run(5, 0.5, 5, nil),  // too little data
		run(6, 50, 5, func(r *runRecord) { r.RateLimitMbps = 8 }),
		run(7, 50, 5, func(r *runRecord) { r.Source = "so sánh" }),
		run(8, 50, 5, func(r *runRecord) { r.Relay = "" }), // recorded before relays were kept
	}
	if mbps, src, known := estimateLink(s, runs); known {
		t.Fatalf("nothing usable, yet got %.2f from %q", mbps, src)
	}
}

func TestEstimateLinkLooksAtTheLastFiveOnly(t *testing.T) {
	s := Settings{RelayAddress: testRelay}
	runs := []runRecord{run(1, 500, 5, nil)} // oldest and fastest
	for i := 2; i <= 6; i++ {
		runs = append(runs, run(i, 10, 10, nil))
	}
	mbps, _, known := estimateLink(s, runs)
	want := 10 * (1 << 20) / 10.0 / 1e6
	if !known || !near(mbps, want) {
		t.Fatalf("the sixth-newest run must not count: got %.2f want %.2f", mbps, want)
	}
}

func TestEstimateLinkUnknownWithoutHistory(t *testing.T) {
	if _, src, known := estimateLink(Settings{RelayAddress: testRelay}, nil); known || src != "chưa biết" {
		t.Fatalf("%q %v", src, known)
	}
}

func techRun(i int, name string, mbps float64, mod func(*runRecord)) runRecord {
	return run(i, 10, 10, func(r *runRecord) {
		r.TechniqueName, r.MBps = name, mbps
		if mod != nil {
			mod(r)
		}
	})
}

func TestHistoryPrefersNeedsTwoTechniques(t *testing.T) {
	only := []runRecord{techRun(1, "Tối ưu (mặc định)", 2, nil), techRun(2, "Tối ưu (mặc định)", 2.1, nil)}
	if _, _, ok := historyPrefers(only, "a.log", 50<<20, testRelay); ok {
		t.Fatal("one technique alone proves nothing")
	}
	two := []runRecord{techRun(1, "Tối ưu (mặc định)", 1.3, nil), techRun(2, "croc gốc", 2.1, nil)}
	name, gain, ok := historyPrefers(two, "a.log", 50<<20, testRelay)
	if !ok || name != "croc gốc" || gain < 0.5 {
		t.Fatalf("got %q %.2f %v", name, gain, ok)
	}
}

func TestHistoryPrefersNeedsAClearGap(t *testing.T) {
	close := []runRecord{techRun(1, "Tối ưu (mặc định)", 2.0, nil), techRun(2, "croc gốc", 2.1, nil)}
	if _, _, ok := historyPrefers(close, "a.log", 50<<20, testRelay); ok {
		t.Fatal("a 5% gap is inside the noise")
	}
}

func TestHistoryPrefersOnlyComparableRuns(t *testing.T) {
	good := techRun(1, "Tối ưu (mặc định)", 1.3, nil)
	cases := map[string]runRecord{
		"other file type": techRun(2, "croc gốc", 2.1, func(r *runRecord) { r.FileName = "a.wav" }),
		"other relay":     techRun(2, "croc gốc", 2.1, func(r *runRecord) { r.Relay = "x:1" }),
		"other size":      techRun(2, "croc gốc", 2.1, func(r *runRecord) { r.SizeBytes = 1 << 20 }),
		"not completed":   techRun(2, "croc gốc", 2.1, func(r *runRecord) { r.Status = "error" }),
		"comparison run":  techRun(2, "croc gốc", 2.1, func(r *runRecord) { r.Source = "so sánh" }),
		"unnamed":         techRun(2, "(chưa rõ)", 2.1, nil),
		"custom":          techRun(2, "tuỳ chọn", 2.1, nil),
	}
	for name, other := range cases {
		if _, _, ok := historyPrefers([]runRecord{good, other}, "a.log", 50<<20, testRelay); ok {
			t.Errorf("%s must not count as a comparable run", name)
		}
	}
}

func TestRecordRunKeepsTheRelay(t *testing.T) {
	tm := newTransferManager()
	tm.runs = newRunStore("")
	tm.setRelay(testRelay)
	tm.recordRun(true, "completed", "x.log", 1<<20, time.Now(), nil,
		&compressionSummary{DurationMs: 1000, BytesPerSec: 1e6}, techniquePresetList(), 0)
	got := tm.runs.List()
	if len(got) != 1 || got[0].Relay != testRelay {
		t.Fatalf("%+v", got)
	}
}

func TestEstimateLinkIsTheMedianOfRecentRuns(t *testing.T) {
	s := Settings{RelayAddress: testRelay}
	// MiB/s: 10 (one lucky run), then four around 2
	runs := []runRecord{run(5, 10, 1, nil), run(4, 10, 5, nil), run(3, 10, 5, nil), run(2, 10, 5, nil), run(1, 10, 4, nil)}
	mbps, src, known := estimateLink(s, runs)
	want := 10 * (1 << 20) / 5.0 / 1e6
	if !known || src != "trung vị các lần gửi trước" || !near(mbps, want) {
		t.Fatalf("got %.2f want %.2f %q %v", mbps, want, src, known)
	}
}

func TestEstimateLinkMedianIgnoresShortRuns(t *testing.T) {
	s := Settings{RelayAddress: testRelay}
	// three runs of 2 MiB (under the 4 MiB the median needs): the fastest is used
	runs := []runRecord{run(1, 2, 1, nil), run(2, 2, 2, nil), run(3, 2, 4, nil)}
	mbps, src, known := estimateLink(s, runs)
	if !known || src != "lần gửi trước" || !near(mbps, 2*(1<<20)/1.0/1e6) {
		t.Fatalf("got %.2f %q %v", mbps, src, known)
	}
}
