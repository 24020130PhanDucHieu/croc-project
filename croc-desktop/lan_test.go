package main

import (
	"net"
	"testing"
)

func TestLanAddressesAreUsableIPv4(t *testing.T) {
	for _, a := range NewApp().GetLanAddresses() {
		ip := net.ParseIP(a)
		if ip == nil || ip.To4() == nil {
			t.Errorf("%q is not an IPv4 address", a)
			continue
		}
		if ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.IsUnspecified() {
			t.Errorf("%s is not reachable from another machine", a)
		}
	}
}

func TestPickLanAddresses(t *testing.T) {
	in := []string{"127.0.0.1", "169.254.3.4", "192.168.1.20", "10.0.0.7", "192.168.1.20", "::1", "0.0.0.0"}
	got := pickLanAddresses(in)
	if len(got) != 2 || got[0] != "192.168.1.20" || got[1] != "10.0.0.7" {
		t.Fatalf("got %v, want [192.168.1.20 10.0.0.7]", got)
	}
}
