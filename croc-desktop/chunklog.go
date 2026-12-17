package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/schollz/croc/v11/src/compress"
	"github.com/schollz/croc/v11/src/croc"
)

// The process log keeps every chunk (compact) and every controller decision of
// the current send, so the UI can page through all of them. The live ring in
// croc only holds the last 2000 chunks and 512 decisions.
const (
	maxLogChunks    = 1_000_000
	maxLogDecisions = 200_000
	maxLogPage      = 500
)

// chunkEntry is the compact stored form of one chunk (~32 bytes).
type chunkEntry struct {
	seq    int64
	raw    int32
	wire   int32
	ent    float32
	encUs  int32
	sendUs int32
	codec  uint8 // index into evidenceLog.codecs
}

type ChunkLogRow struct {
	Seq     int64   `json:"seq"`
	Codec   string  `json:"codec"`
	Raw     int     `json:"raw"`
	Wire    int     `json:"wire"`
	Entropy float64 `json:"entropy"` // -1 when not measured
	EncUs   int64   `json:"encUs"`
	SendUs  int64   `json:"sendUs"`
	// DecisionSeq is the seq of the start/switch decision in force when this
	// chunk was chosen (0 if none). Tag is "", "measure", "probe", "refresh"
	// or "entropy". Both are derived from the decision log on read.
	DecisionSeq int64  `json:"decisionSeq"`
	Tag         string `json:"tag"`
}

type TerminalLine struct {
	Seq   int64  `json:"seq"`
	AtMs  int64  `json:"atMs"`
	Kind  string `json:"kind"`
	Chunk int64  `json:"chunk"`
	Text  string `json:"text"`
}

type DecisionTerminalPageResult struct {
	Total     int64          `json:"total"`
	Filtered  int64          `json:"filtered"`
	Offset    int            `json:"offset"`
	Lines     []TerminalLine `json:"lines"`
	Dropped   int64          `json:"dropped"`
	Truncated bool           `json:"truncated"`
	Active    bool           `json:"active"`
}

// DecisionLookup is the bound result of DecisionBySeq (Wails has no tuples).
type DecisionLookup struct {
	Found    bool              `json:"found"`
	Decision compress.Decision `json:"decision"`
}

type chooser struct{ chunk, seq int64 }

type ChunkLogPageResult struct {
	Total     int64         `json:"total"`
	Filtered  int64         `json:"filtered"`
	Offset    int           `json:"offset"`
	Rows      []ChunkLogRow `json:"rows"`
	Dropped   int64         `json:"dropped"`
	Truncated bool          `json:"truncated"`
	Active    bool          `json:"active"`
}

type DecisionLogPageResult struct {
	Total     int64               `json:"total"`
	Filtered  int64               `json:"filtered"`
	Offset    int                 `json:"offset"`
	Rows      []compress.Decision `json:"rows"`
	Dropped   int64               `json:"dropped"`
	Truncated bool                `json:"truncated"`
}

// evidenceLog is safe for one writer (the poller) and many readers (the UI).
type evidenceLog struct {
	mu       sync.RWMutex
	capC     int
	capD     int
	chunks   []chunkEntry // circular once len == capC
	cStart   int
	cBase    int64 // chunks that fell off the front (absolute index of chunks[cStart])
	cMissed  int64 // chunks that left croc's ring before the poller saw them
	codecs   []string
	decs     []compress.Decision
	dStart   int
	dBase    int64
	dGap     int64 // decisions never seen (ring overrun between polls)
	lastDSeq int64
	choosers []chooser // start/switch decisions in order, for decisionSeq lookups
}

func newEvidenceLog(capChunks, capDecisions int) *evidenceLog {
	return &evidenceLog{capC: capChunks, capD: capDecisions}
}

func (l *evidenceLog) codecID(name string) uint8 {
	for i, c := range l.codecs {
		if c == name {
			return uint8(i)
		}
	}
	if len(l.codecs) >= 255 {
		return 255 // overflow bucket, rendered as "other"
	}
	l.codecs = append(l.codecs, name)
	return uint8(len(l.codecs) - 1)
}

func clamp32(v int64) int32 {
	if v > 1<<31-1 {
		return 1<<31 - 1
	}
	if v < 0 {
		return 0
	}
	return int32(v)
}

func (l *evidenceLog) addChunk(r croc.ChunkRecord) {
	e := chunkEntry{seq: r.Seq, raw: clamp32(int64(r.Raw)), wire: clamp32(int64(r.Wire)),
		ent: float32(r.Entropy), encUs: clamp32(r.CompressUs), sendUs: clamp32(r.SendUs)}
	l.mu.Lock()
	defer l.mu.Unlock()
	e.codec = l.codecID(r.Codec)
	if len(l.chunks) < l.capC {
		l.chunks = append(l.chunks, e)
		return
	}
	l.chunks[l.cStart] = e
	l.cStart = (l.cStart + 1) % len(l.chunks)
	l.cBase++
}

func (l *evidenceLog) addMissedChunks(n int64) {
	if n <= 0 {
		return
	}
	l.mu.Lock()
	l.cMissed += n
	l.mu.Unlock()
}

// addDecision appends a decision, or replaces the last one when it is the
// same (merged entropy) event that grew.
func (l *evidenceLog) addDecision(d compress.Decision) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if n := len(l.decs); n > 0 && l.lastDSeq == d.Seq {
		l.decs[(l.dStart+n-1)%n] = d
		return
	}
	if d.Seq > l.lastDSeq+1 {
		l.dGap += d.Seq - l.lastDSeq - 1
	}
	l.lastDSeq = d.Seq
	if d.Kind == "start" || d.Kind == "switch" {
		if len(l.choosers) >= l.capD {
			l.choosers = append(l.choosers[:0], l.choosers[1:]...)
		}
		l.choosers = append(l.choosers, chooser{d.Chunk, d.Seq})
	}
	if len(l.decs) < l.capD {
		l.decs = append(l.decs, d)
		return
	}
	l.decs[l.dStart] = d
	l.dStart = (l.dStart + 1) % len(l.decs)
	l.dBase++
}

func (l *evidenceLog) chunkAt(i int) chunkEntry { return l.chunks[(l.cStart+i)%len(l.chunks)] }

func (l *evidenceLog) row(e chunkEntry) ChunkLogRow {
	name := "other"
	if int(e.codec) < len(l.codecs) {
		name = l.codecs[e.codec]
	}
	r := ChunkLogRow{Seq: e.seq, Codec: name, Raw: int(e.raw), Wire: int(e.wire),
		Entropy: float64(e.ent), EncUs: int64(e.encUs), SendUs: int64(e.sendUs)}
	// last start/switch with chunk <= seq
	i := sort.Search(len(l.choosers), func(i int) bool { return l.choosers[i].chunk > e.seq })
	if i > 0 {
		r.DecisionSeq = l.choosers[i-1].seq
	}
	// a measure/probe/refresh decision made for exactly this chunk
	n := len(l.decs)
	j := sort.Search(n, func(i int) bool { return l.decs[(l.dStart+i)%n].Chunk >= e.seq })
	for ; j < n; j++ {
		d := l.decs[(l.dStart+j)%n]
		if d.Chunk != e.seq {
			break
		}
		if d.Kind == "measure" || d.Kind == "probe" || d.Kind == "refresh" {
			r.Tag = d.Kind
			break
		}
	}
	if r.Tag == "" && name == "stored" && e.ent >= float32(compress.DefaultConfig().EntropySkip) {
		r.Tag = "entropy"
	}
	return r
}

// decisionBySeq finds a decision by seq (decisions are ordered by seq).
func (l *evidenceLog) decisionBySeq(seq int64) (compress.Decision, bool) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	n := len(l.decs)
	i := sort.Search(n, func(i int) bool { return l.decs[(l.dStart+i)%n].Seq >= seq })
	if i < n {
		if d := l.decs[(l.dStart+i)%n]; d.Seq == seq {
			return d, true
		}
	}
	return compress.Decision{}, false
}

func (l *evidenceLog) terminalPage(offset, limit int, kind, query string) DecisionTerminalPageResult {
	offset, limit = clampPage(offset, limit)
	q := strings.ToLower(query)
	l.mu.RLock()
	defer l.mu.RUnlock()
	res := DecisionTerminalPageResult{Total: int64(len(l.decs)), Offset: offset, Lines: []TerminalLine{},
		Dropped: l.dBase + l.dGap}
	res.Truncated = res.Dropped > 0
	skip := offset
	for i := 0; i < len(l.decs); i++ {
		d := l.decs[(l.dStart+i)%len(l.decs)]
		if kind != "" && kind != "all" && d.Kind != kind {
			continue
		}
		text := formatDecision(d)
		if q != "" && !strings.Contains(strings.ToLower(text), q) {
			continue
		}
		res.Filtered++
		if skip > 0 {
			skip--
			continue
		}
		if len(res.Lines) < limit {
			res.Lines = append(res.Lines, TerminalLine{Seq: d.Seq, AtMs: d.AtMs, Kind: d.Kind, Chunk: d.Chunk, Text: text})
		}
	}
	return res
}

func fmtAtMs(ms int64) string {
	if ms < 0 {
		ms = 0
	}
	return fmt.Sprintf("%02d:%02d:%02d.%03d", ms/3600000, ms/60000%60, ms/1000%60, ms%1000)
}

func writeDecisionLog(path string, l *evidenceLog) error {
	return writeCSV(path, func(w *bufio.Writer) {
		for abs := int64(0); ; {
			rows, next := l.decisionBatch(abs, 5000)
			if len(rows) == 0 {
				break
			}
			for _, d := range rows {
				fmt.Fprintf(w, "[%s] %s\n", fmtAtMs(d.AtMs), formatDecision(d))
			}
			abs = next
		}
	})
}

func clampPage(offset, limit int) (int, int) {
	if offset < 0 {
		offset = 0
	}
	if limit < 1 {
		limit = 1
	}
	if limit > maxLogPage {
		limit = maxLogPage
	}
	return offset, limit
}

func (l *evidenceLog) chunkPage(offset, limit int, codec string) ChunkLogPageResult {
	offset, limit = clampPage(offset, limit)
	l.mu.RLock()
	defer l.mu.RUnlock()
	res := ChunkLogPageResult{Total: int64(len(l.chunks)), Offset: offset, Rows: []ChunkLogRow{},
		Dropped: l.cBase + l.cMissed}
	res.Truncated = res.Dropped > 0
	if codec == "" || codec == "all" {
		res.Filtered = res.Total
		for i := offset; i < len(l.chunks) && len(res.Rows) < limit; i++ {
			res.Rows = append(res.Rows, l.row(l.chunkAt(i)))
		}
		return res
	}
	id := -1
	for i, c := range l.codecs {
		if c == codec {
			id = i
		}
	}
	if id < 0 {
		return res
	}
	skip := offset
	for i := 0; i < len(l.chunks); i++ {
		e := l.chunkAt(i)
		if int(e.codec) != id {
			continue
		}
		res.Filtered++
		if skip > 0 {
			skip--
			continue
		}
		if len(res.Rows) < limit {
			res.Rows = append(res.Rows, l.row(e))
		}
	}
	return res
}

func (l *evidenceLog) decisionPage(offset, limit int, kind string) DecisionLogPageResult {
	offset, limit = clampPage(offset, limit)
	l.mu.RLock()
	defer l.mu.RUnlock()
	res := DecisionLogPageResult{Total: int64(len(l.decs)), Offset: offset, Rows: []compress.Decision{},
		Dropped: l.dBase + l.dGap}
	res.Truncated = res.Dropped > 0
	skip := offset
	for i := 0; i < len(l.decs); i++ {
		d := l.decs[(l.dStart+i)%len(l.decs)]
		if kind != "" && kind != "all" && d.Kind != kind {
			continue
		}
		res.Filtered++
		if skip > 0 {
			skip--
			continue
		}
		if len(res.Rows) < limit {
			res.Rows = append(res.Rows, d)
		}
	}
	return res
}

// chunkBatch copies up to max chunks starting at absolute index abs (stable
// while the ring rolls) and returns the next absolute index.
func (l *evidenceLog) chunkBatch(abs int64, max int) ([]ChunkLogRow, int64) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if abs < l.cBase {
		abs = l.cBase
	}
	i := int(abs - l.cBase)
	var rows []ChunkLogRow
	for ; i < len(l.chunks) && len(rows) < max; i++ {
		rows = append(rows, l.row(l.chunkAt(i)))
	}
	return rows, l.cBase + int64(i)
}

func (l *evidenceLog) decisionBatch(abs int64, max int) ([]compress.Decision, int64) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if abs < l.dBase {
		abs = l.dBase
	}
	i := int(abs - l.dBase)
	var rows []compress.Decision
	for ; i < len(l.decs) && len(rows) < max; i++ {
		rows = append(rows, l.decs[(l.dStart+i)%len(l.decs)])
	}
	return rows, l.dBase + int64(i)
}

// currentLog returns the latest send's log and whether a transfer is live.
func (a *App) currentLog() (*evidenceLog, bool) {
	a.tm.mu.Lock()
	defer a.tm.mu.Unlock()
	return a.tm.evLog, a.tm.poller != nil
}

// ChunkLogPage returns one page of the full chunk log of the current (or last)
// send. codec "" or "all" disables the filter.
func (a *App) ChunkLogPage(offset int, limit int, codec string) ChunkLogPageResult {
	l, active := a.currentLog()
	if l == nil {
		offset, _ = clampPage(offset, limit)
		return ChunkLogPageResult{Offset: offset, Rows: []ChunkLogRow{}, Active: active}
	}
	r := l.chunkPage(offset, limit, codec)
	r.Active = active
	return r
}

// DecisionLogPage returns one page of the full decision log; kind "" or "all"
// disables the filter.
func (a *App) DecisionLogPage(offset int, limit int, kind string) DecisionLogPageResult {
	l, _ := a.currentLog()
	if l == nil {
		offset, _ = clampPage(offset, limit)
		return DecisionLogPageResult{Offset: offset, Rows: []compress.Decision{}}
	}
	return l.decisionPage(offset, limit, kind)
}

// DecisionBySeq returns one decision (with its cost table) by seq.
func (a *App) DecisionBySeq(seq int64) DecisionLookup {
	l, _ := a.currentLog()
	if l == nil {
		return DecisionLookup{}
	}
	d, ok := l.decisionBySeq(seq)
	return DecisionLookup{Found: ok, Decision: d}
}

// DecisionTerminalPage returns decisions rendered exactly as in the .log file.
func (a *App) DecisionTerminalPage(offset int, limit int, kind string, query string) DecisionTerminalPageResult {
	l, active := a.currentLog()
	if l == nil {
		offset, _ = clampPage(offset, limit)
		return DecisionTerminalPageResult{Offset: offset, Lines: []TerminalLine{}, Active: active}
	}
	r := l.terminalPage(offset, limit, kind, query)
	r.Active = active
	return r
}

// ExportDecisionLog writes every decision as "[HH:MM:SS.mmm] text" lines.
func (a *App) ExportDecisionLog() (string, error) {
	l, _ := a.currentLog()
	if l == nil {
		return "", fmt.Errorf("no send has been logged yet")
	}
	dir, err := a.exportDir()
	if err != nil {
		return "", err
	}
	path := uniquePath(dir, "croc-decisions-"+time.Now().Format("20060102-150405"), ".log")
	if err := writeDecisionLog(path, l); err != nil {
		return "", err
	}
	return path, nil
}

// uniquePath returns path, or path with a time suffix when it already exists.
func uniquePath(dir, base, ext string) string {
	p := filepath.Join(dir, base+ext)
	for i := 0; ; i++ {
		if _, err := os.Stat(p); os.IsNotExist(err) {
			return p
		}
		p = filepath.Join(dir, fmt.Sprintf("%s-%s-%d%s", base, time.Now().Format("150405.000"), i, ext))
	}
}

// ExportChunkLog streams every stored chunk to a CSV in the download folder
// (and the decisions to a second CSV next to it). It returns the chunk CSV path.
func (a *App) ExportChunkLog() (string, error) {
	l, _ := a.currentLog()
	if l == nil {
		return "", fmt.Errorf("no send has been logged yet")
	}
	dir, err := a.exportDir()
	if err != nil {
		return "", err
	}
	stamp := time.Now().Format("20060102-150405")
	path := uniquePath(dir, "croc-chunks-"+stamp, ".csv")
	if err := writeCSV(path, func(w *bufio.Writer) {
		fmt.Fprintln(w, "seq,codec,raw_bytes,wire_bytes,entropy,enc_us,send_us")
		for abs := int64(0); ; {
			rows, next := l.chunkBatch(abs, 5000)
			if len(rows) == 0 {
				break
			}
			for _, r := range rows {
				fmt.Fprintf(w, "%d,%s,%d,%d,%.4f,%d,%d\n", r.Seq, r.Codec, r.Raw, r.Wire, r.Entropy, r.EncUs, r.SendUs)
			}
			abs = next
		}
	}); err != nil {
		return "", err
	}
	dpath := uniquePath(dir, "croc-decisions-"+stamp, ".csv")
	err = writeCSV(dpath, func(w *bufio.Writer) {
		fmt.Fprintln(w, "kind,chunk,from,to,link,seq,description")
		for abs := int64(0); ; {
			rows, next := l.decisionBatch(abs, 5000)
			if len(rows) == 0 {
				break
			}
			for _, d := range rows {
				fmt.Fprintf(w, "%s,%d,%s,%s,%.0f,%d,%s\n", d.Kind, d.Chunk, csvField(d.From), csvField(d.To), d.Link, d.Seq, csvField(formatDecision(d)))
			}
			abs = next
		}
	})
	return path, err
}

func csvField(s string) string {
	if strings.ContainsAny(s, ",\"\n") {
		return `"` + strings.ReplaceAll(s, `"`, `""`) + `"`
	}
	return s
}

func writeCSV(path string, fill func(*bufio.Writer)) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	w := bufio.NewWriterSize(f, 1<<16)
	fill(w)
	if err := w.Flush(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
