package main

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/schollz/croc/v11/src/utils"
	"tailscale.com/tsnet"
)

// tailnetNode is what the app needs from an embedded tailnet member. The real
// implementation wraps tsnet.Server; tests use a fake.
type tailnetNode interface {
	Up(ctx context.Context) error
	Dial(ctx context.Context, network, addr string) (net.Conn, error)
	Listen(network, addr string) (net.Listener, error)
	IPs() []string
	Close() error
}

// tailnetFactory builds a node that stores its identity in dir. authKey may be
// empty when dir already holds a saved identity.
type tailnetFactory func(dir, hostname, authKey string) tailnetNode

// tailnetState is what the UI shows. It never holds the auth key.
type tailnetState struct {
	State    string `json:"state"` // off | connecting | online | error
	IP       string `json:"ip"`
	Hostname string `json:"hostname"`
	Error    string `json:"error"`
}

const (
	tailnetUpTimeout   = 45 * time.Second
	tailnetStateFile   = "tailscaled.state"
	tailnetHostnameRec = "croc-hostname"
	defaultTailnetHost = "croc-desktop"
)

type tailnetManager struct {
	dir     string
	factory tailnetFactory
	logf    func(level, format string, args ...interface{})
	// onOnline runs after every successful join (also a background rejoin), so
	// a relay that is already running gets shared on the tailnet.
	onOnline func()

	mu        sync.Mutex
	gen       int
	node      tailnetNode
	st        tailnetState
	socks     string
	stopSocks func()
	fwds      map[int]func()
	fwdSeq    int
}

func newTailnetManager(dir string, factory tailnetFactory, logf func(level, format string, args ...interface{})) *tailnetManager {
	if logf == nil {
		logf = func(string, string, ...interface{}) {}
	}
	return &tailnetManager{
		dir:     dir,
		factory: factory,
		logf:    logf,
		st:      tailnetState{State: "off"},
		fwds:    map[int]func(){},
	}
}

// tailnetDir is where the tailnet identity lives, next to croc's own config.
func tailnetDir() string {
	dir, err := utils.GetConfigDir(false)
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "tailnet")
}

var keyPattern = regexp.MustCompile(`tskey-[A-Za-z0-9_-]+`)

// redact removes the auth key (and anything shaped like one) from text that
// is about to be shown or logged.
func redact(s, authKey string) string {
	if authKey != "" {
		s = strings.ReplaceAll(s, authKey, "[key]")
	}
	return keyPattern.ReplaceAllString(s, "[key]")
}

// tailnetErrorVI turns a join failure into something a person can act on.
func tailnetErrorVI(err error, authKey string) string {
	msg := redact(err.Error(), authKey)
	low := strings.ToLower(msg)
	switch {
	case errors.Is(err, context.DeadlineExceeded) || strings.Contains(low, "deadline exceeded") || strings.Contains(low, "timed out"):
		return "Hết thời gian chờ kết nối tailnet. Kiểm tra mạng internet rồi thử lại."
	case strings.Contains(low, "invalid key") || strings.Contains(low, "auth key") || strings.Contains(low, "authkey") ||
		strings.Contains(low, "expired") || strings.Contains(low, "revoked") || strings.Contains(low, "unauthorized"):
		return "Kiểm tra lại auth key: key không hợp lệ, đã hết hạn hoặc đã bị thu hồi."
	case strings.Contains(low, "context canceled"):
		return "Đã hủy kết nối tailnet."
	default:
		return "Không kết nối được tailnet: " + msg
	}
}

func cleanHostname(h string) string {
	h = strings.ToLower(strings.TrimSpace(h))
	var b strings.Builder
	for _, r := range h {
		switch {
		case r >= 'a' && r <= 'z', r >= '0' && r <= '9':
			b.WriteRune(r)
		case r == '-' || r == ' ' || r == '_':
			b.WriteRune('-')
		}
	}
	out := strings.Trim(b.String(), "-")
	if len(out) > 40 {
		out = strings.Trim(out[:40], "-")
	}
	if out == "" {
		return defaultTailnetHost
	}
	return out
}

func (m *tailnetManager) state() tailnetState {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.st
}

func (m *tailnetManager) socksAddr() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.socks
}

// connect joins the tailnet and blocks until it is online or has failed.
// authKey may be empty only when a saved identity exists.
func (m *tailnetManager) connect(authKey, hostname string) error {
	if err := m.doConnect(authKey, hostname); err != nil {
		return err
	}
	if m.onOnline != nil {
		m.onOnline()
	}
	return nil
}

func (m *tailnetManager) doConnect(authKey, hostname string) error {
	m.mu.Lock()
	if m.st.State == "online" || m.st.State == "connecting" {
		m.mu.Unlock()
		return errors.New("tailnet đã kết nối hoặc đang kết nối")
	}
	hostname = cleanHostname(hostname)
	if authKey == "" && !m.hasSavedIdentity() {
		// without a key or a saved identity the join would wait for an
		// interactive login until the timeout
		m.st = tailnetState{State: "error", Hostname: hostname, Error: "Cần auth key để tham gia tailnet lần đầu: dán auth key rồi bấm Kết nối."}
		msg := m.st.Error
		m.mu.Unlock()
		return errors.New(msg)
	}
	m.gen++
	gen := m.gen
	m.st = tailnetState{State: "connecting", Hostname: hostname}
	if err := os.MkdirAll(m.dir, 0o700); err != nil {
		m.st = tailnetState{State: "error", Hostname: hostname, Error: "Không tạo được thư mục tailnet: " + err.Error()}
		m.mu.Unlock()
		return err
	}
	node := m.factory(m.dir, hostname, authKey)
	m.node = node
	m.mu.Unlock()
	m.logf("info", "tailnet: connecting as %s", hostname)

	ctx, cancel := context.WithTimeout(context.Background(), tailnetUpTimeout)
	err := node.Up(ctx)
	cancel()

	m.mu.Lock()
	defer m.mu.Unlock()
	if m.gen != gen { // disconnected while connecting
		_ = node.Close()
		return errors.New("đã hủy kết nối tailnet")
	}
	if err != nil {
		msg := tailnetErrorVI(err, authKey)
		m.st = tailnetState{State: "error", Hostname: hostname, Error: msg}
		m.node = nil
		_ = node.Close()
		m.logf("warn", "tailnet: connect failed: %s", msg)
		return errors.New(msg)
	}
	addr, stop, err := startSocks5(node.Dial)
	if err != nil {
		m.st = tailnetState{State: "error", Hostname: hostname, Error: "Không mở được proxy cục bộ: " + err.Error()}
		m.node = nil
		_ = node.Close()
		return err
	}
	m.socks, m.stopSocks = addr, stop
	ip := ""
	if ips := node.IPs(); len(ips) > 0 {
		ip = ips[0]
	}
	m.st = tailnetState{State: "online", IP: ip, Hostname: hostname}
	_ = os.WriteFile(filepath.Join(m.dir, tailnetHostnameRec), []byte(hostname), 0o600)
	m.logf("info", "tailnet: online at %s", ip)
	return nil
}

// disconnect leaves the tailnet and stops the proxy and every forwarder.
func (m *tailnetManager) disconnect() {
	m.mu.Lock()
	m.gen++
	node := m.node
	stopSocks := m.stopSocks
	fwds := m.fwds
	m.node, m.stopSocks, m.socks = nil, nil, ""
	m.fwds = map[int]func(){}
	wasOff := m.st.State == "off"
	m.st = tailnetState{State: "off"}
	m.mu.Unlock()

	for _, stop := range fwds {
		stop()
	}
	if stopSocks != nil {
		stopSocks()
	}
	if node != nil {
		_ = node.Close()
	}
	if !wasOff {
		m.logf("info", "tailnet: disconnected")
	}
}

func (m *tailnetManager) hasSavedIdentity() bool {
	if m.dir == "" {
		return false
	}
	_, err := os.Stat(filepath.Join(m.dir, tailnetStateFile))
	return err == nil
}

// reconnectIfSaved rejoins in the background when an identity from an earlier
// session is on disk; no auth key is needed then.
func (m *tailnetManager) reconnectIfSaved() bool {
	if m.dir == "" || m.state().State != "off" || !m.hasSavedIdentity() {
		return false
	}
	host := ""
	if b, err := os.ReadFile(filepath.Join(m.dir, tailnetHostnameRec)); err == nil {
		host = string(b)
	}
	go func() { _ = m.connect("", host) }()
	return true
}

// warmAttempt is how long one warm-up dial may take; a var for tests.
var warmAttempt = 10 * time.Second

// tailnetWarmBudget is how long a transfer waits for a cold tailnet path.
const tailnetWarmBudget = 40 * time.Second

// warm dials addr through the embedded node until a connection succeeds, the
// budget runs out or ctx ends. A cold path takes ~25 s to come up; doing it
// here (visible, cancellable) keeps croc's own relay dial from absorbing it.
func (m *tailnetManager) warm(ctx context.Context, addr string, budget time.Duration) error {
	m.mu.Lock()
	node := m.node
	m.mu.Unlock()
	if node == nil {
		return errors.New("tailnet is not connected")
	}
	deadline := time.Now().Add(budget)
	for {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return fmt.Errorf("tailnet path to %s did not come up within %s", addr, budget)
		}
		attempt := warmAttempt
		if remaining < attempt {
			attempt = remaining
		}
		actx, cancel := context.WithTimeout(ctx, attempt)
		conn, err := node.Dial(actx, "tcp", addr)
		cancel()
		if err == nil {
			_ = conn.Close()
			return nil
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if relayRefused(err) { // the path is up and the relay says no: waiting will not help
			return err
		}
		time.Sleep(200 * time.Millisecond)
	}
}

// relayRefused reports a dial error that is an answer (connection refused)
// rather than a path that is not up yet.
func relayRefused(err error) bool {
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "connection refused") || strings.Contains(msg, "actively refused")
}

// routeFor returns the local SOCKS5 address a transfer to relayAddr should
// use, or "" when the relay is not on the tailnet (or the tailnet is down).
func (m *tailnetManager) routeFor(relayAddr string) string {
	host := relayAddr
	if h, _, err := net.SplitHostPort(relayAddr); err == nil {
		host = h
	}
	host = strings.Trim(host, "[]")
	if !isTailnetAddr(host) {
		return ""
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.st.State != "online" {
		return ""
	}
	return m.socks
}

// forwardRelay makes a relay running on this machine reachable on the tailnet:
// every connection to a tailnet port is passed to the same port on loopback.
func (m *tailnetManager) forwardRelay(ports []string) (func(), error) {
	m.mu.Lock()
	node := m.node
	online := m.st.State == "online"
	m.mu.Unlock()
	if !online || node == nil {
		return nil, errors.New("tailnet chưa kết nối")
	}

	var (
		lns    []net.Listener
		cmu    sync.Mutex
		conns  = map[net.Conn]struct{}{}
		closed bool
		wg     sync.WaitGroup
	)
	// reg tracks a connection so stop() can close it; false once stopped
	reg := func(cs ...net.Conn) bool {
		cmu.Lock()
		defer cmu.Unlock()
		if closed {
			return false
		}
		for _, c := range cs {
			conns[c] = struct{}{}
		}
		return true
	}
	closeAll := func() {
		cmu.Lock()
		closed = true
		for c := range conns {
			_ = c.Close()
		}
		cmu.Unlock()
		for _, l := range lns {
			_ = l.Close()
		}
		wg.Wait()
	}
	for _, p := range ports {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		ln, err := node.Listen("tcp", ":"+p)
		if err != nil {
			closeAll()
			return nil, err
		}
		lns = append(lns, ln)
		wg.Add(1)
		go func(ln net.Listener, port string) {
			defer wg.Done()
			for {
				c, err := ln.Accept()
				if err != nil {
					return
				}
				if !reg(c) {
					_ = c.Close()
					return
				}
				wg.Add(1)
				go func() {
					defer wg.Done()
					local, err := net.DialTimeout("tcp", "127.0.0.1:"+port, 5*time.Second)
					if err != nil {
						_ = c.Close()
						return
					}
					if !reg(local) {
						_ = local.Close()
						_ = c.Close()
						return
					}
					pipe(c, local)
					cmu.Lock()
					delete(conns, c)
					delete(conns, local)
					cmu.Unlock()
				}()
			}
		}(ln, p)
	}

	var once sync.Once
	m.mu.Lock()
	m.fwdSeq++
	id := m.fwdSeq
	stop := func() {
		once.Do(func() {
			m.mu.Lock()
			delete(m.fwds, id)
			m.mu.Unlock()
			closeAll()
		})
	}
	m.fwds[id] = stop
	m.mu.Unlock()
	m.logf("info", "tailnet: relay reachable on tailnet ports %s", strings.Join(ports, ", "))
	return stop, nil
}

// tsnetNode is the real tailnetNode.
type tsnetNode struct{ s *tsnet.Server }

// tsnetLogger forwards tsnet's own diagnostics to the app log at debug level,
// with the auth key (and anything shaped like one) removed.
func tsnetLogger(logf func(level, format string, args ...interface{}), authKey string) func(string, ...any) {
	return func(format string, args ...any) {
		line := strings.TrimSpace(redact(fmt.Sprintf(format, args...), authKey))
		if line != "" {
			logf("debug", "%s", line)
		}
	}
}

func newTsnetNode(dir, hostname, authKey string, logf func(level, format string, args ...interface{})) tailnetNode {
	lf := tsnetLogger(logf, authKey)
	return &tsnetNode{s: &tsnet.Server{
		Dir:      dir,
		Hostname: hostname,
		AuthKey:  authKey,
		Logf:     lf,
		UserLogf: lf,
	}}
}

func (n *tsnetNode) Up(ctx context.Context) error {
	_, err := n.s.Up(ctx)
	if err == nil {
		n.s.AuthKey = "" // the identity is saved; the key is no longer needed
	}
	return err
}

func (n *tsnetNode) Dial(ctx context.Context, network, addr string) (net.Conn, error) {
	return n.s.Dial(ctx, network, addr)
}

func (n *tsnetNode) Listen(network, addr string) (net.Listener, error) {
	return n.s.Listen(network, addr)
}

func (n *tsnetNode) IPs() []string {
	ip4, ip6 := n.s.TailscaleIPs()
	var out []string
	if ip4.IsValid() {
		out = append(out, ip4.String())
	}
	if ip6.IsValid() {
		out = append(out, ip6.String())
	}
	return out
}

func (n *tsnetNode) Close() error { return n.s.Close() }
