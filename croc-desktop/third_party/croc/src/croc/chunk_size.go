package croc

import "github.com/schollz/croc/v11/src/models"

const (
	defaultChunkSize = models.TCP_BUFFER_SIZE / 2 // 32 KiB (original croc)
	minChunkSize     = 16 * 1024                  // 16 KiB
	maxChunkSize     = 1024 * 1024                // 1 MiB
)

// chunkSize returns the effective data chunk payload size for this client.
// Both sender and receiver must agree on it (defaults to 32 KiB when unset).
func (c *Client) chunkSize() int {
	if c == nil || c.Options.ChunkSize <= 0 {
		return defaultChunkSize
	}
	cs := c.Options.ChunkSize
	if cs < minChunkSize {
		return minChunkSize
	}
	if cs > maxChunkSize {
		return maxChunkSize
	}
	return cs
}

func (c *Client) maxDecompressedChunkSize() int {
	return c.chunkSize() + 8
}
