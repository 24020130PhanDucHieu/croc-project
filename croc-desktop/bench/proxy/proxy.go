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

	"golang.org/x/time/rate"
)

const burst = 32 << 10

// Link models one network link: a shared per-direction rate limit and a wire
// byte counter. Several proxies (one per port) can share a Link so that the
// limit applies to the whole link, not to each port.
type Link struct {
	up, down *rate.Limiter // client->upstream, upstream->client
	wire     atomic.Int64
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
	go func() { p.pipe(server, client, p.link.up); closeWrite(server); done <- struct{}{} }()
	go func() { p.pipe(client, server, p.link.down); closeWrite(client); done <- struct{}{} }()
	<-done
	<-done
}

func closeWrite(c net.Conn) {
	if tc, ok := c.(*net.TCPConn); ok {
		tc.CloseWrite()
	}
}

func (p *Proxy) pipe(dst io.Writer, src io.Reader, lim *rate.Limiter) {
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
