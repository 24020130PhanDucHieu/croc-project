package croc

import (
	"testing"

	"github.com/schollz/croc/v11/src/compress"
	"github.com/stretchr/testify/assert"
)

func TestProgressEventIncludesCompressionStats(t *testing.T) {
	c := &Client{compressionController: compress.NewController(compress.DefaultConfig())}
	c.compressionController.Observe(compress.Observation{Codec: compress.CodecZstd, RawBytes: 1000, WireBytes: 400})
	c.compressionController.Observe(compress.Observation{Codec: compress.CodecStored, RawBytes: 500, WireBytes: 500})

	e := c.withCompressionStats(ProgressEvent{Filename: "a.bin"})

	assert.Equal(t, "a.bin", e.Filename, "existing fields are kept")
	assert.Equal(t, int64(1500), e.RawBytes)
	assert.Equal(t, int64(900), e.WireBytes)
	assert.Equal(t, map[string]int64{"zstd": 1000, "stored": 500}, e.CodecMix)
}

func TestProgressEventWithoutAdaptiveHasNoStats(t *testing.T) {
	e := (&Client{}).withCompressionStats(ProgressEvent{Filename: "a.bin"})
	assert.Zero(t, e.RawBytes)
	assert.Zero(t, e.WireBytes)
	assert.Nil(t, e.CodecMix)
}
