package proxy

import (
	"io"
	"net"
	"testing"
	"time"
)

// startSink accepts one connection, drains it, and reports the byte count.
func startSink(t *testing.T) (addr string, got chan int64) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	got = make(chan int64, 1)
	go func() {
		c, err := ln.Accept()
		if err != nil {
			got <- -1
			return
		}
		defer c.Close()
		n, _ := io.Copy(io.Discard, c)
		got <- n
	}()
	return ln.Addr().String(), got
}

func TestProxyLimitsWireRate(t *testing.T) {
	const total = 4 << 20
	upstream, got := startSink(t)
	p, err := New("127.0.0.1:0", upstream, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	c, err := net.Dial("tcp", p.Addr())
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	buf := make([]byte, 64<<10)
	for sent := 0; sent < total; sent += len(buf) {
		if _, err := c.Write(buf); err != nil {
			t.Fatal(err)
		}
	}
	c.Close()
	n := <-got
	elapsed := time.Since(start)

	if n != total {
		t.Fatalf("sink got %d bytes, want %d", n, total)
	}
	if elapsed < 3200*time.Millisecond || elapsed > 5*time.Second {
		t.Fatalf("elapsed %v, want 3.2s..5s for 4 MiB at 1 MiB/s", elapsed)
	}
	wb := p.WireBytes()
	if wb < total*99/100 || wb > total*101/100 {
		t.Fatalf("WireBytes %d, want within 1%% of %d", wb, total)
	}
}

// A buffered link absorbs writes like a relay with a big socket buffer: the
// client's writes return long before the bytes have crossed the limit, yet the
// bytes still leave at the limited rate and arrive intact.
func TestBufferedLinkAbsorbsWritesButKeepsRate(t *testing.T) {
	const total = 4 << 20
	upstream, got := startSink(t)
	p, err := NewOnLink("127.0.0.1:0", upstream, NewBufferedLink(1<<20, 2<<20))
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()

	c, err := net.Dial("tcp", p.Addr())
	if err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	buf := make([]byte, 64<<10)
	for sent := 0; sent < total; sent += len(buf) {
		if _, err := c.Write(buf); err != nil {
			t.Fatal(err)
		}
	}
	writes := time.Since(start)
	c.Close()
	n := <-got
	elapsed := time.Since(start)

	if n != total {
		t.Fatalf("sink got %d bytes, want %d", n, total)
	}
	if writes > 2600*time.Millisecond {
		t.Fatalf("writes took %v, want < 2.6s: a 2 MiB buffer must absorb part of 4 MiB at 1 MiB/s", writes)
	}
	if elapsed < 3200*time.Millisecond || elapsed > 5*time.Second {
		t.Fatalf("elapsed %v, want 3.2s..5s for 4 MiB at 1 MiB/s", elapsed)
	}
	t.Logf("writes returned after %v, last byte after %v", writes, elapsed)
}
