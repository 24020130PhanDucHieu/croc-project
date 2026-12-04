package comm

import (
	"encoding/binary"
	"errors"
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// earlyPair returns a raw client connection and a Comm wrapping the accepted side.
func earlyPair(t *testing.T) (net.Conn, *Comm) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	t.Cleanup(func() { ln.Close() })
	accepted := make(chan net.Conn, 1)
	go func() {
		c, err := ln.Accept()
		if err == nil {
			accepted <- c
		}
	}()
	client, err := net.Dial("tcp", ln.Addr().String())
	require.NoError(t, err)
	t.Cleanup(func() { client.Close() })
	server := <-accepted
	t.Cleanup(func() { server.Close() })
	return client, New(server)
}

func rawFrame(body []byte) []byte {
	f := make([]byte, 8+len(body))
	copy(f, MAGIC_BYTES)
	binary.LittleEndian.PutUint32(f[4:], uint32(len(body)))
	copy(f[8:], body)
	return f
}

func TestReceiveEarlyImmediateFrame(t *testing.T) {
	client, server := earlyPair(t)
	_, err := client.Write(rawFrame([]byte("hello")))
	require.NoError(t, err)
	got, err := server.ReceiveEarly(time.Now().Add(time.Second), time.Now().Add(2*time.Second))
	require.NoError(t, err)
	assert.Equal(t, []byte("hello"), got)
}

// The short early deadline must bound only the wait for the frame to start.
func TestReceiveEarlyWaitsForSlowBody(t *testing.T) {
	client, server := earlyPair(t)
	frame := rawFrame([]byte("a longer message body"))
	go func() {
		client.Write(frame[:9]) // header and one body byte
		time.Sleep(40 * time.Millisecond)
		client.Write(frame[9:])
	}()
	got, err := server.ReceiveEarly(time.Now().Add(5*time.Millisecond), time.Now().Add(2*time.Second))
	require.NoError(t, err)
	assert.Equal(t, []byte("a longer message body"), got)
}

func TestReceiveEarlySlowHeaderBytes(t *testing.T) {
	client, server := earlyPair(t)
	frame := rawFrame([]byte("payload"))
	go func() {
		client.Write(frame[:3]) // only part of the header
		time.Sleep(40 * time.Millisecond)
		client.Write(frame[3:])
	}()
	got, err := server.ReceiveEarly(time.Now().Add(5*time.Millisecond), time.Now().Add(2*time.Second))
	require.NoError(t, err)
	assert.Equal(t, []byte("payload"), got)
}

// A timeout before any byte arrived must consume nothing: a later normal read
// still sees the whole frame.
func TestReceiveEarlyNoDataLeavesStreamIntact(t *testing.T) {
	client, server := earlyPair(t)
	got, err := server.ReceiveEarly(time.Now().Add(10*time.Millisecond), time.Now().Add(2*time.Second))
	assert.Nil(t, got)
	var ne net.Error
	require.True(t, errors.As(err, &ne) && ne.Timeout(), "want a timeout error, got %v", err)

	_, err = client.Write(rawFrame([]byte("later")))
	require.NoError(t, err)
	got, err = server.Receive()
	require.NoError(t, err)
	assert.Equal(t, []byte("later"), got)
}

// Once a frame has started, the full deadline (not the early one) bounds it.
func TestReceiveEarlyFullDeadlineBoundsStalledFrame(t *testing.T) {
	client, server := earlyPair(t)
	frame := rawFrame([]byte("never finished"))
	_, err := client.Write(frame[:10]) // header plus two body bytes, then silence
	require.NoError(t, err)
	start := time.Now()
	got, err := server.ReceiveEarly(time.Now().Add(5*time.Millisecond), time.Now().Add(150*time.Millisecond))
	require.Error(t, err)
	assert.Nil(t, got)
	assert.Less(t, time.Since(start), 2*time.Second, "must stop at the full deadline, not hang")
	assert.GreaterOrEqual(t, time.Since(start), 100*time.Millisecond, "must wait past the early deadline for a started frame")
}
