package croc

import (
	"bufio"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/schollz/croc/v11/src/compress"
	"github.com/schollz/croc/v11/src/message"
	"github.com/schollz/croc/v11/src/models"
)

// Monitor records what a transfer does so a GUI can show it: per-connection
// counters, the most recent chunks, protocol stages and security facts. It
// is off unless Options.Monitor is set; every method is nil-safe and cheap
// (one short mutex section per chunk, no allocation beyond the record).

const (
	monitorConns     = 8    // data connections tracked (croc uses 4)
	monitorChunkRing = 2000 // most recent chunks kept for the inspector
)

// traceCap bounds the optional per-chunk CSV trace (a var so tests can lower it).
var traceCap int64 = 50 << 20

// ConnStats are the totals of one data connection.
type ConnStats struct {
	Index     int   `json:"index"`
	Bytes     int64 `json:"bytes"`  // encrypted bytes sent or received
	Chunks    int64 `json:"chunks"` // data chunks
	SendNanos int64 `json:"sendNanos"`
	LastNanos int64 `json:"lastNanos"` // unix nanos of the last chunk
}

// ChunkRecord is one data chunk as it crossed a connection.
type ChunkRecord struct {
	Seq        int64   `json:"seq"`
	Conn       int     `json:"conn"`
	Pos        int64   `json:"pos"`
	Codec      string  `json:"codec"` // adaptive codec, "legacy" (whole-file croc compression) or "none"
	Raw        int     `json:"raw"`   // file bytes
	Wire       int     `json:"wire"`  // encrypted bytes on the connection
	Entropy    float64 `json:"entropy"`
	CompressUs int64   `json:"compressUs"`
	SendUs     int64   `json:"sendUs"`
	DecodeUs   int64   `json:"decodeUs"`
	AtNanos    int64   `json:"atNanos"`
}

// Stage is the first time a protocol step was seen.
type Stage struct {
	Name    string `json:"name"`
	AtNanos int64  `json:"atNanos"`
	Detail  string `json:"detail,omitempty"`
}

// SecurityInfo describes how the session is protected.
type SecurityInfo struct {
	PAKE       string `json:"pake"`
	Curve      string `json:"curve"`
	KDF        string `json:"kdf"`
	KeyConfirm string `json:"keyConfirm"`
	Cipher     string `json:"cipher"`
	KeyBits    int    `json:"keyBits"`
	Hash       string `json:"hash"`
}

// MonitorSnapshot is what MonitorSnapshot returns.
type MonitorSnapshot struct {
	Side             string                `json:"side"`
	Conns            []ConnStats           `json:"conns"`
	Chunks           []ChunkRecord         `json:"chunks"`
	LastChunkSeq     int64                 `json:"lastChunkSeq"`
	DroppedChunks    int64                 `json:"droppedChunks"`
	Stages           []Stage               `json:"stages"`
	Decisions        []compress.Decision   `json:"decisions"`
	DroppedDecisions int64                 `json:"droppedDecisions"`
	Controller       *compress.Explanation `json:"controller,omitempty"`
	Security         SecurityInfo          `json:"security"`
	Features         map[string]bool       `json:"features"`
	ChunkSize        int                   `json:"chunkSize"`
	Techniques       Technique             `json:"techniques"`
}

type connCounter struct {
	bytes, chunks, sendNanos, last atomic.Int64
}

type monitor struct {
	side  string
	conns [monitorConns]connCounter

	mu      sync.Mutex
	ring    []ChunkRecord // circular, len ≤ monitorChunkRing
	next    int           // write index into ring once full
	seq     int64
	stages  []Stage
	keyBits int

	traceMu      sync.Mutex
	tracePath    string
	trace        *bufio.Writer
	traceFile    *os.File
	traceBytes   int64
	traceStopped bool
}

func newMonitor(enabled bool, sender bool, tracePath string) *monitor {
	if !enabled {
		return nil
	}
	side := "receive"
	if sender {
		side = "send"
	}
	return &monitor{side: side, tracePath: tracePath}
}

func (m *monitor) chunk(r ChunkRecord) {
	if m == nil {
		return
	}
	r.AtNanos = time.Now().UnixNano() // one clock read per chunk
	if r.Conn >= 0 && r.Conn < monitorConns {
		cc := &m.conns[r.Conn]
		cc.bytes.Add(int64(r.Wire))
		cc.chunks.Add(1)
		cc.sendNanos.Add(r.SendUs * 1000)
		cc.last.Store(r.AtNanos)
	}
	m.mu.Lock()
	m.seq++
	r.Seq = m.seq
	if len(m.ring) < monitorChunkRing {
		m.ring = append(m.ring, r)
	} else {
		m.ring[m.next] = r
		m.next = (m.next + 1) % monitorChunkRing
	}
	m.mu.Unlock()
	m.traceRow(r)
}

func (m *monitor) stage(name, detail string) {
	if m == nil || name == "" {
		return
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, s := range m.stages {
		if s.Name == name {
			return
		}
	}
	m.stages = append(m.stages, Stage{Name: name, AtNanos: time.Now().UnixNano(), Detail: detail})
}

func (m *monitor) setKeyBits(bits int) {
	if m == nil {
		return
	}
	m.mu.Lock()
	m.keyBits = bits
	m.mu.Unlock()
}

// stageForMessage names the protocol step a received message marks.
func stageForMessage(t message.Type) string {
	switch t {
	case message.TypePAKE:
		return "pake"
	case message.TypePAKEConfirm:
		return "key-confirm"
	case message.TypeExternalIP:
		return "ip-exchange"
	case message.TypeFileInfo, message.TypeFileInfoStart:
		return "file-info"
	case message.TypeRecipientReady:
		return "recipient-ready"
	case message.TypeCloseSender, message.TypeCloseRecipient:
		return "closing"
	case message.TypeFinished:
		return "finished"
	case message.TypeError:
		return "error"
	}
	return ""
}

func (m *monitor) traceRow(r ChunkRecord) {
	if m.tracePath == "" {
		return
	}
	m.traceMu.Lock()
	defer m.traceMu.Unlock()
	if m.traceStopped {
		return
	}
	if m.trace == nil {
		f, err := os.Create(m.tracePath)
		if err != nil {
			m.traceStopped = true
			return
		}
		m.traceFile, m.trace = f, bufio.NewWriter(f)
		n, _ := m.trace.WriteString("seq,conn,pos,codec,raw,wire,entropy,compress_us,send_us,decode_us,at_unix_ns\n")
		m.traceBytes += int64(n)
	}
	line := fmt.Sprintf("%d,%d,%d,%s,%d,%d,%.4f,%d,%d,%d,%d\n",
		r.Seq, r.Conn, r.Pos, r.Codec, r.Raw, r.Wire, r.Entropy, r.CompressUs, r.SendUs, r.DecodeUs, r.AtNanos)
	if m.traceBytes+int64(len(line)) > traceCap {
		note, _ := m.trace.WriteString(fmt.Sprintf("# trace truncated at %d bytes\n", traceCap))
		m.traceBytes += int64(note)
		m.traceStopped = true
		return
	}
	n, _ := m.trace.WriteString(line)
	m.traceBytes += int64(n)
}

func (m *monitor) closeTrace() {
	if m == nil {
		return
	}
	m.traceMu.Lock()
	defer m.traceMu.Unlock()
	if m.trace != nil {
		_ = m.trace.Flush()
		_ = m.traceFile.Close()
		m.trace, m.traceFile = nil, nil
	}
	m.traceStopped = true
}

// chunkPayloadSize is the file bytes carried by one data chunk.
func chunkPayloadSize() int { return models.TCP_BUFFER_SIZE / 2 }

// legacyCodecName names the chunk encoding used without adaptive compression.
func (c *Client) legacyCodecName() string {
	if c.currentFileUsesCompression() {
		return "legacy"
	}
	return "none"
}

// CloseTrace flushes and closes the chunk trace file, if one is being written.
func (c *Client) CloseTrace() { c.mon.closeTrace() }

// MonitorSnapshot returns the monitor state: chunks with Seq > sinceChunk and
// controller decisions with Seq > sinceDecision, plus current totals. Empty
// when Options.Monitor is off. Safe to call while a transfer runs.
func (c *Client) MonitorSnapshot(sinceChunk, sinceDecision int64) MonitorSnapshot {
	m := c.mon
	if m == nil {
		return MonitorSnapshot{}
	}
	s := MonitorSnapshot{Side: m.side, ChunkSize: chunkPayloadSize(), Techniques: c.activeTechniques()}
	for i := range m.conns {
		cc := &m.conns[i]
		if n := cc.chunks.Load(); n > 0 || i < 4 {
			s.Conns = append(s.Conns, ConnStats{Index: i, Bytes: cc.bytes.Load(), Chunks: n,
				SendNanos: cc.sendNanos.Load(), LastNanos: cc.last.Load()})
		}
	}
	m.mu.Lock()
	s.LastChunkSeq = m.seq
	oldest := m.seq - int64(len(m.ring)) + 1
	if sinceChunk < oldest-1 {
		s.DroppedChunks = oldest - 1 - sinceChunk
	}
	for i := 0; i < len(m.ring); i++ {
		r := m.ring[(m.next+i)%len(m.ring)] // oldest first
		if r.Seq > sinceChunk {
			s.Chunks = append(s.Chunks, r)
		}
	}
	s.Stages = append(s.Stages, m.stages...)
	keyBits := m.keyBits
	m.mu.Unlock()

	// the curve the PAKE really used: the receiver chooses it and the sender
	// follows; the hash is the one prepared/negotiated for this transfer
	curve := c.pakeCurve
	if curve == "" {
		curve = c.Options.Curve
	}
	hash := c.preparedHashAlgorithm
	if hash == "" {
		hash = c.Options.HashAlgorithm
	}
	s.Security = SecurityInfo{
		PAKE: "PAKE (password-authenticated key exchange)", Curve: curve,
		KDF: "HKDF-SHA256 over the PAKE transcript", KeyConfirm: "HMAC-SHA256",
		Cipher: "AES-256-GCM", KeyBits: keyBits, Hash: hash,
	}
	s.Features = map[string]bool{
		"adaptive-chunk-compression": c.adaptiveCompression,
		"zstd-best (v2)":             c.adaptiveBest || c.peerAdaptiveBest,
		"legacy-file-compression":    !c.adaptiveCompression && !c.Options.NoCompress,
		"compression-disabled":       c.Options.NoCompress,
	}
	if ctrl := c.compressionController; ctrl != nil {
		e := ctrl.Explain()
		s.Controller = &e
		s.Decisions, s.DroppedDecisions = ctrl.DecisionsSince(sinceDecision)
	}
	return s
}

// activeTechniques is what this side can know about the techniques in use.
// The sender knows its own selection; a receiver only sees what was
// negotiated (adaptive compression, stronger zstd) — the entropy check,
// probe back-off and pipeline model are decided by the sender alone.
func (c *Client) activeTechniques() Technique {
	if c.Options.IsSender {
		return c.Options.technique()
	}
	return Technique{Adaptive: c.adaptiveCompression, ZstdBest: c.adaptiveCompression && c.peerAdaptiveBest}
}
