package main

import (
	"context"
	"strings"
	"sync"
	"testing"
)

func TestScenarioCatalog(t *testing.T) {
	c := NewApp().GetScenarios()
	if len(c.Links) < 6 || len(c.Variants) < 4 || len(c.Kinds) < 6 {
		t.Fatalf("catalog too small: %d links, %d variants, %d kinds", len(c.Links), len(c.Variants), len(c.Kinds))
	}
	seen := map[string]bool{}
	for _, l := range c.Links {
		if seen[l.ID] || l.Name == "" {
			t.Errorf("bad or duplicate link %+v", l)
		}
		seen[l.ID] = true
		if l.RateMbps < 0 || l.RTTMs < 0 {
			t.Errorf("negative values in %+v", l)
		}
	}
	for _, v := range c.Variants {
		if seen[v.ID] || v.Name == "" {
			t.Errorf("bad or duplicate variant %+v", v)
		}
		seen[v.ID] = true
	}
}

func TestRunScenarioValidates(t *testing.T) {
	a := NewApp()
	for _, c := range []struct {
		link, kind string
		size       int
		variants   []string
	}{
		{"nope", "text", 2, []string{"legacy"}},
		{"lan", "bogus", 2, []string{"legacy"}},
		{"lan", "text", 0, []string{"legacy"}},
		{"lan", "text", 100, []string{"legacy"}},
		{"lan", "text", 2, nil},
		{"lan", "text", 2, []string{"nope"}},
	} {
		if err := a.RunScenario(c.link, c.kind, c.size, c.variants); err == nil {
			t.Errorf("%+v accepted", c)
		}
	}
}

func TestRunScenarioRefusedWhileTransferRunning(t *testing.T) {
	a := NewApp()
	a.tm.history = newHistoryManager("")
	if _, err := a.tm.tryStart(true); err != nil {
		t.Fatal(err)
	}
	defer a.tm.reset()
	err := a.RunScenario("lan", "text", 2, []string{"legacy"})
	if err == nil || !strings.Contains(err.Error(), "in progress") {
		t.Fatalf("want in-progress refusal, got %v", err)
	}
}

func runScenarioTest(t *testing.T, linkID, kind string, size int, ids ...string) []scenarioResult {
	t.Helper()
	link, _ := findScenarioLink(linkID)
	var vs []scenarioVariant
	for _, id := range ids {
		v, ok := findScenarioVariant(id)
		if !ok {
			t.Fatalf("variant %s", id)
		}
		vs = append(vs, v)
	}
	var mu sync.Mutex
	events := map[string]int{}
	emit := func(ev string, _ interface{}) {
		mu.Lock()
		events[ev]++
		mu.Unlock()
	}
	res, err := runScenario(context.Background(), link, kind, size, vs, emit)
	if err != nil {
		t.Fatal(err)
	}
	if len(res) != len(ids) {
		t.Fatalf("%d results for %d variants", len(res), len(ids))
	}
	mu.Lock()
	defer mu.Unlock()
	if events[eventScenarioStart] != len(ids) || events[eventScenarioResult] != len(ids) || events[eventScenarioProgress] == 0 {
		t.Errorf("events %v", events)
	}
	for _, r := range res {
		if !r.HashOK || r.Seconds <= 0 || r.WireBytes <= 0 {
			t.Errorf("%s: %+v", r.Variant, r)
		}
	}
	return res
}

// Every engine sends a folder of small files intact; the engines differ only in
// how they get there.
func TestScenarioManyFilesAllVariants(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	res := runScenarioTest(t, "lan", "manyfiles", 2, "legacy", "desktop", "adapt-v1", "adapt-v2", "adapt-v2-bundle")
	for _, r := range res {
		if r.Files < 32 {
			t.Errorf("%s: only %d files", r.Variant, r.Files)
		}
		if r.SizeBytes != 2<<20 {
			t.Errorf("%s: size %d", r.Variant, r.SizeBytes)
		}
	}
	// text compresses, so the engines that compress send fewer bytes than raw
	legacy, v2, bundle := res[0], res[3], res[4]
	if v2.WireBytes >= legacy.SizeBytes {
		t.Errorf("v2 wire %d not below raw size %d", v2.WireBytes, legacy.SizeBytes)
	}
	if len(v2.CodecMix) == 0 {
		t.Error("v2 has no codec mix")
	}
	t.Logf("legacy %.2fs v2 %.2fs bundle %.2fs", legacy.Seconds, v2.Seconds, bundle.Seconds)
}

func TestScenarioDynamicLinkAndLatency(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	res := runScenarioTest(t, "dynamic", "random", 8, "legacy")
	// 8 MB of random data takes ~1.5 s at 50 Mbps; the three seconds at 2 Mbps
	// in the middle must stretch it well past that.
	if res[0].Seconds < 3 {
		t.Errorf("dynamic link finished in %.2fs: the dip had no effect", res[0].Seconds)
	}
	wan := runScenarioTest(t, "wan-vn", "random", 2, "legacy")
	if wan[0].Seconds < 0.5 {
		t.Errorf("RTT 40 ms link finished in %.2fs", wan[0].Seconds)
	}
}
