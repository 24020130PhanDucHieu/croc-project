package croc

import (
	"bytes"
	"crypto/rand"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func randomContent(n int) []byte {
	b := make([]byte, n)
	rand.Read(b)
	return b
}

func withTechnique(t Technique) func(s, r *Options) {
	return func(s, r *Options) {
		monitored(s, r)
		s.Technique, s.TechniqueSet = t, true
	}
}

func TestDefaultTechniqueMatchesCurrentBehaviour(t *testing.T) {
	d := DefaultTechnique()
	assert.True(t, d.Adaptive && d.EntropySkip && d.Backoff && d.ZstdBest)
	assert.False(t, d.Pipeline)
	// an Options value that never set a technique advertises the same features as before
	assert.True(t, supportsFeature(adaptiveFeaturesFor(Options{}), adaptiveCompressionV2Feature))
}

func TestEntropyOffDoesNotSkipRandomChunks(t *testing.T) {
	content := randomContent(1 << 20)
	tech := DefaultTechnique()
	tech.EntropySkip = false
	sender, _, received := adaptiveTransfer(t, content, withTechnique(tech))
	require.True(t, bytes.Equal(content, received))
	assert.Zero(t, sender.CompressionStats().EntropySkips, "entropy check is off")

	sender2, _, _ := adaptiveTransfer(t, content, withTechnique(DefaultTechnique()))
	assert.Greater(t, sender2.CompressionStats().EntropySkips, int64(0), "entropy check on skips random chunks")
}

func TestBackoffOffKeepsProbeIntervalAtOne(t *testing.T) {
	content := randomContent(3 << 20)
	off := DefaultTechnique()
	off.EntropySkip, off.Backoff = false, false // stored run so probes happen, but no back-off
	sender, _, _ := adaptiveTransfer(t, content, withTechnique(off))
	assert.Equal(t, 1, sender.compressionController.Explain().ProbeMult)

	on := DefaultTechnique()
	on.EntropySkip = false
	sender2, _, _ := adaptiveTransfer(t, content, withTechnique(on))
	assert.Greater(t, sender2.compressionController.Explain().ProbeMult, 1, "with back-off the probe interval grows")
}

func TestZstdBestOffIsNotAdvertised(t *testing.T) {
	tech := DefaultTechnique()
	tech.ZstdBest = false
	o := Options{Technique: tech, TechniqueSet: true}
	assert.False(t, supportsFeature(adaptiveFeaturesFor(o), adaptiveCompressionV2Feature))
	assert.True(t, supportsFeature(adaptiveFeaturesFor(o), adaptiveCompressionFeature))
	sender, _, received := adaptiveTransfer(t, mixedContent(256<<10, 0), withTechnique(tech))
	assert.NotNil(t, received)
	assert.False(t, sender.adaptiveBest)
	assert.Zero(t, sender.CompressionStats().PerCodec[4])
}

func TestAdaptiveOffUsesLegacyPath(t *testing.T) {
	tech := DefaultTechnique()
	tech.Adaptive = false
	content := mixedContent(256<<10, 0)
	sender, _, received := adaptiveTransfer(t, content, withTechnique(tech))
	require.True(t, bytes.Equal(content, received))
	assert.False(t, sender.adaptiveCompression)
	assert.Nil(t, sender.MonitorSnapshot(0, 0).Controller)
}

func TestPipelineSwitchReachesController(t *testing.T) {
	tech := DefaultTechnique()
	tech.Pipeline = true
	sender, _, _ := adaptiveTransfer(t, mixedContent(256<<10, 0), withTechnique(tech))
	assert.True(t, sender.compressionController.Explain().Config.Pipeline)
}

func TestSnapshotEchoesTechniques(t *testing.T) {
	tech := DefaultTechnique()
	tech.Backoff, tech.Pipeline = false, true
	sender, _, _ := adaptiveTransfer(t, mixedContent(64<<10, 0), withTechnique(tech))
	assert.Equal(t, tech, sender.MonitorSnapshot(0, 0).Techniques)
	plain, _, _ := adaptiveTransfer(t, mixedContent(64<<10, 0), monitored)
	assert.Equal(t, DefaultTechnique(), plain.MonitorSnapshot(0, 0).Techniques, "unset means the defaults")
}

func TestReceiverSnapshotReportsNegotiatedTechniques(t *testing.T) {
	off := Technique{} // sender uses croc's own compression
	_, receiver, _ := adaptiveTransfer(t, mixedContent(128<<10, 0), withTechnique(off))
	assert.False(t, receiver.MonitorSnapshot(0, 0).Techniques.Adaptive, "legacy transfer reported as adaptive on the receiver")

	_, receiver2, _ := adaptiveTransfer(t, mixedContent(128<<10, 0), withTechnique(DefaultTechnique()))
	got := receiver2.MonitorSnapshot(0, 0).Techniques
	assert.True(t, got.Adaptive)
	assert.True(t, got.ZstdBest)
}
