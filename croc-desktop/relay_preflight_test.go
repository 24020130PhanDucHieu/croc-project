package main

import (
	"net"
	"os"
	"strings"
	"testing"
	"time"
)

func TestLocalRelayDown(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	live := ln.Addr().String()
	dead := func() string { // a port that was just free
		l, _ := net.Listen("tcp", "127.0.0.1:0")
		a := l.Addr().String()
		_ = l.Close()
		return a
	}()
	_, deadPort, _ := net.SplitHostPort(dead)
	cases := []struct {
		addr string
		want bool
	}{
		{live, false},
		{dead, true},
		{"localhost:" + deadPort, true},
		{"[::1]:" + deadPort, true},
		{"croc.schollz.com:9009", false},
		{"100.107.116.19:9009", false},
		{"", false},
		{"  ", false},
	}
	for _, c := range cases {
		if got := localRelayDown(c.addr); got != c.want {
			t.Errorf("localRelayDown(%q) = %v, want %v", c.addr, got, c.want)
		}
	}
}

func TestStartFailsFastWhenLocalRelayDown(t *testing.T) {
	a, _ := newTestApp()
	a.settings.RelayAddress = "127.0.0.1:1"
	f := t.TempDir() + "/x.txt"
	if err := os.WriteFile(f, []byte("hi"), 0o644); err != nil {
		t.Fatal(err)
	}
	begin := time.Now()
	_, err := a.StartSend([]string{f})
	if err == nil || !strings.HasPrefix(err.Error(), errLocalRelayDown) {
		t.Fatalf("StartSend err = %v, want prefix %q", err, errLocalRelayDown)
	}
	if a.IsTransferRunning() {
		t.Fatal("transfer left running after preflight failure")
	}
	err = a.StartReceive("1234-abc-def-ghi", t.TempDir())
	if err == nil || !strings.HasPrefix(err.Error(), errLocalRelayDown) {
		t.Fatalf("StartReceive err = %v, want prefix %q", err, errLocalRelayDown)
	}
	if a.IsTransferRunning() {
		t.Fatal("transfer left running after preflight failure")
	}
	if d := time.Since(begin); d > 5*time.Second {
		t.Fatalf("took %v, want fail-fast", d)
	}
}
