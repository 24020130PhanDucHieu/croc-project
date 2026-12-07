package main

import (
	"os"
	"path/filepath"
	"testing"
)

// TestLiveRelayRepeatedTransfers sends the same folder twice into one receive
// folder through a real relay. Opt-in: set CROC_LIVE_RELAY (host:port) and
// CROC_LIVE_PASS, and CROC_LIVE_SRC to a folder.
func TestLiveRelayRepeatedTransfers(t *testing.T) {
	relay, pass, src := os.Getenv("CROC_LIVE_RELAY"), os.Getenv("CROC_LIVE_PASS"), os.Getenv("CROC_LIVE_SRC")
	if relay == "" || src == "" {
		t.Skip("set CROC_LIVE_RELAY, CROC_LIVE_PASS and CROC_LIVE_SRC to run")
	}
	outDir := t.TempDir()
	for round := 1; round <= 3; round++ {
		sender, senderLog := newTestApp()
		receiver, receiverLog := newTestApp()
		for _, a := range []*App{sender, receiver} {
			a.settings.RelayAddress, a.settings.RelayPassword = relay, pass
			a.settings.DisableLocal = os.Getenv("CROC_LIVE_LOCAL") == ""
			a.settings.Overwrite = true
			a.settings.ForceResend = true
		}
		receiverLog.onAccept = func() { receiver.RespondAccept(true) }
		code, err := sender.StartSend([]string{src})
		if err != nil {
			t.Fatalf("round %d StartSend: %v", round, err)
		}
		if err := receiver.StartReceive(code, outDir); err != nil {
			t.Fatalf("round %d StartReceive: %v", round, err)
		}
		p := waitDone(t, receiverLog, "receive")
		waitDone(t, senderLog, "send")
		t.Logf("round %d ok: %d files", round, len(p.Files))
	}
	if _, err := os.Stat(filepath.Join(outDir, filepath.Base(src))); err != nil {
		t.Fatalf("folder missing: %v", err)
	}
}
