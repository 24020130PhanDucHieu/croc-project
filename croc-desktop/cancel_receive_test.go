package main

import (
	"context"
	"net"
	"testing"
	"time"
)

// blackholeRelay accepts TCP connections and never answers, like a relay
// reachable over a cold tailnet path that has not started responding yet.
func blackholeRelay(t *testing.T) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			t.Cleanup(func() { c.Close() })
		}
	}()
	return ln.Addr().String()
}

// assertCancelledForGood cancels a receive that is stuck "connecting" and
// requires a clean end: "cancelled" promptly, no error, and no later
// "connecting" (the UI must not fall back into a connecting spinner).
func assertCancelledForGood(t *testing.T, a *App, l *eventLog) {
	t.Helper()
	time.Sleep(2 * time.Second) // settle into "connecting"
	a.CancelTransfer()

	var seq []string
	deadline := time.After(10 * time.Second)
wait:
	for {
		select {
		case s := <-l.states:
			seq = append(seq, s)
			if s == "cancelled" {
				break wait
			}
		case e := <-l.errs:
			t.Fatalf("cancel was reported as an error: %q (states so far %v)", e, seq)
		case <-deadline:
			t.Fatalf("no \"cancelled\" within 10s of Cancel; states %v", seq)
		}
	}
	// nothing may happen afterwards: a zombie client would re-announce "connecting"
	quiet := time.After(4 * time.Second)
	for {
		select {
		case s := <-l.states:
			t.Errorf("state %q after cancelled", s)
		case e := <-l.errs:
			t.Errorf("error %q after cancelled", e)
		case <-quiet:
			return
		}
	}
}

func TestCancelReceiveWhileConnectingBlackholeRelay(t *testing.T) {
	a, l := newTestAppDefault()
	a.settings.RelayAddress = blackholeRelay(t)
	a.settings.RelayAddress6 = ""
	if err := a.StartReceive("1234-cancel-blackhole-code", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	assertCancelledForGood(t, a, l)
}

func TestCancelReceiveWhileConnectingNoSender(t *testing.T) {
	a, l := newTestAppDefault()
	if err := a.StartReceive("1234-cancel-no-sender-code", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	assertCancelledForGood(t, a, l)
}

// hangingNode is a tailnet whose connections never finish dialling until the
// caller gives up: a cold path that has not been punched through yet.
type hangingNode struct{ *fakeNode }

func (h hangingNode) Dial(ctx context.Context, network, addr string) (net.Conn, error) {
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestCancelReceiveWhileTailnetDialHangs(t *testing.T) {
	a, l := newTestAppDefault()
	n := hangingNode{newFakeNode()}
	a.tn = newTailnetManager(t.TempDir(), func(dir, hostname, authKey string) tailnetNode { return n },
		func(level, format string, args ...interface{}) { a.lm.log(level, "tailnet", format, args...) })
	t.Cleanup(func() { a.tn.disconnect() })
	if err := a.TailnetConnect(testAuthKey, "x"); err != nil {
		t.Fatal(err)
	}
	a.settingsMu.Lock()
	a.settings.RelayAddress = "100.64.0.9:9009"
	a.settings.RelayAddress6 = ""
	a.settingsMu.Unlock()
	if err := a.StartReceive("1234-cancel-tailnet-code", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	assertCancelledForGood(t, a, l)
}
