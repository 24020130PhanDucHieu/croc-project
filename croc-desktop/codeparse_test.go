package main

import "testing"

func TestNormalizeCodeInput(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"bare code", "4523-ivan-twist-order", "4523-ivan-twist-order"},
		{"bare code with spaces", "  4523-ivan-twist-order \n", "4523-ivan-twist-order"},
		{"custom single-word code", "secret1", "secret1"},
		{"linux hint", `CROC_SECRET="4523-ivan-twist-order" croc`, "4523-ivan-twist-order"},
		{"linux hint unquoted", `CROC_SECRET=4523-ivan-twist-order croc`, "4523-ivan-twist-order"},
		{"windows hint", "croc 4523-ivan-twist-order", "4523-ivan-twist-order"},
		{"command with flags", "croc --relay croc.example.com:9009 4523-ivan-twist-order", "4523-ivan-twist-order"},
		{"share link", "https://getcroc.com/?code=4523-ivan-twist-order&relay=croc.schollz.com:9009", "4523-ivan-twist-order"},
		{"share link path style ignored", "https://example.com/download", ""},
		{"empty", "   ", ""},
		{"two bare words", "hello world", ""},
		{"link without code", "https://example.com/?foo=bar", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := normalizeCodeInput(c.input)
			if c.want == "" {
				if err == nil {
					t.Fatalf("expected an error, got code %q", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != c.want {
				t.Fatalf("got %q, want %q", got, c.want)
			}
		})
	}
}

func TestFriendlyTransferError(t *testing.T) {
	cases := []struct{ in, want string }{
		{"password mismatch", "The relay rejected the connection (password mismatch) — check the relay password in Settings"},
		{"handshake failed: could not secure channel", "Couldn't establish a secure channel — double-check the code and try again"},
		{"could not reconnect to any relay: croc.example.com", "Couldn't reach the relay — check the relay address in Settings and your network connection"},
		{"found no addresses to connect", "Couldn't reach the relay — check the relay address in Settings and your network connection"},
		{"could not connect to 10.0.0.1:9009: got bad response: room full", "That code is already in use on the relay — wait a moment or pick a different code"},
		{"write failed: not enough disk space", "Not enough disk space to receive the files"},
		{"some other error", "some other error"},
	}
	// a relay that never answers in time: say where to look
	cases = append(cases,
		struct{ in, want string }{
			"could not connect to 100.107.116.19:9009: 100.107.116.19:9009: comm.NewConnection failed: context deadline exceeded",
			"The relay at 100.107.116.19:9009 did not answer in time. It is a Tailnet address: check that this device and the relay's device are both online in Tailscale (the Tailnet card in Settings), that the relay is running there, then try again",
		},
		struct{ in, want string }{
			"could not connect to relay.example.com:9009: relay.example.com:9009: comm.NewConnection failed: context deadline exceeded",
			"The relay at relay.example.com:9009 did not answer in time — check the relay address in Settings, that the relay is running and your network connection",
		})
	// a dropped connection must not be blamed on the code
	const dropped = "The connection to the relay dropped before the transfer could start — check the network and the relay, then try again"
	for _, in := range []string{
		"could not secure channel: read tcp 10.0.0.2:5000->100.64.0.9:9009: i/o timeout",
		"could not secure channel: EOF",
		"could not secure channel: read tcp: connection reset by peer",
		"could not secure channel: use of closed network connection",
	} {
		cases = append(cases, struct{ in, want string }{in, dropped})
	}
	cases = append(cases, struct{ in, want string }{
		"could not connect to 127.0.0.1:9009: dial tcp 127.0.0.1:9009: connectex: No connection could be made because the target machine actively refused it",
		"Couldn't reach the relay — check the relay address in Settings and your network connection",
	})
	for _, c := range cases {
		if got := friendlyTransferError(c.in); got != c.want {
			t.Errorf("friendlyTransferError(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}
