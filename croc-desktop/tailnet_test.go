package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

const testAuthKey = "tskey-auth-SECRETSECRET1234-ZZZZZZZZZZ"

// fakeNode is a tailnetNode that never touches the network.
type fakeNode struct {
	mu        sync.Mutex
	upErr     error
	ips       []string
	closed    int
	listeners map[string]*chanListener
	dialed    []string
}

func newFakeNode() *fakeNode {
	return &fakeNode{ips: []string{"100.64.0.5"}, listeners: map[string]*chanListener{}}
}

func (f *fakeNode) Up(ctx context.Context) error { return f.upErr }
func (f *fakeNode) IPs() []string                { return f.ips }
func (f *fakeNode) Close() error {
	f.mu.Lock()
	f.closed++
	f.mu.Unlock()
	return nil
}
func (f *fakeNode) Dial(ctx context.Context, network, addr string) (net.Conn, error) {
	f.mu.Lock()
	f.dialed = append(f.dialed, addr)
	f.mu.Unlock()
	a, b := net.Pipe()
	go func() { defer b.Close(); _, _ = io.Copy(b, b) }()
	return a, nil
}
func (f *fakeNode) Listen(network, addr string) (net.Listener, error) {
	l := &chanListener{ch: make(chan net.Conn, 4), done: make(chan struct{})}
	f.mu.Lock()
	f.listeners[addr] = l
	f.mu.Unlock()
	return l, nil
}
func (f *fakeNode) listener(addr string) *chanListener {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.listeners[addr]
}

type chanListener struct {
	ch   chan net.Conn
	done chan struct{}
	once sync.Once
}

func (l *chanListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.ch:
		return c, nil
	case <-l.done:
		return nil, net.ErrClosed
	}
}
func (l *chanListener) Close() error   { l.once.Do(func() { close(l.done) }); return nil }
func (l *chanListener) Addr() net.Addr { return &net.TCPAddr{IP: net.IPv4(100, 64, 0, 5), Port: 9009} }

type captureLog struct {
	mu    sync.Mutex
	lines []string
}

func (c *captureLog) logf(level, format string, args ...interface{}) {
	c.mu.Lock()
	c.lines = append(c.lines, level+" "+fmt.Sprintf(format, args...))
	c.mu.Unlock()
}
func (c *captureLog) all() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return strings.Join(c.lines, "\n")
}

func newTestManager(t *testing.T, n *fakeNode) (*tailnetManager, *captureLog, *string) {
	t.Helper()
	cl := &captureLog{}
	var gotKey string
	m := newTailnetManager(t.TempDir(), func(dir, hostname, authKey string) tailnetNode {
		gotKey = authKey
		return n
	}, cl.logf)
	return m, cl, &gotKey
}

func TestConnectGoesOnline(t *testing.T) {
	n := newFakeNode()
	m, _, gotKey := newTestManager(t, n)
	if st := m.state(); st.State != "off" {
		t.Fatalf("initial state %q", st.State)
	}
	if err := m.connect(testAuthKey, "may-a"); err != nil {
		t.Fatal(err)
	}
	st := m.state()
	if st.State != "online" || st.IP != "100.64.0.5" || st.Hostname != "may-a" {
		t.Fatalf("state %+v", st)
	}
	if *gotKey != testAuthKey {
		t.Fatal("the node must receive the auth key to join")
	}
	if m.socksAddr() == "" {
		t.Fatal("online tailnet must expose the local socks5 proxy")
	}
	m.disconnect()
}

func TestConnectErrorIsReadableAndHidesKey(t *testing.T) {
	n := newFakeNode()
	n.upErr = errors.New("backend error: invalid key " + testAuthKey + " expired")
	m, cl, _ := newTestManager(t, n)
	err := m.connect(testAuthKey, "")
	if err == nil {
		t.Fatal("expected an error")
	}
	st := m.state()
	if st.State != "error" || st.Error == "" {
		t.Fatalf("state %+v", st)
	}
	for _, s := range []string{err.Error(), st.Error, cl.all()} {
		if strings.Contains(s, testAuthKey) || strings.Contains(s, "SECRETSECRET") {
			t.Fatalf("auth key leaked in %q", s)
		}
	}
	if !strings.Contains(st.Error, "auth key") {
		t.Fatalf("expected a readable key message, got %q", st.Error)
	}
	if m.socksAddr() != "" {
		t.Fatal("failed connect must not leave a proxy running")
	}
}

func TestConnectTimeoutIsReadable(t *testing.T) {
	n := newFakeNode()
	n.upErr = context.DeadlineExceeded
	m, _, _ := newTestManager(t, n)
	_ = m.connect(testAuthKey, "")
	if st := m.state(); st.State != "error" || !strings.Contains(st.Error, "thời gian") {
		t.Fatalf("state %+v", st)
	}
}

func TestStateNeverHoldsAuthKey(t *testing.T) {
	n := newFakeNode()
	m, cl, _ := newTestManager(t, n)
	_ = m.connect(testAuthKey, "may-a")
	st := m.state()
	blob := st.State + st.IP + st.Hostname + st.Error + cl.all()
	if strings.Contains(blob, "SECRETSECRET") {
		t.Fatal("state or logs hold the auth key")
	}
	m.disconnect()
}

func TestRouteForOnlyTailnetTargets(t *testing.T) {
	n := newFakeNode()
	m, _, _ := newTestManager(t, n)
	if m.routeFor("100.64.0.9:9009") != "" {
		t.Fatal("offline tailnet must not route")
	}
	if err := m.connect(testAuthKey, "x"); err != nil {
		t.Fatal(err)
	}
	defer m.disconnect()
	if m.routeFor("100.64.0.9:9009") == "" {
		t.Fatal("tailnet relay must be routed through the proxy")
	}
	if m.routeFor("box.tail1234.ts.net:9009") == "" {
		t.Fatal("MagicDNS relay must be routed")
	}
	if m.routeFor("croc.schollz.com:9009") != "" {
		t.Fatal("public relay must not be routed")
	}
	if m.routeFor("100.64.0.9") == "" {
		t.Fatal("host without port must still be recognised")
	}
}

func TestForwardRelayProxiesBytes(t *testing.T) {
	// a local "relay" that echoes
	local, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer local.Close()
	go func() {
		for {
			c, err := local.Accept()
			if err != nil {
				return
			}
			go func() { defer c.Close(); _, _ = io.Copy(c, c) }()
		}
	}()
	_, port, _ := net.SplitHostPort(local.Addr().String())

	n := newFakeNode()
	m, _, _ := newTestManager(t, n)
	if err := m.connect(testAuthKey, "x"); err != nil {
		t.Fatal(err)
	}
	defer m.disconnect()
	stop, err := m.forwardRelay([]string{port})
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	l := n.listener(":" + port)
	if l == nil {
		t.Fatal("forwarder must listen on the tailnet port")
	}
	a, b := net.Pipe()
	l.ch <- a
	_ = b.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := b.Write([]byte("ping")); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 4)
	if _, err := io.ReadFull(b, buf); err != nil || string(buf) != "ping" {
		t.Fatalf("got %q err %v", buf, err)
	}
	stop()
	stop() // idempotent
}

func TestForwardRelayNeedsOnline(t *testing.T) {
	m, _, _ := newTestManager(t, newFakeNode())
	if _, err := m.forwardRelay([]string{"9009"}); err == nil {
		t.Fatal("forwarding while offline must fail")
	}
}

func TestDisconnectIsIdempotentAndStopsEverything(t *testing.T) {
	n := newFakeNode()
	m, _, _ := newTestManager(t, n)
	if err := m.connect(testAuthKey, "x"); err != nil {
		t.Fatal(err)
	}
	addr := m.socksAddr()
	stop, err := m.forwardRelay([]string{"9009"})
	if err != nil {
		t.Fatal(err)
	}
	_ = stop
	m.disconnect()
	m.disconnect()
	if m.state().State != "off" {
		t.Fatalf("state %+v", m.state())
	}
	if _, err := net.DialTimeout("tcp", addr, 300*time.Millisecond); err == nil {
		t.Fatal("socks5 listener must be closed after disconnect")
	}
	if n.closed != 1 {
		t.Fatalf("node closed %d times, want 1", n.closed)
	}
	select {
	case <-n.listener(":9009").done:
	default:
		t.Fatal("forwarder listener must be closed after disconnect")
	}
}

func TestConnectWhileOnlineIsRejected(t *testing.T) {
	m, _, _ := newTestManager(t, newFakeNode())
	if err := m.connect(testAuthKey, "x"); err != nil {
		t.Fatal(err)
	}
	defer m.disconnect()
	if err := m.connect(testAuthKey, "x"); err == nil {
		t.Fatal("second connect while online must be rejected")
	}
}

func TestReconnectFromSavedDirNeedsNoKey(t *testing.T) {
	n := newFakeNode()
	dir := t.TempDir()
	var gotKey = "unset"
	m := newTailnetManager(dir, func(d, h, k string) tailnetNode { gotKey = k; return n }, func(string, string, ...interface{}) {})
	if m.reconnectIfSaved() {
		t.Fatal("nothing saved: must not reconnect")
	}
	if err := os.WriteFile(filepath.Join(dir, "tailscaled.state"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if !m.reconnectIfSaved() {
		t.Fatal("saved state: must reconnect")
	}
	deadline := time.Now().Add(3 * time.Second)
	for m.state().State != "online" && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if m.state().State != "online" {
		t.Fatalf("state %+v", m.state())
	}
	if gotKey != "" {
		t.Fatalf("reconnect must not need a key, got %q", gotKey)
	}
	m.disconnect()
}

func TestOnOnlineRunsAfterEveryJoin(t *testing.T) {
	m, _, _ := newTestManager(t, newFakeNode())
	var n int
	m.onOnline = func() { n++ }
	if err := m.connect(testAuthKey, "x"); err != nil {
		t.Fatal(err)
	}
	if n != 1 {
		t.Fatalf("onOnline ran %d times", n)
	}
	m.disconnect()
}

func TestOnOnlineRunsAfterBackgroundReconnect(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "tailscaled.state"), []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{}, 1)
	m := newTailnetManager(dir, func(d, h, k string) tailnetNode { return newFakeNode() }, nil)
	m.onOnline = func() { done <- struct{}{} }
	if !m.reconnectIfSaved() {
		t.Fatal("expected a reconnect")
	}
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("a background rejoin must trigger onOnline so a running relay gets shared")
	}
	m.disconnect()
}

func TestConnectWithoutKeyOrSavedIdentityFailsFast(t *testing.T) {
	n := newFakeNode()
	m, _, _ := newTestManager(t, n)
	start := time.Now()
	err := m.connect("", "x")
	if err == nil || time.Since(start) > time.Second {
		t.Fatalf("must fail at once, err=%v after %v", err, time.Since(start))
	}
	if st := m.state(); st.State != "error" || !strings.Contains(st.Error, "auth key") {
		t.Fatalf("state %+v", st)
	}
}

func TestTsnetLoggerRedactsKeyAndForwards(t *testing.T) {
	cl := &captureLog{}
	lf := tsnetLogger(cl.logf, testAuthKey)
	lf("register with key %s done", testAuthKey)
	lf("also tskey-auth-OTHERKEY999-abc seen")
	all := cl.all()
	if strings.Contains(all, "SECRETSECRET") || strings.Contains(all, "OTHERKEY999") {
		t.Fatalf("key leaked into diagnostics: %q", all)
	}
	if !strings.Contains(all, "register with key") || !strings.HasPrefix(all, "debug ") {
		t.Fatalf("diagnostics must be forwarded at debug level: %q", all)
	}
}
