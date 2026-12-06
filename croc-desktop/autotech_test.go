package main

import (
	"bytes"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/schollz/croc/v11/src/croc"
)

func newAutoApp(t *testing.T, throttle string) *App {
	t.Helper()
	a := NewApp()
	a.tm.runs = newRunStore("") // memory only: never read the real archive
	a.settingsMu.Lock()
	a.settings.ThrottleUpload = throttle
	a.settingsMu.Unlock()
	return a
}

// logBytes makes log-like text with random fields: S2 and zstd differ on it,
// unlike on one phrase repeated, which both squeeze to nothing.
func logBytes(n int) []byte {
	r := rand.New(rand.NewSource(11))
	users := []string{"an", "binh", "chi", "dung", "hieu", "lan"}
	var b bytes.Buffer
	for b.Len() < n {
		fmt.Fprintf(&b, "2026-12-05 01:%02d:%02d INFO request id=%d user=%s status=%d took=%dms path=/api/v1/item/%d\n",
			r.Intn(60), r.Intn(60), r.Intn(1e7), users[r.Intn(len(users))], 200+r.Intn(5)*100, r.Intn(900), r.Intn(5000))
	}
	return b.Bytes()[:n]
}

func autoFile(t *testing.T, name string, data []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestAnalyzeCompressibleFileFollowsTheLink(t *testing.T) {
	p := autoFile(t, "a.log", logBytes(3<<20))
	slow := newAutoApp(t, "").analyze([]string{p}, &injectedLink{0.128, "đường truyền giả lập"}) // ~0.13 MB/s
	if slow.Class != "compressible" || !slow.Tech.ZstdBest || slow.LinkSource != "đường truyền giả lập" {
		t.Fatalf("slow link: %+v", slow)
	}
	fast := newAutoApp(t, "").analyze([]string{p}, &injectedLink{100, "đường truyền giả lập"}) // 100 MB/s
	if fast.Tech.ZstdBest || !fast.Tech.Adaptive || fast.Reason == "" {
		t.Fatalf("fast link: %+v", fast)
	}
}

func TestAnalyzeRandomFileSkipsStrongCompression(t *testing.T) {
	p := autoFile(t, "v.mp4", randBytes(3<<20, 9))
	a := newAutoApp(t, "").AnalyzeForTechnique([]string{p})
	if a.Class != "incompressible" || a.Tech.ZstdBest || !a.Tech.EntropySkip {
		t.Fatalf("%+v", a)
	}
}

func TestAnalyzeNeverFailsTheSend(t *testing.T) {
	app := newAutoApp(t, "")
	for name, paths := range map[string][]string{
		"no files":     nil,
		"missing file": {filepath.Join(t.TempDir(), "gone.bin")},
	} {
		a := app.AnalyzeForTechnique(paths)
		if a.Tech != croc.DefaultTechnique() || a.Reason == "" {
			t.Errorf("%s: %+v", name, a)
		}
	}
}

func TestAnalyzeUsesAClearHistoryWinner(t *testing.T) {
	a := newAutoApp(t, "")
	relay := relayKey(a.GetSettings())
	size := int64(50 << 20)
	mk := func(i int, name string, mbps float64) runRecord {
		r := run(i, 10, 10, nil)
		r.TechniqueName, r.MBps, r.Relay, r.SizeBytes = name, mbps, relay, size
		return r
	}
	a.tm.runs.Add(mk(1, "Tối ưu (mặc định)", 1.3))
	a.tm.runs.Add(mk(2, "croc gốc", 2.1))
	// the file being sent is a 50 MiB log like the recorded ones
	big := autoFile(t, "b.log", logBytes(50<<20))
	got := a.AnalyzeForTechnique([]string{big})
	if got.Tech != (croc.Technique{}) {
		t.Fatalf("the faster earlier preset (croc gốc) should be used: %+v", got)
	}
	if got.Reason == "" || !strings.Contains(got.Reason, "nhanh hơn") {
		t.Fatalf("the reason must say why: %q", got.Reason)
	}
}

func TestAnalyzeIsQuick(t *testing.T) {
	p := autoFile(t, "a.log", textBytes(8<<20))
	start := time.Now()
	newAutoApp(t, "").AnalyzeForTechnique([]string{p})
	if d := time.Since(start); d > 3*time.Second {
		t.Fatalf("analysis took %v", d)
	}
}

// An upload limit counts raw bytes, so while it binds compression cannot make
// the transfer shorter: Auto picks the CPU-light set and says why.
func TestAnalyzeUploadLimitIsNotTheLinkSpeed(t *testing.T) {
	p := autoFile(t, "a.log", logBytes(3<<20))
	a := newAutoApp(t, "128k").AnalyzeForTechnique([]string{p}) // 1 Mbit/s of raw data
	if a.Tech.ZstdBest || !a.Tech.Adaptive {
		t.Fatalf("a binding limit must select the cheap set: %+v", a)
	}
	if !strings.Contains(a.Reason, "dữ liệu gốc") || !strings.Contains(a.LinkSource, "dữ liệu gốc") {
		t.Fatalf("the reason must say the limit counts raw data: %q / %q", a.Reason, a.LinkSource)
	}
}

// With measured unthrottled history through the relay and a limit that does
// not bind (the link is slower than limit x ratio), the history decides.
func TestAnalyzeLimitAboveTheLinkLetsHistoryDecide(t *testing.T) {
	a := newAutoApp(t, "100m") // 100 MB/s raw, far above the measured link
	relay := relayKey(a.GetSettings())
	for i := 1; i <= 3; i++ {
		a.tm.runs.Add(run(i, 10, 10, func(r *runRecord) { r.Relay = relay })) // ~1 MB/s
	}
	p := autoFile(t, "a.log", logBytes(3<<20))
	got := a.AnalyzeForTechnique([]string{p})
	if !got.Tech.ZstdBest || got.LinkMBps <= 0 || strings.Contains(got.Reason, "dữ liệu gốc") {
		t.Fatalf("a slow measured link must decide, not the limit: %+v", got)
	}
}
