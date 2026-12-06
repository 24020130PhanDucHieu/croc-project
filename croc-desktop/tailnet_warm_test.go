package main

import (
	"context"
	"errors"
	"net"
	"sync"
	"testing"
	"time"
)

// scriptedNode is a tailnet node whose dials follow a script.
type scriptedNode struct {
	*fakeNode
	mu    sync.Mutex
	calls int
	dial  func(ctx context.Context, call int) (net.Conn, error)
}

func (s *scriptedNode) Dial(ctx context.Context, network, addr string) (net.Conn, error) {
	s.mu.Lock()
	s.calls++
	n := s.calls
	s.mu.Unlock()
	return s.dial(ctx, n)
}

func (s *scriptedNode) dialCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.calls
}

func warmManager(t *testing.T, n tailnetNode) *tailnetManager {
	t.Helper()
	m := newTailnetManager(t.TempDir(), func(dir, hostname, authKey string) tailnetNode { return n }, nil)
	t.Cleanup(m.disconnect)
	if err := m.connect(testAuthKey, "warm"); err != nil {
		t.Fatal(err)
	}
	return m
}

func shortWarmAttempt(t *testing.T, d time.Duration) {
	t.Helper()
	old := warmAttempt
	warmAttempt = d
	t.Cleanup(func() { warmAttempt = old })
}

func TestWarmSucceedsAfterColdDials(t *testing.T) {
	shortWarmAttempt(t, 50*time.Millisecond)
	n := &scriptedNode{fakeNode: newFakeNode()}
	n.dial = func(ctx context.Context, call int) (net.Conn, error) {
		if call < 3 {
			<-ctx.Done() // a cold path: the attempt runs out its time
			return nil, ctx.Err()
		}
		a, b := net.Pipe()
		go func() { _, _ = b.Read(make([]byte, 1)); b.Close() }()
		return a, nil
	}
	m := warmManager(t, n)
	if err := m.warm(context.Background(), "100.64.0.9:9009", 5*time.Second); err != nil {
		t.Fatalf("warm: %v", err)
	}
	if got := n.dialCount(); got != 3 {
		t.Fatalf("dials = %d, want 3", got)
	}
}

func TestWarmGivesUpAtBudget(t *testing.T) {
	shortWarmAttempt(t, 30*time.Millisecond)
	n := &scriptedNode{fakeNode: newFakeNode()}
	n.dial = func(ctx context.Context, call int) (net.Conn, error) { <-ctx.Done(); return nil, ctx.Err() }
	m := warmManager(t, n)
	begin := time.Now()
	if err := m.warm(context.Background(), "100.64.0.9:9009", 200*time.Millisecond); err == nil {
		t.Fatal("warm succeeded against a node that never answers")
	}
	if d := time.Since(begin); d > 2*time.Second {
		t.Fatalf("warm overran its budget: %v", d)
	}
}

func TestWarmHonoursCancel(t *testing.T) {
	n := &scriptedNode{fakeNode: newFakeNode()}
	n.dial = func(ctx context.Context, call int) (net.Conn, error) { <-ctx.Done(); return nil, ctx.Err() }
	m := warmManager(t, n)
	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(100 * time.Millisecond); cancel() }()
	begin := time.Now()
	err := m.warm(ctx, "100.64.0.9:9009", time.Minute)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if d := time.Since(begin); d > 2*time.Second {
		t.Fatalf("cancel took %v", d)
	}
}

func TestReceiveEmitsWarmingForTailnetRelay(t *testing.T) {
	a, l := newTestAppDefault()
	n := hangingNode{newFakeNode()}
	a.tn = newTailnetManager(t.TempDir(), func(dir, hostname, authKey string) tailnetNode { return n }, nil)
	t.Cleanup(func() { a.tn.disconnect() })
	if err := a.TailnetConnect(testAuthKey, "x"); err != nil {
		t.Fatal(err)
	}
	a.settingsMu.Lock()
	a.settings.RelayAddress = "100.64.0.9:9009"
	a.settings.RelayAddress6 = ""
	a.settingsMu.Unlock()
	if err := a.StartReceive("1234-warming-tailnet-code", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	deadline := time.After(5 * time.Second)
	for seen := false; !seen; {
		select {
		case s := <-l.states:
			seen = s == "tailnet-warming"
		case <-deadline:
			t.Fatal("no tailnet-warming state before connecting")
		}
	}
	begin := time.Now()
	a.CancelTransfer()
	waitState(t, l, "cancelled")
	if d := time.Since(begin); d > 3*time.Second {
		t.Fatalf("cancel during warm-up took %v", d)
	}
	// a cancelled warm-up must not go on to start the transfer
	quiet := time.After(2 * time.Second)
	for {
		select {
		case s := <-l.states:
			t.Fatalf("state %q after cancelled", s)
		case e := <-l.errs:
			t.Fatalf("error %q after cancelled", e)
		case <-quiet:
			if a.IsTransferRunning() {
				t.Fatal("transfer still running after a cancelled warm-up")
			}
			return
		}
	}
}

func TestWarmStopsAtOnceWhenTheRelayRefuses(t *testing.T) {
	n := &scriptedNode{fakeNode: newFakeNode()}
	n.dial = func(ctx context.Context, call int) (net.Conn, error) {
		return nil, errors.New("dial tcp 100.64.0.9:9009: connect: connection refused")
	}
	m := warmManager(t, n)
	begin := time.Now()
	if err := m.warm(context.Background(), "100.64.0.9:9009", 30*time.Second); err == nil {
		t.Fatal("warm succeeded against a refusing relay")
	}
	if d := time.Since(begin); d > 2*time.Second {
		t.Fatalf("a refusing relay held the warm-up for %v", d)
	}
}
