package croc

import (
	"github.com/schollz/croc/v11/src/adapt"
	"github.com/schollz/croc/v11/src/compress"
)

// Technique chooses which of the adaptive-compression techniques a sender
// applies. Switching them all off is plain croc compression; the receiver
// follows whatever the sender negotiates.
type Technique struct {
	// Adaptive: per-chunk codec controller; off = croc's whole-file compression.
	Adaptive bool `json:"adaptive"`
	// EntropySkip: send chunks whose entropy is near 8 bit/byte uncompressed
	// without trying to compress them.
	EntropySkip bool `json:"entropySkip"`
	// Backoff: lengthen the wait between probes while probes show no gain.
	Backoff bool `json:"backoff"`
	// ZstdBest: allow the stronger zstd codec when the receiver supports it.
	ZstdBest bool `json:"zstdBest"`
	// Pipeline: cost model max(compress, send) instead of their sum.
	Pipeline bool `json:"pipeline"`
	// Repack: unpack zip-based files and recompress with strong zstd before sending.
	Repack bool `json:"repack,omitempty"`
	// RefreshEvery overrides the controller default when > 0 (benchmark hook).
	RefreshEvery int `json:"-"`
}

// DefaultTechnique is what croc-desktop used before techniques were selectable.
func DefaultTechnique() Technique {
	return Technique{Adaptive: true, EntropySkip: true, Backoff: true, ZstdBest: true}
}

// adaptConfig returns the Croc-Adapt engine configuration for this transfer:
// the explicit Options.Adapt, otherwise the CROC_ADAPT* environment variables.
func (o Options) adaptConfig() adapt.Config {
	if o.Adapt != nil {
		return *o.Adapt
	}
	return adapt.LoadConfigFromEnv()
}

// technique returns the effective selection.
func (o Options) technique() Technique {
	if o.TechniqueSet {
		return o.Technique
	}
	return DefaultTechnique()
}

// controllerConfig maps the switches onto the controller's parameters.
func (t Technique) controllerConfig() compress.Config {
	cfg := compress.DefaultConfig()
	if !t.EntropySkip {
		cfg.EntropySkip = 9 // entropy never exceeds 8 bit/byte: nothing is skipped
	}
	if !t.Backoff {
		cfg.ProbeBackoffMax = 1
	}
	cfg.Pipeline = t.Pipeline
	if t.RefreshEvery > 0 {
		cfg.RefreshEvery = t.RefreshEvery
	}
	return cfg
}
