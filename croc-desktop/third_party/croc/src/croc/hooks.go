package croc

import (
	"path"
	"sync"

	"github.com/schollz/croc/v11/src/compress"
	"github.com/schollz/croc/v11/src/models"
	"github.com/schollz/croc/v11/src/utils"
	"github.com/schollz/progressbar/v3"
)

// Hooks bridges an embedded client to a GUI. Install before Send or Receive;
// callbacks may run on transfer goroutines. Nil callbacks retain CLI behavior.
// Receive metadata is validated before any acceptance callback is invoked.
type Hooks struct {
	OnProgress          func(ProgressEvent)
	OnStateChange       func(string)
	OnAcceptRequest     func(AcceptRequest) bool
	OnOverwriteRequest  func(path string, resumePct float64) bool
	OnConfirmSendToPeer func(machineID string) bool
	// OnText receives the validated text instead of printing it to stdout.
	// Croc still owns and removes the temporary receive file.
	OnText func(string)
}

type ProgressEvent struct {
	Filename   string `json:"filename"`
	BytesDone  int64  `json:"bytesDone"`
	BytesTotal int64  `json:"bytesTotal"`
	FilesDone  int    `json:"filesDone"`
	FilesTotal int    `json:"filesTotal"`
	// Adaptive compression stats (sender side; absent when not in use).
	RawBytes  int64            `json:"rawBytes,omitempty"`
	WireBytes int64            `json:"wireBytes,omitempty"`
	CodecMix  map[string]int64 `json:"codecMix,omitempty"` // raw bytes per codec name
	// Side is "send" or "receive" when the stats above are present.
	Side string `json:"side,omitempty"`
	// Sender-only controller details.
	LinkRate     float64 `json:"linkRate,omitempty"` // estimated link bytes/s
	EntropySkips int64   `json:"entropySkips,omitempty"`
	Probes       int64   `json:"probes,omitempty"`
}

// receiveStats counts decoded adaptive frames on the receiving side. Data
// connections decode concurrently, so it is guarded by its own mutex.
type receiveStats struct {
	mu        sync.Mutex
	raw, wire int64
	perCodec  map[compress.Codec]int64
}

func (r *receiveStats) add(codec compress.Codec, raw, wire int64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.perCodec == nil {
		r.perCodec = map[compress.Codec]int64{}
	}
	r.raw += raw
	r.wire += wire
	r.perCodec[codec] += raw
}

// ReceiveCompressionStats returns what the receiver decoded from adaptive
// frames: file bytes, frame bytes and file bytes per codec. Zero when no
// adaptive frame arrived (stock sender, compression off).
func (c *Client) ReceiveCompressionStats() compress.Stats {
	r := &c.recvStats
	r.mu.Lock()
	defer r.mu.Unlock()
	s := compress.Stats{RawBytes: r.raw, WireBytes: r.wire, PerCodec: make(map[compress.Codec]int64, len(r.perCodec))}
	for k, v := range r.perCodec {
		s.PerCodec[k] = v
	}
	return s
}

// withCompressionStats adds the adaptive compression totals to a progress event.
func (c *Client) withCompressionStats(e ProgressEvent) ProgressEvent {
	var s compress.Stats
	switch {
	case c.compressionController != nil:
		s = c.compressionController.Stats()
		e.Side = "send"
		e.LinkRate, e.EntropySkips, e.Probes = s.LinkRate, s.EntropySkips, s.Probes
	default:
		s = c.ReceiveCompressionStats()
		e.Side = "receive"
	}
	if s.RawBytes == 0 {
		return ProgressEvent{Filename: e.Filename, BytesDone: e.BytesDone, BytesTotal: e.BytesTotal,
			FilesDone: e.FilesDone, FilesTotal: e.FilesTotal}
	}
	e.RawBytes, e.WireBytes = s.RawBytes, s.WireBytes
	e.CodecMix = make(map[string]int64, len(s.PerCodec))
	for codec, raw := range s.PerCodec {
		e.CodecMix[codec.String()] = raw
	}
	return e
}

type AcceptRequest struct {
	Files        []FileInfo
	TotalSize    int64
	TotalFolders int
	SenderID     string
	IsText       bool
}

func (c *Client) SetHooks(h *Hooks) { c.hooks = h }

func (c *Client) emitState(state string) {
	c.mon.stage(state, "")
	if c.hooks != nil && c.hooks.OnStateChange != nil {
		c.hooks.OnStateChange(state)
	}
}

// Snapshot metadata when the control loop installs a bar. Data workers must
// not read the control loop's mutable file index or completion map.
func (c *Client) progressMetadata() ProgressEvent {
	event := ProgressEvent{FilesDone: c.FilesToTransferCurrentNum, FilesTotal: len(c.FilesToTransfer)}
	if i := c.FilesToTransferCurrentNum; i >= 0 && i < len(c.FilesToTransfer) {
		event.Filename = c.FilesToTransfer[i].Name
		event.BytesTotal = c.FilesToTransfer[i].Size
	}
	return event
}

func (c *Client) emitProgress(bar *progressbar.ProgressBar) {
	if c.hooks == nil || c.hooks.OnProgress == nil || bar == nil {
		return
	}
	c.barMu.RLock()
	event, current := c.guiProgress, c.bar == bar
	c.barMu.RUnlock()
	if !current {
		return
	}
	event.BytesDone = int64(bar.State().CurrentBytes)
	c.hooks.OnProgress(c.withCompressionStats(event))
}

func (c *Client) askReceiveOverwrite(fileInfo FileInfo, resumable bool) (bool, error) {
	if c.hooks == nil || c.hooks.OnOverwriteRequest == nil {
		return askReceiveOverwrite(c.clientContext(), fileInfo, resumable)
	}
	percent := float64(100)
	destination := path.Join(fileInfo.FolderRemote, fileInfo.Name)
	if resumable {
		ranges := utils.MissingChunks(destination, fileInfo.Size, models.TCP_BUFFER_SIZE/2)
		missing := utils.ChunkRangesBytes(ranges, fileInfo.Size, models.TCP_BUFFER_SIZE/2)
		percent = 100 - float64(missing)/float64(fileInfo.Size)*100
	}
	accepted := c.hooks.OnOverwriteRequest(destination, percent)
	return accepted, c.clientContext().Err()
}
