package main

import (
	"net"
	"strings"
	"testing"
	"time"
)

func newTailnetTestApp(t *testing.T) (*App, *fakeNode) {
	t.Helper()
	a := NewApp()
	n := newFakeNode()
	a.tn = newTailnetManager(t.TempDir(), func(dir, hostname, authKey string) tailnetNode { return n },
		func(level, format string, args ...interface{}) { a.lm.log(level, "tailnet", format, args...) })
	t.Cleanup(func() { a.StopRelay(); a.tn.disconnect() })
	return a, n
}

func TestProxyForTailnetRelay(t *testing.T) {
	s := Settings{Socks5: "user.proxy:1080", HttpProxy: "http://p:8080"}
	socks, http := proxyFor(s, "127.0.0.1:5555")
	if socks != "127.0.0.1:5555" || http != "" {
		t.Fatalf("got %q %q", socks, http)
	}
}

func TestProxyForKeepsUserProxy(t *testing.T) {
	s := Settings{Socks5: "user.proxy:1080", HttpProxy: "http://p:8080"}
	socks, http := proxyFor(s, "")
	if socks != "user.proxy:1080" || http != "http://p:8080" {
		t.Fatalf("user proxy must be kept, got %q %q", socks, http)
	}
}

func TestStartRelayAlsoForwardsOnTailnet(t *testing.T) {
	a, n := newTailnetTestApp(t)
	if err := a.TailnetConnect(testAuthKey, "may-a"); err != nil {
		t.Fatal(err)
	}
	if err := a.StartRelay([]string{"19309", "19310"}, ""); err != nil {
		t.Fatal(err)
	}
	l := n.listener(":19309")
	if l == nil || n.listener(":19310") == nil {
		t.Fatal("relay ports must be forwarded on the tailnet")
	}
	a.StopRelay()
	select {
	case <-l.done:
	case <-time.After(2 * time.Second):
		t.Fatal("StopRelay must stop the tailnet forwarders")
	}
}

func TestConnectAfterRelayStartedForwards(t *testing.T) {
	a, n := newTailnetTestApp(t)
	if err := a.StartRelay([]string{"19311", "19312"}, ""); err != nil {
		t.Fatal(err)
	}
	if n.listener(":19311") != nil {
		t.Fatal("no forwarding while the tailnet is off")
	}
	if err := a.TailnetConnect(testAuthKey, "x"); err != nil {
		t.Fatal(err)
	}
	if n.listener(":19311") == nil {
		t.Fatal("connecting later must start forwarding the running relay")
	}
}

func TestShutdownDisconnectsTailnet(t *testing.T) {
	a, _ := newTailnetTestApp(t)
	if err := a.TailnetConnect(testAuthKey, "x"); err != nil {
		t.Fatal(err)
	}
	_ = a.ServiceShutdown()
	if st := a.GetTailnetState(); st.State != "off" {
		t.Fatalf("state %+v", st)
	}
}

func TestTailnetConnectIsLoggedWithoutKey(t *testing.T) {
	a, _ := newTailnetTestApp(t)
	if err := a.TailnetConnect("  "+testAuthKey+"  ", "x"); err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, e := range a.GetLogs() {
		if strings.Contains(e.Message, "SECRETSECRET") {
			t.Fatalf("auth key logged: %q", e.Message)
		}
		if e.Source == "tailnet" {
			found = true
		}
	}
	if !found {
		t.Fatal("tailnet events must appear in the log")
	}
}

func TestTransferUsesTailnetProxyForTailnetRelay(t *testing.T) {
	a, _ := newTailnetTestApp(t)
	if err := a.TailnetConnect(testAuthKey, "x"); err != nil {
		t.Fatal(err)
	}
	s := a.GetSettings()
	s.RelayAddress = "100.64.0.9:9009"
	a.settingsMu.Lock()
	a.settings = s
	a.settingsMu.Unlock()
	socks, _ := a.transferProxy()
	if socks == "" {
		t.Fatal("a tailnet relay must use the tailnet proxy")
	}
	if _, _, err := net.SplitHostPort(socks); err != nil {
		t.Fatalf("proxy %q is not host:port", socks)
	}
	s.RelayAddress = "croc.schollz.com:9009"
	a.settingsMu.Lock()
	a.settings = s
	a.settingsMu.Unlock()
	if socks, _ := a.transferProxy(); socks != "" {
		t.Fatalf("public relay must stay direct, got %q", socks)
	}
}

func TestTransferUsesTailnetProxyForIPv6RelaySetting(t *testing.T) {
	a, _ := newTailnetTestApp(t)
	if err := a.TailnetConnect(testAuthKey, "x"); err != nil {
		t.Fatal(err)
	}
	a.settingsMu.Lock()
	a.settings.RelayAddress = "croc.schollz.com:9009"
	a.settings.RelayAddress6 = "[fd7a:115c:a1e0::5]:9009"
	a.settingsMu.Unlock()
	a.settingsMu.Lock()
	socks, _ := a.transferProxy()
	a.settingsMu.Unlock()
	if socks == "" {
		t.Fatal("a tailnet relay set in the IPv6 field must also use the tailnet proxy")
	}
}
