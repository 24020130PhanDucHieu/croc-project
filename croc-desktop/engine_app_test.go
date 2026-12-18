package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestEngineAdaptMapping(t *testing.T) {
	for _, c := range []struct {
		engine string
		on     bool
		bundle bool
	}{{"", false, false}, {"desktop", false, false}, {"bogus", false, false},
		{"adapt-v1", true, false}, {"adapt-v2", true, false}, {"adapt-v2-bundle", true, true}} {
		opts := buildCrocOptions(Settings{CompressEngine: c.engine}, true)
		if (opts.Adapt != nil) != c.on || engineBundles(c.engine) != c.bundle {
			t.Errorf("%q: adapt=%v bundle=%v", c.engine, opts.Adapt != nil, engineBundles(c.engine))
		}
	}
	if o := buildCrocOptions(Settings{CompressEngine: "adapt-v2", NoCompress: true}, true); o.Adapt != nil {
		t.Error("\"no compression\" must win over the engine choice")
	}
}

// realTransfer sends src with both apps set to engine and returns the
// directory the receiver wrote into and the sender app.
func realTransfer(t *testing.T, src, engine string) (string, *App) {
	t.Helper()
	sender, sl := newTestApp()
	receiver, rl := newTestApp()
	sender.settings.CompressEngine = engine
	receiver.settings.CompressEngine = engine
	rl.onAccept = func() { receiver.RespondAccept(true) }
	code, err := sender.StartSend([]string{src})
	if err != nil {
		t.Fatal(err)
	}
	out := t.TempDir()
	if err := receiver.StartReceive(code, out); err != nil {
		t.Fatal(err)
	}
	waitDone(t, rl, "receive")
	waitDone(t, sl, "send")
	return out, sender
}

func TestRealTransferWithCrocAdapt(t *testing.T) {
	content := []byte(strings.Repeat("real transfer through croc-adapt. ", 60000))
	src := filepath.Join(t.TempDir(), "payload.txt")
	if err := os.WriteFile(src, content, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, engine := range []string{"adapt-v1", "adapt-v2"} {
		out, sender := realTransfer(t, src, engine)
		got, err := os.ReadFile(filepath.Join(out, "payload.txt"))
		if err != nil || string(got) != string(content) {
			t.Fatalf("%s: received file differs (err %v, %d bytes)", engine, err, len(got))
		}
		mix := sender.tm.client.AdaptCodecMix()
		if len(mix) == 0 {
			t.Errorf("%s: the Croc-Adapt engine did not run (no codec mix)", engine)
		}
	}
}

func TestRealTransferBundlesFolder(t *testing.T) {
	root := filepath.Join(t.TempDir(), "docs")
	for i := 0; i < 40; i++ {
		dir := filepath.Join(root, fmt.Sprintf("d%d", i%4))
		os.MkdirAll(dir, 0o755)
		body := strings.Repeat(fmt.Sprintf("file %d line\n", i), 400)
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("f%02d.txt", i)), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cwd, _ := os.Getwd()
	before, _ := filepath.Glob(filepath.Join(cwd, "*.crocbundle.zip"))
	out, _ := realTransfer(t, root, "adapt-v2-bundle")
	for i := 0; i < 40; i++ {
		rel := filepath.Join("docs", fmt.Sprintf("d%d", i%4), fmt.Sprintf("f%02d.txt", i))
		want, _ := os.ReadFile(filepath.Join(filepath.Dir(root), rel))
		got, err := os.ReadFile(filepath.Join(out, rel))
		if err != nil || string(got) != string(want) {
			t.Fatalf("%s differs after bundled transfer (err %v)", rel, err)
		}
	}
	after, _ := filepath.Glob(filepath.Join(cwd, "*.crocbundle.zip"))
	if len(after) != len(before) {
		t.Errorf("bundle archive left in the working directory: %v", after)
	}
}

// A peer that did not choose Croc-Adapt still receives the file intact.
func TestRealTransferEnginesMismatched(t *testing.T) {
	content := []byte(strings.Repeat("mismatched engines. ", 50000))
	src := filepath.Join(t.TempDir(), "payload.txt")
	if err := os.WriteFile(src, content, 0o644); err != nil {
		t.Fatal(err)
	}
	for _, c := range [][2]string{{"adapt-v2", ""}, {"", "adapt-v2"}, {"adapt-v2", "adapt-v1"}} {
		sender, sl := newTestApp()
		receiver, rl := newTestApp()
		sender.settings.CompressEngine, receiver.settings.CompressEngine = c[0], c[1]
		rl.onAccept = func() { receiver.RespondAccept(true) }
		code, err := sender.StartSend([]string{src})
		if err != nil {
			t.Fatal(err)
		}
		out := t.TempDir()
		if err := receiver.StartReceive(code, out); err != nil {
			t.Fatal(err)
		}
		waitDone(t, rl, "receive")
		waitDone(t, sl, "send")
		got, err := os.ReadFile(filepath.Join(out, "payload.txt"))
		if err != nil || string(got) != string(content) {
			t.Fatalf("sender %q receiver %q: file differs (err %v)", c[0], c[1], err)
		}
	}
}
