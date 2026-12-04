package croc

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/schollz/croc/v11/src/compress"
	log "github.com/schollz/croc/v11/src/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// mixedContent returns head bytes of repetitive text followed by tail bytes of
// random data, so a single file changes compressibility part-way through.
func mixedContent(head, tail int) []byte {
	text := bytes.Repeat([]byte("adaptive compression test line, repeated many times. "), head/50+1)[:head]
	random := make([]byte, tail)
	rand.Read(random)
	return append(text, random...)
}

// adaptiveTransfer sends content from a fresh temp file through a local relay
// and returns both clients and the bytes the receiver wrote. edit may change
// either side's options before the clients are created.
func adaptiveTransfer(t *testing.T, content []byte, edit func(sender, receiver *Options)) (sender, receiver *Client, received []byte) {
	t.Helper()
	log.SetLevel("warn")
	src := filepath.Join(t.TempDir(), "payload.bin")
	require.NoError(t, os.WriteFile(src, content, 0o600))
	dst := t.TempDir()
	t.Chdir(dst)

	relay := startTestRelay(t, 4)
	secret := fmt.Sprintf("adaptive-%d", time.Now().UnixNano())
	so := Options{
		IsSender: true, SharedSecret: secret, Debug: true,
		RelayAddress: relay.address, RelayPorts: append([]string(nil), relay.allPorts...),
		RelayPassword: "pass123", NoPrompt: true, DisableLocal: true, Curve: "siec", Overwrite: true,
	}
	ro := Options{
		SharedSecret: secret, Debug: true, RelayAddress: relay.address,
		RelayPassword: "pass123", NoPrompt: true, DisableLocal: true, Curve: "siec", Overwrite: true,
	}
	if edit != nil {
		edit(&so, &ro)
	}
	var err error
	sender, err = newTestClient(so)
	require.NoError(t, err)
	receiver, err = newTestClient(ro)
	require.NoError(t, err)

	filesInfo, emptyFolders, folders, err := GetFilesInfo([]string{src}, false, false, []string{})
	require.NoError(t, err)
	errc := make(chan error, 2)
	go func() { errc <- sender.Send(filesInfo, emptyFolders, folders) }()
	go func() { errc <- receiver.Receive() }()
	waitForTransferResults(t, errc, 2, 60*time.Second, sender, receiver)

	received, err = os.ReadFile(filepath.Join(dst, "payload.bin"))
	require.NoError(t, err)
	return sender, receiver, received
}

func TestAdaptiveTransferHashMatches(t *testing.T) {
	content := mixedContent(1<<20, 1<<20) // compressible head, random tail
	sender, receiver, received := adaptiveTransfer(t, content, nil)

	assert.True(t, bytes.Equal(content, received), "received file differs from the original")
	assert.True(t, sender.adaptiveCompression, "sender should use adaptive framing")
	assert.True(t, receiver.adaptiveCompression, "receiver should use adaptive framing")
	stats := sender.CompressionStats()
	assert.GreaterOrEqual(t, stats.RawBytes, int64(len(content)))
	assert.Less(t, stats.WireBytes, stats.RawBytes, "the compressible half must shrink on the wire")
	assert.NotEmpty(t, stats.PerCodec)
}

func TestLegacyPeerUsesHuffman(t *testing.T) {
	content := mixedContent(256<<10, 64<<10)
	sender, receiver, received := adaptiveTransfer(t, content, func(_, r *Options) {
		r.DisableAdaptiveCompression = true // behaves like a stock croc receiver
	})

	assert.True(t, bytes.Equal(content, received))
	assert.False(t, sender.adaptiveCompression, "peer did not advertise the feature")
	assert.False(t, receiver.adaptiveCompression)
	assert.Zero(t, sender.CompressionStats().RawBytes, "legacy path must not touch the controller")
}

func TestNoCompressDisablesAdaptive(t *testing.T) {
	content := mixedContent(64<<10, 0)
	sender, _, received := adaptiveTransfer(t, content, func(s, r *Options) {
		s.NoCompress, r.NoCompress = true, true
	})
	assert.True(t, bytes.Equal(content, received))
	assert.False(t, sender.adaptiveCompression)
}

func TestEmptyAndTinyFile(t *testing.T) {
	for _, size := range []int{0, 1, 100} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			content := make([]byte, size)
			rand.Read(content)
			_, _, received := adaptiveTransfer(t, content, nil)
			assert.True(t, bytes.Equal(content, received))
		})
	}
}

func TestReceiverRejectsUnknownCodec(t *testing.T) {
	c := &Client{adaptiveCompression: true}
	_, err := c.decodeDataChunk(nil, []byte{200, 1, 2, 3})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "unknown compression codec")
}

func TestReceiverRejectsOversizedAdaptiveChunk(t *testing.T) {
	c := &Client{adaptiveCompression: true}
	frame := compress.EncodeChunk(compress.CodecZstd, nil, bytes.Repeat([]byte("a"), maxDecompressedChunkSize*4))
	_, err := c.decodeDataChunk(nil, frame)
	require.Error(t, err)
}

func TestFeatureAdvertisedOnlyWhenEnabled(t *testing.T) {
	assert.True(t, supportsFeature(adaptiveFeaturesFor(Options{}), adaptiveCompressionFeature))
	assert.False(t, supportsFeature(adaptiveFeaturesFor(Options{NoCompress: true}), adaptiveCompressionFeature))
	assert.False(t, supportsFeature(adaptiveFeaturesFor(Options{DisableAdaptiveCompression: true}), adaptiveCompressionFeature))
	assert.True(t, strings.Contains(adaptiveCompressionFeature, "adaptive"))
}

func TestZstdBestNegotiatedBetweenNewPeers(t *testing.T) {
	content := mixedContent(256<<10, 64<<10)
	sender, receiver, received := adaptiveTransfer(t, content, nil)
	assert.True(t, bytes.Equal(content, received))
	assert.True(t, sender.adaptiveBest, "receiver echoed v2: sender may use codec 4")
	assert.True(t, receiver.peerAdaptiveBest)
}

func TestNoZstdBestWithoutV2(t *testing.T) {
	content := mixedContent(512<<10, 64<<10)
	sender, receiver, received := adaptiveTransfer(t, content, func(_, r *Options) {
		r.noBestCodec = true // a v1-only receiver does not echo the v2 feature
	})
	assert.True(t, bytes.Equal(content, received))
	assert.True(t, sender.adaptiveCompression, "v1 still negotiated")
	assert.False(t, sender.adaptiveBest)
	assert.False(t, receiver.peerAdaptiveBest)
	assert.Zero(t, sender.CompressionStats().PerCodec[compress.CodecZstdBest])
}

func TestV2FeatureAdvertised(t *testing.T) {
	assert.True(t, supportsFeature(adaptiveFeaturesFor(Options{}), adaptiveCompressionV2Feature))
	assert.False(t, supportsFeature(adaptiveFeaturesFor(Options{noBestCodec: true}), adaptiveCompressionV2Feature))
	assert.True(t, supportsFeature(adaptiveFeaturesFor(Options{noBestCodec: true}), adaptiveCompressionFeature))
}

// A Client whose controller learned codec 4 from an earlier v2 peer must not
// send it after re-negotiating with a peer that did not echo v2.
func TestChooseCodecNeverEmitsBestWithoutV2(t *testing.T) {
	cfg := compress.DefaultConfig()
	cfg.Candidates = append(cfg.Candidates, compress.CodecZstdBest)
	ctrl := compress.NewController(cfg)
	const n = 32776
	for _, k := range []compress.Codec{compress.CodecS2, compress.CodecZstd, compress.CodecHuffman, compress.CodecZstdBest} {
		wire := n
		if k == compress.CodecZstdBest {
			wire = n / 10 // codec 4 is by far the best on this slow link
		}
		ctrl.Observe(compress.Observation{Codec: k, RawBytes: n, WireBytes: wire,
			CompressDur: 300 * time.Microsecond, SendDur: time.Duration(float64(wire) / 1e6 * float64(time.Second))})
	}
	text := bytes.Repeat([]byte("the quick brown fox jumps over the lazy dog. "), 800)
	c := &Client{adaptiveCompression: true, compressionController: ctrl, adaptiveBest: true}
	if got := c.chooseCodec(text); got != compress.CodecZstdBest {
		t.Fatalf("with v2 negotiated expected codec 4 on this link, got %v (test setup)", got)
	}
	c.adaptiveBest = false // re-negotiated with a v1-only or stock peer
	for i := 0; i < 200; i++ {
		if got := c.chooseCodec(text); got == compress.CodecZstdBest {
			t.Fatalf("chunk %d: codec 4 emitted although the peer did not echo v2", i)
		}
	}
}
