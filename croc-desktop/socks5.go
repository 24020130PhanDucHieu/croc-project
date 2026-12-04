package main

import (
	"context"
	"io"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"
)

// dialFunc opens an outbound connection; the tailnet node provides one that
// goes through the tailnet instead of the host network.
type dialFunc func(ctx context.Context, network, addr string) (net.Conn, error)

var (
	tailnetV4 = netip.MustParsePrefix("100.64.0.0/10")
	tailnetV6 = netip.MustParsePrefix("fd7a:115c:a1e0::/48")
)

// isTailnetAddr reports whether host is a tailnet IP or a MagicDNS name.
func isTailnetAddr(host string) bool {
	if host == "" {
		return false
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		ip = ip.Unmap()
		return tailnetV4.Contains(ip) || tailnetV6.Contains(ip)
	}
	h := strings.ToLower(strings.TrimSuffix(host, "."))
	return strings.HasSuffix(h, ".ts.net")
}

// handshake budget; a var so tests can shorten it
var socks5HandshakeTimeout = 10 * time.Second

// startSocks5 runs a minimal SOCKS5 server (no auth, CONNECT only) on a random
// loopback port. Only tailnet destinations are allowed, so a transfer that is
// pointed at this proxy can never leak to the open internet through it.
func startSocks5(dial dialFunc) (addr string, stop func(), err error) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return "", nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	var (
		mu    sync.Mutex
		conns = map[net.Conn]struct{}{}
		done  bool
		wg    sync.WaitGroup
	)
	track := func(c net.Conn) bool {
		mu.Lock()
		defer mu.Unlock()
		if done {
			return false
		}
		conns[c] = struct{}{}
		return true
	}
	untrack := func(c net.Conn) {
		mu.Lock()
		delete(conns, c)
		mu.Unlock()
	}

	wg.Add(1)
	go func() {
		defer wg.Done()
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			if !track(c) {
				_ = c.Close()
				return
			}
			wg.Add(1)
			go func() {
				defer wg.Done()
				defer untrack(c)
				defer c.Close()
				serveSocks5(ctx, c, dial, track, untrack)
			}()
		}
	}()

	var once sync.Once
	stop = func() {
		once.Do(func() {
			cancel()
			_ = ln.Close()
			mu.Lock()
			done = true
			for c := range conns {
				_ = c.Close()
			}
			mu.Unlock()
			wg.Wait()
		})
	}
	return ln.Addr().String(), stop, nil
}

// SOCKS5 reply codes used here.
const (
	socksOK          = 0x00
	socksFailure     = 0x01
	socksNotAllowed  = 0x02
	socksCmdNotSupp  = 0x07
	socksAddrNotSupp = 0x08
)

func serveSocks5(ctx context.Context, c net.Conn, dial dialFunc, track func(net.Conn) bool, untrack func(net.Conn)) {
	_ = c.SetDeadline(time.Now().Add(socks5HandshakeTimeout))

	var hdr [2]byte
	if _, err := io.ReadFull(c, hdr[:]); err != nil || hdr[0] != 5 {
		return
	}
	methods := make([]byte, hdr[1])
	if _, err := io.ReadFull(c, methods); err != nil {
		return
	}
	noAuth := false
	for _, m := range methods {
		if m == 0 {
			noAuth = true
		}
	}
	if !noAuth {
		_, _ = c.Write([]byte{5, 0xff})
		return
	}
	if _, err := c.Write([]byte{5, 0}); err != nil {
		return
	}

	var req [4]byte
	if _, err := io.ReadFull(c, req[:]); err != nil || req[0] != 5 {
		return
	}
	reply := func(code byte) { _, _ = c.Write([]byte{5, code, 0, 1, 0, 0, 0, 0, 0, 0}) }
	if req[1] != 1 {
		reply(socksCmdNotSupp)
		return
	}
	var host string
	switch req[3] {
	case 1:
		var b [4]byte
		if _, err := io.ReadFull(c, b[:]); err != nil {
			return
		}
		host = net.IP(b[:]).String()
	case 4:
		var b [16]byte
		if _, err := io.ReadFull(c, b[:]); err != nil {
			return
		}
		host = net.IP(b[:]).String()
	case 3:
		var l [1]byte
		if _, err := io.ReadFull(c, l[:]); err != nil {
			return
		}
		b := make([]byte, l[0])
		if _, err := io.ReadFull(c, b); err != nil {
			return
		}
		host = string(b)
	default:
		reply(socksAddrNotSupp)
		return
	}
	var p [2]byte
	if _, err := io.ReadFull(c, p[:]); err != nil {
		return
	}
	port := int(p[0])<<8 | int(p[1])

	// the handshake is over: dialling a cold tailnet path may legitimately take
	// longer than the handshake budget, and the reply below must still be sent
	_ = c.SetDeadline(time.Time{})

	if !isTailnetAddr(host) {
		reply(socksNotAllowed)
		return
	}
	dctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	up, err := dial(dctx, "tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	cancel()
	if err != nil || up == nil {
		reply(socksFailure)
		return
	}
	if !track(up) {
		_ = up.Close()
		return
	}
	defer untrack(up)
	defer up.Close()
	reply(socksOK)

	pipe(c, up)
}

// pipe copies both directions and returns when either side ends.
func pipe(a, b net.Conn) {
	errc := make(chan error, 2)
	cp := func(dst, src net.Conn) {
		_, err := io.Copy(dst, src)
		if cw, ok := dst.(interface{ CloseWrite() error }); ok {
			_ = cw.CloseWrite()
		}
		errc <- err
	}
	go cp(a, b)
	go cp(b, a)
	<-errc
	// one direction finished: close both so the other copy unblocks
	_ = a.Close()
	_ = b.Close()
	<-errc
}
