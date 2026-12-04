package tcp

import (
	"encoding/binary"
	"io"
	"net"
	"testing"
	"time"

	"github.com/schollz/croc/v11/src/comm"
)

// splitFrameProxy forwards client->relay traffic frame by frame (croc frames:
// 4 magic bytes, 4 length bytes, body). The splitFrame-th client frame
// (1-based) is delivered as its first head bytes, then the rest after delay, as
// a segmented or congested TCP path can. Relay->client traffic is unchanged.
func splitFrameProxy(t *testing.T, upstream string, splitFrame, head int, delay time.Duration) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			client, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer client.Close()
				server, err := net.Dial("tcp", upstream)
				if err != nil {
					return
				}
				defer server.Close()
				go func() { io.Copy(client, server); client.Close() }()
				for n := 1; ; n++ {
					var hdr [8]byte
					if _, err := io.ReadFull(client, hdr[:]); err != nil {
						return
					}
					body := make([]byte, binary.LittleEndian.Uint32(hdr[4:]))
					if _, err := io.ReadFull(client, body); err != nil {
						return
					}
					frame := append(hdr[:], body...)
					if n == splitFrame && len(frame) > head {
						server.Write(frame[:head])
						time.Sleep(delay)
						server.Write(frame[head:])
					} else {
						server.Write(frame)
					}
				}
			}()
		}
	}()
	return ln.Addr().String()
}

// The relay waits only a few milliseconds for the pipelined room frame. If the
// frame is split and its body arrives later than that, the handshake must
// still succeed instead of decrypting a truncated buffer.
func TestHandshakeSurvivesSlowRoomFrameBody(t *testing.T) {
	controlPort, dataPort := freeTCPPort(t), freeTCPPort(t)
	ctx := t.Context()
	set, err := NewRelayCapabilitySet(1)
	if err != nil {
		t.Fatal(err)
	}
	go RunWithOptionsAsync("127.0.0.1", dataPort, "pass", WithCtx(ctx), WithFastAdmission(set))
	go RunWithOptionsAsync("127.0.0.1", controlPort, "pass", WithCtx(ctx), WithBanner(dataPort), WithFastAdmission(set))
	controlAddress := net.JoinHostPort("127.0.0.1", controlPort)
	waitForRelayPort(t, controlAddress)

	// Frames: 1 PAKE, 2 salt, 3 password, 4 room. Deliver the room frame's
	// header and one body byte now and the rest 40 ms later, past the relay's
	// 5 ms wait for the pipelined room frame.
	slow := splitFrameProxy(t, controlAddress, 4, 9, 40*time.Millisecond)
	for i := 0; i < 5; i++ {
		c, err := comm.NewConnection(slow)
		if err != nil {
			t.Fatal(err)
		}
		_, _, _, err = HandshakeTCPServerCapability(c, "pass", "slow-room")
		c.Close()
		if err != nil {
			t.Fatalf("attempt %d: handshake through a path that splits the room frame failed: %v", i, err)
		}
	}
}
