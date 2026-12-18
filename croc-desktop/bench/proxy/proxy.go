// Package proxy is a TCP proxy that limits throughput on the wire. The limit
// applies to the bytes actually forwarded, so compression shortens a
// transfer through it (unlike croc's --throttleUpload, which counts raw bytes).
package proxy

import (
	"context"
	"io"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/time/rate"
)

const burst = 32 << 10

// Link models one network link: a shared per-direction rate limit and a wire
// byte counter. Several proxies (one per port) can share a Link so that the
// limit applies to the whole link, not to each port.
type Link struct {
	up, down *rate.Limiter // client->upstream, upstream->client
	// upBuf, downBuf, when set, are byte budgets for a queue in front of each
	// limiter (see NewBufferedLink); nil means no queue.
	upBuf, downBuf *budget
	wire           atomic.Int64
	// delay is the one-way latency added to every chunk (RTT = 2 x delay).
	delay atomic.Int64
}

// SetRate changes the limit of a link made with a positive rate, while it is in
// use (a link that started unlimited stays unlimited). bytesPerSec <= 0 is ignored.
func (l *Link) SetRate(bytesPerSec int64) {
	if bytesPerSec <= 0 || l.up == nil {
		return
	}
	l.up.SetLimit(rate.Limit(bytesPerSec))
	l.down.SetLimit(rate.Limit(bytesPerSec))
}

// SetDelay adds a one-way latency to each direction. Set it before the first
// connection opens: a pipe reads it once, when it starts. Links made by
// NewBufferedLink ignore it.
func (l *Link) SetDelay(oneWay time.Duration) {
	if oneWay < 0 {
		oneWay = 0
	}
	l.delay.Store(int64(oneWay))
}

// NewLink returns a link limited to bytesPerSec per direction (<= 0: unlimited).
func NewLink(bytesPerSec int64) *Link {
	l := &Link{}
	if bytesPerSec > 0 {
		l.up = rate.NewLimiter(rate.Limit(bytesPerSec), burst)
		l.down = rate.NewLimiter(rate.Limit(bytesPerSec), burst)
	}
	return l
}

// NewBufferedLink is NewLink with a relay-like queue in front of the rate limit:
// up to bufBytes per direction (shared by all connections on the link) are
// accepted from the sender at once and drained at the limited rate. A sender
// then sees writes that return instantly until the queue is full and block
// while it drains, as with a relay or a path with big socket buffers, which
// NewLink (it only buffers the OS socket buffers and one 32 KiB read) does not
// reproduce. bufBytes <= 0 behaves as NewLink.
func NewBufferedLink(bytesPerSec, bufBytes int64) *Link {
	l := NewLink(bytesPerSec)
	if bytesPerSec > 0 && bufBytes > 0 {
		l.upBuf, l.downBuf = newBudget(bufBytes), newBudget(bufBytes)
	}
	return l
}

// budget is a counting limit on queued bytes.
type budget struct {
	mu        sync.Mutex
	cond      *sync.Cond
	used, cap int64
	stopped   bool
}

func newBudget(capBytes int64) *budget {
	b := &budget{cap: capBytes}
	b.cond = sync.NewCond(&b.mu)
	return b
}

// acquire waits until n more bytes fit, or the budget is stopped (false).
func (b *budget) acquire(n int64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	for b.used > 0 && b.used+n > b.cap && !b.stopped {
		b.cond.Wait()
	}
	if b.stopped {
		return false
	}
	b.used += n
	return true
}

func (b *budget) release(n int64) {
	b.mu.Lock()
	b.used -= n
	b.mu.Unlock()
	b.cond.Broadcast()
}

func (b *budget) stop() {
	b.mu.Lock()
	b.stopped = true
	b.mu.Unlock()
	b.cond.Broadcast()
}

// WireBytes returns the total bytes forwarded over the link in both directions.
func (l *Link) WireBytes() int64 { return l.wire.Load() }

// Proxy forwards connections to upstream over a Link.
type Proxy struct {
	ln       net.Listener
	upstream string
	link     *Link
	wg       sync.WaitGroup
	ctx      context.Context
	cancel   context.CancelFunc
}

// New listens on listen and forwards to upstream over its own link limited to
// bytesPerSec per direction. bytesPerSec <= 0 means unlimited.
func New(listen, upstream string, bytesPerSec int64) (*Proxy, error) {
	return NewOnLink(listen, upstream, NewLink(bytesPerSec))
}

// NewOnLink is like New but shares an existing Link.
func NewOnLink(listen, upstream string, link *Link) (*Proxy, error) {
	ln, err := net.Listen("tcp", listen)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	p := &Proxy{ln: ln, upstream: upstream, link: link, ctx: ctx, cancel: cancel}
	p.wg.Add(1)
	go p.accept()
	return p, nil
}

// Addr returns the address the proxy listens on.
func (p *Proxy) Addr() string { return p.ln.Addr().String() }

// WireBytes returns the total bytes forwarded over this proxy's link.
func (p *Proxy) WireBytes() int64 { return p.link.WireBytes() }

// Close stops accepting and tears down open connections.
func (p *Proxy) Close() error {
	p.cancel()
	for _, b := range []*budget{p.link.upBuf, p.link.downBuf} {
		if b != nil {
			b.stop()
		}
	}
	err := p.ln.Close()
	p.wg.Wait()
	return err
}

func (p *Proxy) accept() {
	defer p.wg.Done()
	for {
		c, err := p.ln.Accept()
		if err != nil {
			return
		}
		p.wg.Add(1)
		go p.handle(c)
	}
}

func (p *Proxy) handle(client net.Conn) {
	defer p.wg.Done()
	defer client.Close()
	server, err := net.Dial("tcp", p.upstream)
	if err != nil {
		return
	}
	defer server.Close()
	go func() { <-p.ctx.Done(); client.Close(); server.Close() }()

	done := make(chan struct{}, 2)
	go func() { p.pipe(server, client, p.link.up, p.link.upBuf); closeWrite(server); done <- struct{}{} }()
	go func() { p.pipe(client, server, p.link.down, p.link.downBuf); closeWrite(client); done <- struct{}{} }()
	<-done
	<-done
}

func closeWrite(c net.Conn) {
	if tc, ok := c.(*net.TCPConn); ok {
		tc.CloseWrite()
	}
}

func (p *Proxy) pipe(dst io.Writer, src io.Reader, lim *rate.Limiter, bud *budget) {
	if bud != nil {
		p.pipeQueued(dst, src, lim, bud)
		return
	}
	if d := time.Duration(p.link.delay.Load()); d > 0 {
		p.pipeDelayed(dst, src, lim, d)
		return
	}
	buf := make([]byte, burst)
	for {
		n, err := src.Read(buf)
		if n > 0 {
			if lim != nil {
				if werr := lim.WaitN(p.ctx, n); werr != nil {
					return
				}
			}
			if _, werr := dst.Write(buf[:n]); werr != nil {
				return
			}
			p.link.wire.Add(int64(n))
		}
		if err != nil {
			return
		}
	}
}

// pipeDelayed forwards src to dst with a fixed latency: every chunk leaves no
// earlier than delay after it arrived, then passes the rate limit. Chunks are
// not delayed one after another, so throughput is unchanged.
func (p *Proxy) pipeDelayed(dst io.Writer, src io.Reader, lim *rate.Limiter, delay time.Duration) {
	type chunk struct {
		b  []byte
		at time.Time
	}
	ch := make(chan chunk, 4096)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for c := range ch {
			if wait := time.Until(c.at); wait > 0 {
				t := time.NewTimer(wait)
				select {
				case <-t.C:
				case <-p.ctx.Done():
					t.Stop()
					return
				}
			}
			if lim != nil {
				if err := lim.WaitN(p.ctx, len(c.b)); err != nil {
					return
				}
			}
			if _, err := dst.Write(c.b); err != nil {
				return
			}
			p.link.wire.Add(int64(len(c.b)))
		}
	}()
	buf := make([]byte, burst)
loop:
	for {
		n, err := src.Read(buf)
		if n > 0 {
			select {
			case ch <- chunk{append([]byte(nil), buf[:n]...), time.Now().Add(delay)}:
			case <-done:
				break loop
			case <-p.ctx.Done():
				break loop
			}
		}
		if err != nil {
			break
		}
	}
	close(ch)
	<-done
}

// pipeQueued forwards src to dst through a queue whose bytes count against bud:
// the reader keeps accepting data until the budget is spent, a writer drains the
// queue at the limiter's rate.
func (p *Proxy) pipeQueued(dst io.Writer, src io.Reader, lim *rate.Limiter, bud *budget) {
	var (
		mu     sync.Mutex
		cond   = sync.NewCond(&mu)
		q      [][]byte
		closed bool
	)
	done := make(chan struct{})
	go func() {
		defer close(done)
		for {
			mu.Lock()
			for len(q) == 0 && !closed {
				cond.Wait()
			}
			if len(q) == 0 {
				mu.Unlock()
				return
			}
			b := q[0]
			q = q[1:]
			mu.Unlock()
			err := lim.WaitN(p.ctx, len(b))
			if err == nil {
				_, err = dst.Write(b)
			}
			bud.release(int64(len(b)))
			if err != nil {
				// keep draining the budget so the reader cannot block on it
				mu.Lock()
				for _, r := range q {
					bud.release(int64(len(r)))
				}
				q, closed = nil, true
				mu.Unlock()
				return
			}
			p.link.wire.Add(int64(len(b)))
		}
	}()
	buf := make([]byte, burst)
	for {
		n, err := src.Read(buf)
		if n > 0 {
			if !bud.acquire(int64(n)) {
				break
			}
			b := append([]byte(nil), buf[:n]...)
			mu.Lock()
			if closed {
				mu.Unlock()
				bud.release(int64(n))
				break
			}
			q = append(q, b)
			mu.Unlock()
			cond.Signal()
		}
		if err != nil {
			break
		}
	}
	mu.Lock()
	closed = true
	mu.Unlock()
	cond.Broadcast()
	<-done
}
