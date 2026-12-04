package croc

import (
	"strings"
	"testing"

	"github.com/schollz/croc/v11/src/compress"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAdaptiveMixStringFormat(t *testing.T) {
	st := compress.Stats{RawBytes: 600, PerCodec: map[compress.Codec]int64{
		compress.CodecStored: 100, compress.CodecS2: 200, compress.CodecZstd: 300,
	}}
	assert.Equal(t, "stored=100 huffman=0 s2=200 zstd=300", adaptiveMixString(st))
	assert.Equal(t, "stored=0 huffman=0 s2=0 zstd=0", adaptiveMixString(compress.Stats{}))
}

// The sender logs this line (debug level) so benchmarks can see which codecs
// were really chosen. Its numbers must add up to the raw bytes sent.
func TestAdaptiveMixMatchesRealTransfer(t *testing.T) {
	content := mixedContent(2<<20, 0)
	sender, _, received := adaptiveTransfer(t, content, nil)
	require.Equal(t, len(content), len(received))

	st := sender.CompressionStats()
	require.NotZero(t, st.RawBytes)
	mix := adaptiveMixString(st)
	var sum int64
	for _, f := range strings.Fields(mix) {
		var name string
		var n int64
		_, err := fmtSscanMix(f, &name, &n)
		require.NoError(t, err, f)
		sum += n
	}
	assert.Equal(t, st.RawBytes, sum, "mix %q must add up to the raw bytes", mix)
}

func fmtSscanMix(s string, name *string, n *int64) (int, error) {
	i := strings.IndexByte(s, '=')
	if i < 0 {
		return 0, assert.AnError
	}
	*name = s[:i]
	var v int64
	for _, c := range s[i+1:] {
		if c < '0' || c > '9' {
			return 0, assert.AnError
		}
		v = v*10 + int64(c-'0')
	}
	*n = v
	return 2, nil
}
