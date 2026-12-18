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

// echoServer returns an address that echoes whatever it receives.
func echoServer(t *testing.T) string {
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
			go func() { defer c.Close(); io.Copy(c, c) }()
		}
	}()
	return ln.Addr().String()
}

func TestLinkDelayAddsRoundTripLatency(t *testing.T) {
	link := NewLink(0)
	link.SetDelay(40 * time.Millisecond) // RTT 80 ms
	p, err := NewOnLink("127.0.0.1:0", echoServer(t), link)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	c, err := net.Dial("tcp", p.Addr())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	buf := make([]byte, 1)
	for i := 0; i < 3; i++ {
		start := time.Now()
		if _, err := c.Write([]byte{byte(i)}); err != nil {
			t.Fatal(err)
		}
		if _, err := io.ReadFull(c, buf); err != nil {
			t.Fatal(err)
		}
		rtt := time.Since(start)
		if rtt < 75*time.Millisecond || rtt > 200*time.Millisecond {
			t.Fatalf("round trip %v, want about 80 ms", rtt)
		}
	}
}

func TestLinkDelayKeepsThroughput(t *testing.T) {
	const rateBytes = 2 << 20 // 2 MB/s
	link := NewLink(rateBytes)
	link.SetDelay(50 * time.Millisecond)
	p, err := NewOnLink("127.0.0.1:0", echoServer(t), link)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	c, err := net.Dial("tcp", p.Addr())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	payload := make([]byte, 1<<20)
	go func() { c.Write(payload) }()
	start := time.Now()
	if _, err := io.ReadFull(c, make([]byte, len(payload))); err != nil {
		t.Fatal(err)
	}
	// 1 MB at 2 MB/s each way is ~0.5 s of pacing plus ~0.1 s of latency; a
	// per-chunk stop-and-wait delay would take many seconds.
	if d := time.Since(start); d > 2500*time.Millisecond {
		t.Fatalf("1 MB took %v through a delayed link", d)
	}
}

func TestLinkSetRateChangesSpeedWhileRunning(t *testing.T) {
	link := NewLink(1 << 20)
	p, err := NewOnLink("127.0.0.1:0", echoServer(t), link)
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	c, err := net.Dial("tcp", p.Addr())
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	send := func(n int) time.Duration {
		go func() { c.Write(make([]byte, n)) }()
		start := time.Now()
		if _, err := io.ReadFull(c, make([]byte, n)); err != nil {
			t.Fatal(err)
		}
		return time.Since(start)
	}
	slow := send(512 << 10)
	link.SetRate(16 << 20)
	fast := send(512 << 10)
	if fast*3 > slow {
		t.Fatalf("raising the rate did not speed it up: slow %v, fast %v", slow, fast)
	}
}
