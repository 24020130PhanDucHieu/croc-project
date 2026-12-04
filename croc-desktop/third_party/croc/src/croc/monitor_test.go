package croc

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func monitored(s, r *Options) {
	s.Monitor = true
	r.Monitor = true
}

func stageIndex(stages []Stage, name string) int {
	for i, s := range stages {
		if s.Name == name {
			return i
		}
	}
	return -1
}

func TestMonitorSenderSnapshot(t *testing.T) {
	content := mixedContent(640<<10, 128<<10)
	sender, _, received := adaptiveTransfer(t, content, monitored)
	require.True(t, bytes.Equal(content, received))
	snap := sender.MonitorSnapshot(0, 0)

	assert.Equal(t, "send", snap.Side)
	var chunks int64
	for _, c := range snap.Conns {
		chunks += c.Chunks
	}
	assert.Equal(t, int64(len(content)+32767)/32768, chunks, "every chunk counted on some connection")
	require.NotEmpty(t, snap.Chunks)
	for i := 1; i < len(snap.Chunks); i++ {
		require.Equal(t, snap.Chunks[i-1].Seq+1, snap.Chunks[i].Seq, "chunk seq contiguous")
	}
	var raw int64
	for _, c := range snap.Chunks {
		raw += int64(c.Raw)
		assert.NotEmpty(t, c.Codec)
		assert.True(t, c.Entropy >= 0 && c.Entropy <= 8, "entropy %v", c.Entropy)
	}
	assert.Equal(t, int64(len(content)), raw, "chunk raw bytes sum to the file")
	assert.NotNil(t, snap.Controller, "sender exposes the cost model")
	assert.NotEmpty(t, snap.Decisions, "sender exposes decisions")
	assert.Equal(t, "AES-256-GCM", snap.Security.Cipher)
	assert.Equal(t, 256, snap.Security.KeyBits)
	assert.NotEmpty(t, snap.Security.Curve)
	assert.NotEmpty(t, snap.Features)
	assert.GreaterOrEqual(t, stageIndex(snap.Stages, "transferring"), 0, "stages %+v", snap.Stages)
	assert.GreaterOrEqual(t, stageIndex(snap.Stages, "key-confirm"), 0, "stages %+v", snap.Stages)
	assert.Less(t, stageIndex(snap.Stages, "key-confirm"), stageIndex(snap.Stages, "transferring"))

	newer := sender.MonitorSnapshot(snap.Chunks[len(snap.Chunks)-1].Seq, snap.Decisions[len(snap.Decisions)-1].Seq)
	assert.Empty(t, newer.Chunks, "nothing newer than the last seq")
	assert.Empty(t, newer.Decisions)
}

func TestMonitorReceiverSnapshot(t *testing.T) {
	content := mixedContent(256<<10, 0)
	_, receiver, _ := adaptiveTransfer(t, content, monitored)
	snap := receiver.MonitorSnapshot(0, 0)
	assert.Equal(t, "receive", snap.Side)
	assert.Nil(t, snap.Controller, "the receiver has no controller")
	require.NotEmpty(t, snap.Chunks)
	known := map[string]bool{"stored": true, "s2": true, "huffman": true, "zstd": true, "zstd-best": true}
	for _, c := range snap.Chunks {
		assert.True(t, known[c.Codec], "codec %q", c.Codec)
		assert.Greater(t, c.Wire, 0)
	}
}

func TestMonitorLegacyPeer(t *testing.T) {
	content := mixedContent(128<<10, 0)
	sender, _, received := adaptiveTransfer(t, content, func(s, r *Options) {
		monitored(s, r)
		s.DisableAdaptiveCompression = true
		r.DisableAdaptiveCompression = true
	})
	require.True(t, bytes.Equal(content, received))
	snap := sender.MonitorSnapshot(0, 0)
	assert.Nil(t, snap.Controller)
	require.NotEmpty(t, snap.Chunks)
	for _, c := range snap.Chunks {
		assert.Contains(t, []string{"legacy", "none"}, c.Codec)
	}
}

func TestMonitorDisabledRecordsNothing(t *testing.T) {
	content := mixedContent(64<<10, 0)
	sender, _, _ := adaptiveTransfer(t, content, nil)
	snap := sender.MonitorSnapshot(0, 0)
	assert.Empty(t, snap.Chunks)
	assert.Empty(t, snap.Stages)
}

func TestMonitorTraceFileAndCap(t *testing.T) {
	content := mixedContent(256<<10, 0)
	trace := filepath.Join(t.TempDir(), "trace.csv")
	sender, _, _ := adaptiveTransfer(t, content, func(s, r *Options) {
		monitored(s, r)
		s.TraceFile = trace
	})
	sender.CloseTrace()
	f, err := os.Open(trace)
	require.NoError(t, err)
	lines := 0
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		lines++
	}
	f.Close()
	assert.Equal(t, 1+len(sender.MonitorSnapshot(0, 0).Chunks), lines, "header + one row per chunk")

	old := traceCap
	traceCap = 300
	defer func() { traceCap = old }()
	small := filepath.Join(t.TempDir(), "small.csv")
	sender2, _, _ := adaptiveTransfer(t, content, func(s, r *Options) {
		monitored(s, r)
		s.TraceFile = small
	})
	sender2.CloseTrace()
	b, err := os.ReadFile(small)
	require.NoError(t, err)
	assert.LessOrEqual(t, len(b), 300+200, "cap honoured")
	assert.True(t, strings.Contains(string(b), "# trace truncated"), "truncation noted")
}

func TestMonitorSnapshotDuringTransfer(t *testing.T) {
	var stop atomic.Bool
	var wg sync.WaitGroup
	var reads atomic.Int64
	var client atomic.Pointer[Client]
	wg.Add(1)
	go func() {
		defer wg.Done()
		for !stop.Load() {
			if c := client.Load(); c != nil {
				c.MonitorSnapshot(0, 0)
				reads.Add(1)
			}
		}
	}()
	content := mixedContent(1<<20, 256<<10)
	sender, _, received := adaptiveTransfer(t, content, func(s, r *Options) {
		monitored(s, r)
		s.onClient = func(c *Client) { client.Store(c) }
	})
	stop.Store(true)
	wg.Wait()
	assert.True(t, bytes.Equal(content, received))
	assert.NotNil(t, sender)
	assert.Greater(t, reads.Load(), int64(0), "snapshots were taken while sending")
}

func TestMonitorSecurityShowsNegotiatedCurve(t *testing.T) {
	content := mixedContent(64<<10, 0)
	sender, receiver, _ := adaptiveTransfer(t, content, func(s, r *Options) {
		monitored(s, r)
		s.Curve = "p256"
		r.Curve = "p384" // the receiver picks the curve the sender must use
	})
	assert.Equal(t, "p384", receiver.MonitorSnapshot(0, 0).Security.Curve)
	assert.Equal(t, "p384", sender.MonitorSnapshot(0, 0).Security.Curve, "sender shows its own setting instead of the negotiated curve")
}
