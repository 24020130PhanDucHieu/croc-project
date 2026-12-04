package main

import (
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/schollz/croc/v11/src/croc"
)

func sendFile(t *testing.T, content []byte, tech croc.Technique) (*App, *monitorReport) {
	t.Helper()
	src := filepath.Join(t.TempDir(), "payload.bin")
	if err := os.WriteFile(src, content, 0o644); err != nil {
		t.Fatal(err)
	}
	sender, sl := newTestApp()
	receiver, rl := newTestApp()
	rl.onAccept = func() { receiver.RespondAccept(true) }
	code, err := sender.StartSendWith([]string{src}, tech)
	if err != nil {
		t.Fatal(err)
	}
	if err := receiver.StartReceive(code, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	waitDone(t, rl, "receive")
	waitDone(t, sl, "send")
	return sender, sender.GetMonitorReport()
}

func TestStartSendWithTechniques(t *testing.T) {
	text := []byte(strings.Repeat("technique selection payload line. ", 40000))
	_, rep := sendFile(t, text, croc.DefaultTechnique())
	if rep == nil || rep.Controller == nil || !rep.Techniques.Adaptive {
		t.Fatalf("default technique report %+v", rep)
	}

	off := croc.DefaultTechnique()
	off.Adaptive = false
	_, rep = sendFile(t, text, off)
	if rep == nil || rep.Controller != nil || rep.Techniques.Adaptive {
		t.Fatalf("adaptive off must run croc's own path with no controller: %+v", rep)
	}

	rnd := make([]byte, 1<<20)
	rand.Read(rnd)
	noEntropy := croc.DefaultTechnique()
	noEntropy.EntropySkip = false
	_, rep = sendFile(t, rnd, noEntropy)
	if rep == nil || rep.Techniques.EntropySkip {
		t.Fatalf("report must echo entropy off: %+v", rep)
	}
	for _, d := range rep.Decisions {
		if d.Kind == "entropy" {
			t.Fatalf("entropy check is off but a decision %+v was logged", d)
		}
	}
}

func TestTechniquePresets(t *testing.T) {
	byID := map[string]techniquePreset{}
	for _, p := range NewApp().GetTechniquePresets() {
		byID[p.ID] = p
	}
	if p := byID["toi-uu"]; p.Name == "" || p.Tech != croc.DefaultTechnique() {
		t.Errorf("preset toi-uu %+v", p)
	}
	if p := byID["croc-goc"]; p.Name == "" || p.Tech.Adaptive {
		t.Errorf("preset croc-goc %+v", p)
	}
	if p := byID["chi-s2"]; p.Name == "" || !p.Tech.Adaptive || p.Tech.ZstdBest {
		t.Errorf("preset chi-s2 %+v", p)
	}
}

func TestLastTechniqueRemembered(t *testing.T) {
	a, _ := newTestApp()
	if got := a.GetLastTechnique(); got != croc.DefaultTechnique() {
		t.Fatalf("nothing chosen yet: want defaults, got %+v", got)
	}
	tech := croc.DefaultTechnique()
	tech.Backoff, tech.Pipeline = false, true
	a.rememberTechnique(tech)
	if got := a.GetLastTechnique(); got != tech {
		t.Fatalf("want %+v, got %+v", tech, got)
	}
}

func TestRefusedStartDoesNotOverwriteRememberedTechnique(t *testing.T) {
	a, _ := newTestApp()
	if _, err := a.tm.tryStart(true); err != nil { // a transfer is already running
		t.Fatal(err)
	}
	defer a.tm.reset()
	chosen := croc.DefaultTechnique()
	chosen.Adaptive = false
	if _, err := a.StartSendWith([]string{"x"}, chosen); err == nil {
		t.Fatal("start while a transfer runs must be refused")
	}
	if got := a.GetLastTechnique(); got != croc.DefaultTechnique() {
		t.Fatalf("a refused start changed the remembered technique to %+v", got)
	}
}
