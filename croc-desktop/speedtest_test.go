package main

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestSpeedTestMeasuresLocalRelay(t *testing.T) {
	a, _ := newTestApp()
	res, err := a.RunSpeedTest()
	if err != nil {
		t.Fatal(err)
	}
	if len(res.RttMs) != speedTestPings || res.RttMedianMs <= 0 {
		t.Fatalf("rtt = %+v", res.RttMs)
	}
	if res.Mbps <= 0 || res.Bytes != speedTestBytes || res.DurationMs <= 0 {
		t.Fatalf("result = %+v", res)
	}
	if a.IsTransferRunning() {
		t.Fatal("transfer slot not freed")
	}
}

func TestSpeedTestRefusedWhileTransferring(t *testing.T) {
	a, _ := newTestApp()
	if _, err := a.tm.tryStart(true); err != nil {
		t.Fatal(err)
	}
	defer a.tm.reset()
	if _, err := a.RunSpeedTest(); err == nil || !strings.Contains(err.Error(), "in progress") {
		t.Fatalf("want in-progress refusal, got %v", err)
	}
}

func TestSpeedTestRelayDown(t *testing.T) {
	a, _ := newTestApp()
	a.settingsMu.Lock()
	a.settings.RelayAddress = "127.0.0.1:1"
	a.settingsMu.Unlock()
	start := time.Now()
	_, err := a.RunSpeedTest()
	if err == nil || !strings.Contains(err.Error(), "cannot reach relay") {
		t.Fatalf("want unreachable error, got %v", err)
	}
	if time.Since(start) > speedTestTimeout {
		t.Fatal("took too long")
	}
	if a.IsTransferRunning() {
		t.Fatal("transfer slot not freed")
	}
}

func TestOpenFolderRejectsMissingPath(t *testing.T) {
	a, _ := newTestApp()
	if err := a.OpenFolder(t.TempDir() + `/no such folder`); err == nil {
		t.Fatal("missing folder accepted")
	}
	f := t.TempDir() + "/a.txt"
	if err := os.WriteFile(f, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := a.OpenFolder(f); err == nil {
		t.Fatal("file accepted as folder")
	}
}
