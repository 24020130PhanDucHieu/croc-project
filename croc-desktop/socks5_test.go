package main

import (
	"context"
	"io"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// socks5Connect performs a SOCKS5 no-auth CONNECT handshake to host:port and
// returns the connection plus the reply code.
func socks5Connect(t *testing.T, proxy, host string, port uint16) (net.Conn, byte) {
	t.Helper()
	c, err := net.DialTimeout("tcp", proxy, 2*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	_ = c.SetDeadline(time.Now().Add(3 * time.Second))
	if _, err := c.Write([]byte{5, 1, 0}); err != nil {
		t.Fatal(err)
	}
	var m [2]byte
	if _, err := io.ReadFull(c, m[:]); err != nil || m[0] != 5 || m[1] != 0 {
		t.Fatalf("method reply %v err %v", m, err)
	}
	req := []byte{5, 1, 0}
	if ip := net.ParseIP(host); ip != nil && ip.To4() != nil {
		req = append(req, 1)
		req = append(req, ip.To4()...)
	} else if ip != nil {
		req = append(req, 4)
		req = append(req, ip.To16()...)
	} else {
		req = append(req, 3, byte(len(host)))
		req = append(req, host...)
	}
	req = append(req, byte(port>>8), byte(port))
	if _, err := c.Write(req); err != nil {
		t.Fatal(err)
	}
	var h [4]byte
	if _, err := io.ReadFull(c, h[:]); err != nil {
		t.Fatal(err)
	}
	// drain the bound address
	switch h[3] {
	case 1:
		_, _ = io.ReadFull(c, make([]byte, 4+2))
	case 4:
		_, _ = io.ReadFull(c, make([]byte, 16+2))
	case 3:
		var l [1]byte
		_, _ = io.ReadFull(c, l[:])
		_, _ = io.ReadFull(c, make([]byte, int(l[0])+2))
	}
	return c, h[1]
}

func TestIsTailnetAddr(t *testing.T) {
	yes := []string{"100.64.0.1", "100.127.255.255", "fd7a:115c:a1e0::1", "x.ts.net", "host.tail1234.ts.net"}
	no := []string{"100.128.0.1", "100.63.255.255", "192.168.1.1", "example.com", "ts.net.evil.com", "8.8.8.8", ""}
	for _, h := range yes {
		if !isTailnetAddr(h) {
			t.Errorf("%q should be a tailnet address", h)
		}
	}
	for _, h := range no {
		if isTailnetAddr(h) {
			t.Errorf("%q should not be a tailnet address", h)
		}
	}
}

func TestSocks5ConnectRelaysBytes(t *testing.T) {
	var gotAddr atomic.Value
	dial := func(ctx context.Context, network, addr string) (net.Conn, error) {
		gotAddr.Store(addr)
		a, b := net.Pipe()
		go func() { // echo server behind the pipe
			defer b.Close()
			_, _ = io.Copy(b, b)
		}()
		return a, nil
	}
	addr, stop, err := startSocks5(dial)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()

	c, code := socks5Connect(t, addr, "100.64.0.5", 9009)
	defer c.Close()
	if code != 0 {
		t.Fatalf("reply code %d", code)
	}
	if got, _ := gotAddr.Load().(string); got != "100.64.0.5:9009" {
		t.Fatalf("dialed %q", got)
	}
	if _, err := c.Write([]byte("hello tailnet")); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, len("hello tailnet"))
	if _, err := io.ReadFull(c, buf); err != nil || string(buf) != "hello tailnet" {
		t.Fatalf("echo %q err %v", buf, err)
	}
}

func TestSocks5RejectsNonTailnet(t *testing.T) {
	var called atomic.Bool
	dial := func(ctx context.Context, network, addr string) (net.Conn, error) {
		called.Store(true)
		return nil, io.EOF
	}
	addr, stop, err := startSocks5(dial)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	c, code := socks5Connect(t, addr, "8.8.8.8", 53)
	defer c.Close()
	if code == 0 {
		t.Fatal("non-tailnet destination must be refused")
	}
	if called.Load() {
		t.Fatal("dialer must not be called for a refused destination")
	}
}

func TestSocks5LoopbackOnly(t *testing.T) {
	addr, stop, err := startSocks5(func(context.Context, string, string) (net.Conn, error) { return nil, io.EOF })
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	if !strings.HasPrefix(addr, "127.0.0.1:") {
		t.Fatalf("proxy must bind loopback, got %q", addr)
	}
}

func TestSocks5DialFailureReplies(t *testing.T) {
	addr, stop, err := startSocks5(func(context.Context, string, string) (net.Conn, error) { return nil, io.ErrUnexpectedEOF })
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	c, code := socks5Connect(t, addr, "100.64.0.9", 9009)
	defer c.Close()
	if code == 0 {
		t.Fatal("a failed dial must yield a non-zero reply")
	}
}

func TestSocks5StopClosesConnections(t *testing.T) {
	dial := func(ctx context.Context, network, addr string) (net.Conn, error) {
		a, b := net.Pipe()
		go func() { _, _ = io.Copy(io.Discard, b) }()
		return a, nil
	}
	addr, stop, err := startSocks5(dial)
	if err != nil {
		t.Fatal(err)
	}
	c, code := socks5Connect(t, addr, "100.64.0.5", 9009)
	defer c.Close()
	if code != 0 {
		t.Fatalf("reply code %d", code)
	}
	stop()
	_ = c.SetReadDeadline(time.Now().Add(2 * time.Second))
	if _, err := c.Read(make([]byte, 1)); err == nil {
		t.Fatal("stop must close open proxied connections")
	}
	if _, err := net.DialTimeout("tcp", addr, 300*time.Millisecond); err == nil {
		t.Fatal("listener must be closed after stop")
	}
	stop() // idempotent
}

func TestSocks5SlowDialOutlivesHandshakeTimeout(t *testing.T) {
	old := socks5HandshakeTimeout
	socks5HandshakeTimeout = 150 * time.Millisecond
	t.Cleanup(func() { socks5HandshakeTimeout = old })
	dial := func(ctx context.Context, network, addr string) (net.Conn, error) {
		time.Sleep(400 * time.Millisecond) // a cold DERP path can take seconds
		a, b := net.Pipe()
		go func() { defer b.Close(); _, _ = io.Copy(b, b) }()
		return a, nil
	}
	addr, stop, err := startSocks5(dial)
	if err != nil {
		t.Fatal(err)
	}
	defer stop()
	c, code := socks5Connect(t, addr, "100.64.0.5", 9009)
	defer c.Close()
	if code != 0 {
		t.Fatalf("reply code %d", code)
	}
	if _, err := c.Write([]byte("late")); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 4)
	if _, err := io.ReadFull(c, buf); err != nil || string(buf) != "late" {
		t.Fatalf("echo %q err %v", buf, err)
	}
}
