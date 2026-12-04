package croc

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestReceiverCountsCodecMix(t *testing.T) {
	content := mixedContent(512<<10, 0)
	_, receiver, received := adaptiveTransfer(t, content, nil)
	assert.True(t, bytes.Equal(content, received))
	s := receiver.ReceiveCompressionStats()
	assert.Equal(t, int64(len(content)), s.RawBytes, "receiver counts decoded file bytes")
	assert.Less(t, s.WireBytes, s.RawBytes, "text arrives compressed")
	assert.NotEmpty(t, s.PerCodec)
}

func TestProgressEventReceiveSide(t *testing.T) {
	content := mixedContent(256<<10, 0)
	_, receiver, _ := adaptiveTransfer(t, content, nil)
	e := receiver.withCompressionStats(ProgressEvent{})
	assert.Equal(t, "receive", e.Side)
	assert.Greater(t, e.RawBytes, int64(0))
	assert.NotEmpty(t, e.CodecMix)
}

func TestReceiveStatsZeroWithoutAdaptive(t *testing.T) {
	c := &Client{}
	assert.Zero(t, c.ReceiveCompressionStats().RawBytes)
	assert.Empty(t, c.withCompressionStats(ProgressEvent{}).Side)
}

func TestSenderRawBytesEqualsFileSize(t *testing.T) {
	content := mixedContent(300<<10, 0)
	sender, _, received := adaptiveTransfer(t, content, nil)
	assert.True(t, bytes.Equal(content, received))
	assert.Equal(t, int64(len(content)), sender.CompressionStats().RawBytes,
		"sender counts file bytes, not the 8-byte position header of each chunk")
}
