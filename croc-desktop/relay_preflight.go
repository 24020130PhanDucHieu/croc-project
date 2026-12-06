package main

import (
	"fmt"
	"net"
	"strings"
	"time"
)

// errLocalRelayDown prefixes the error StartSend/StartReceive return when the
// configured relay is on this machine but nothing listens there; the frontend
// recognises it and offers a fix instead of a ten second timeout.
const errLocalRelayDown = "relay-local-not-running"

const relayProbeTimeout = time.Second

// isLoopbackHost reports whether host names this machine.
func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(strings.Trim(host, "[]"))
	return ip != nil && ip.IsLoopback()
}

// localRelayDown reports whether relayAddr points at this machine and nothing
// accepts connections there. Remote and empty addresses are never judged: only
// a refused loopback dial proves the relay is missing.
func localRelayDown(relayAddr string) bool {
	addr := strings.TrimSpace(relayAddr)
	if addr == "" {
		return false
	}
	host, port, err := net.SplitHostPort(addr)
	if err != nil { // no port: croc's default control port
		host, port = strings.Trim(addr, "[]"), "9009"
	}
	if !isLoopbackHost(host) {
		return false
	}
	conn, err := net.DialTimeout("tcp", net.JoinHostPort(host, port), relayProbeTimeout)
	if err != nil {
		return true
	}
	_ = conn.Close()
	return false
}

// checkRelayReachable returns the fail-fast error for a dead local relay.
func checkRelayReachable(relayAddr string) error {
	if localRelayDown(relayAddr) {
		return fmt.Errorf("%s: the relay at %s is not running", errLocalRelayDown, strings.TrimSpace(relayAddr))
	}
	return nil
}
