package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/schollz/croc/v11/src/compress"
	"github.com/schollz/croc/v11/src/croc"
	"github.com/schollz/croc/v11/src/models"
)

// eventMonitor carries a monitorEvent to the frontend every poll interval
// while a transfer runs, plus one final event when it ends.
const eventMonitor = "monitor:snapshot"

const monitorPollInterval = 250 * time.Millisecond

// maxReportDecisions bounds the decision log kept in a report.
const maxReportDecisions = 5000

type monitorEvent struct {
	croc.MonitorSnapshot
	ElapsedMs int64 `json:"elapsedMs"`
	Final     bool  `json:"final"`
}

// chunkStats aggregates every chunk the monitor reported, including the ones
// that scrolled out of the live ring.
type chunkStats struct {
	Count       int64            `json:"count"`
	RawBytes    int64            `json:"rawBytes"`
	WireBytes   int64            `json:"wireBytes"`
	PerCodec    map[string]int64 `json:"perCodec"`
	EntropyHist [16]int          `json:"entropyHist"` // bins of 0.5 bit over [0, 8]; unmeasured chunks counted in bin 0 and in Unmeasured
	Unmeasured  int64            `json:"unmeasuredEntropy"`
	RatioHist   [11]int          `json:"ratioHist"` // wire/raw in bins of 0.1, last bin ≥ 1.0
	CompressUs  int64            `json:"compressUs"`
	SendUs      int64            `json:"sendUs"`
	DecodeUs    int64            `json:"decodeUs"`
	Missed      int64            `json:"missed"` // chunks dropped from the ring between polls
}

func (s *chunkStats) add(r croc.ChunkRecord) {
	s.Count++
	s.RawBytes += int64(r.Raw)
	s.WireBytes += int64(r.Wire)
	if s.PerCodec == nil {
		s.PerCodec = map[string]int64{}
	}
	s.PerCodec[r.Codec]++
	if r.Entropy < 0 {
		s.Unmeasured++
		s.EntropyHist[0]++ // keep the histogram total equal to Count
	} else {
		s.EntropyHist[min(15, int(r.Entropy*2))]++
	}
	if r.Raw > 0 {
		s.RatioHist[min(10, int(float64(r.Wire)/float64(r.Raw)*10))]++
	}
	s.CompressUs += r.CompressUs
	s.SendUs += r.SendUs
	s.DecodeUs += r.DecodeUs
}

// monitorReport is everything the monitor saw during one transfer.
type monitorReport struct {
	Side       string                `json:"side"`
	StartedAt  time.Time             `json:"startedAt"`
	EndedAt    time.Time             `json:"endedAt,omitempty"`
	Stages     []croc.Stage          `json:"stages"`
	Conns      []croc.ConnStats      `json:"conns"`
	Decisions  []compress.Decision   `json:"decisions"`
	Controller *compress.Explanation `json:"controller,omitempty"`
	Security   croc.SecurityInfo     `json:"security"`
	Features   map[string]bool       `json:"features"`
	Chunks     chunkStats            `json:"chunks"`
	TraceFile  string                `json:"traceFile,omitempty"`
	Techniques croc.Technique        `json:"techniques"`
	Series     []seriesPoint         `json:"series,omitempty"`
}

// maxSeriesPoints caps a run's speed series (one point per poll, thinned).
const maxSeriesPoints = 240

// appendSeries adds a point; past the cap every second point is dropped so
// the series keeps both ends and its shape.
func appendSeries(s []seriesPoint, p seriesPoint) []seriesPoint {
	s = append(s, p)
	if len(s) <= maxSeriesPoints {
		return s
	}
	out := s[:0:0]
	for i, q := range s {
		if i%2 == 0 || i == len(s)-1 {
			out = append(out, q)
		}
	}
	return out
}

// addSeriesPoint records the speed since the previous poll, with time
// measured from when data started to flow (not from connection time), so runs
// line up on one axis. A stall shows as zero speed. Caller holds p.mu.
func (p *monitorPoller) addSeriesPoint(final bool) {
	now := time.Now()
	raw, wire := p.report.Chunks.RawBytes, p.report.Chunks.WireBytes
	if !p.seriesOn {
		if raw == 0 { // still connecting or waiting for the peer: the origin keeps moving
			p.lastPollAt, p.dataStart = now, now
			return
		}
		p.seriesOn = true
		if p.dataStart.IsZero() {
			p.dataStart = p.start
		}
	}
	dt := now.Sub(p.lastPollAt).Seconds()
	grew := raw > p.lastRaw
	if dt > 0 && (grew || !final) { // the closing poll adds nothing unless data arrived
		pt := seriesPoint{T: now.Sub(p.dataStart).Milliseconds()}
		if grew {
			pt.Eff, pt.Wire = float64(raw-p.lastRaw)/dt, float64(wire-p.lastWire)/dt
		}
		p.report.Series = appendSeries(p.report.Series, pt)
	}
	p.lastPollAt, p.lastRaw, p.lastWire = now, raw, wire
}

// monitorPoller polls a client's monitor and forwards snapshots.
type monitorPoller struct {
	snap    func(sinceChunk, sinceDecision int64) croc.MonitorSnapshot
	emit    func(string, interface{})
	logLine func(string)
	start   time.Time
	stop    chan struct{}
	done    chan struct{}

	mu           sync.Mutex
	lastChunk    int64
	lastDecision int64
	report       monitorReport
	finished     bool
	pending      *compress.Decision // entropy event whose log line waits for its final count
	lastPollAt   time.Time
	lastRaw      int64
	lastWire     int64
	dataStart    time.Time // the series time origin: when data started to flow
	seriesOn     bool
	log          *evidenceLog // every chunk and decision of this send, for paging
}

func startMonitorPoller(snap func(int64, int64) croc.MonitorSnapshot, emit func(string, interface{}),
	logLine func(string), interval time.Duration) *monitorPoller {
	p := &monitorPoller{snap: snap, emit: emit, logLine: logLine, start: time.Now(),
		stop: make(chan struct{}), done: make(chan struct{}), log: newEvidenceLog(maxLogChunks, maxLogDecisions)}
	p.report.StartedAt = p.start
	p.lastPollAt = p.start // the first speed point is measured from the start
	go func() {
		defer close(p.done)
		t := time.NewTicker(interval)
		defer t.Stop()
		for {
			select {
			case <-p.stop:
				return
			case <-t.C:
				p.poll(false)
			}
		}
	}()
	return p
}

func (p *monitorPoller) poll(final bool) {
	p.mu.Lock()
	since := p.lastDecision
	if p.pending != nil && since > 0 {
		since-- // the last event is a merged entropy run: fetch it again with its new count
	}
	s := p.snap(p.lastChunk, since)
	for _, r := range s.Chunks {
		if r.Seq > p.lastChunk {
			p.report.Chunks.add(r)
				if s.Side != "receive" {
					p.log.addChunk(r)
				}
			p.lastChunk = r.Seq
		}
	}
	p.report.Chunks.Missed += s.DroppedChunks // chunks that left the ring before this poll
	if s.Side != "receive" {
		p.log.addMissedChunks(s.DroppedChunks)
	}
	p.addSeriesPoint(final)
	if s.LastChunkSeq > p.lastChunk {
		p.lastChunk = s.LastChunkSeq
	}
	var lines []string
	flush := func() {
		if p.pending != nil {
			lines = append(lines, formatDecision(*p.pending))
			p.pending = nil
		}
	}
	for _, d := range s.Decisions {
		switch {
		case d.Seq == p.lastDecision && d.Kind == "entropy": // merged event grew
			if n := len(p.report.Decisions); n > 0 && p.report.Decisions[n-1].Seq == d.Seq {
				p.report.Decisions[n-1] = d
			}
			dd := d
			p.pending = &dd
		case d.Seq > p.lastDecision:
			flush()
			p.lastDecision = d.Seq
				if s.Side != "receive" {
					p.log.addDecision(d)
				}
			if len(p.report.Decisions) < maxReportDecisions {
				p.report.Decisions = append(p.report.Decisions, d)
			}
			if d.Kind == "entropy" {
				dd := d
				p.pending = &dd // its count may still grow: logged when the run ends
			} else {
				lines = append(lines, formatDecision(d))
			}
		}
	}
	if final {
		flush()
	}
	if s.Side != "" {
		p.report.Side = s.Side
	}
	p.report.Stages, p.report.Conns = s.Stages, s.Conns
	if s.Controller != nil {
		p.report.Controller = s.Controller
	}
	p.report.Security, p.report.Features = s.Security, s.Features
	p.report.Techniques = s.Techniques
	p.mu.Unlock()

	for _, l := range lines {
		if p.logLine != nil {
			p.logLine(l)
		}
	}
	if p.emit != nil {
		p.emit(eventMonitor, monitorEvent{MonitorSnapshot: s, ElapsedMs: time.Since(p.start).Milliseconds(), Final: final})
	}
}

// finish stops polling, takes the final snapshot and returns the report.
func (p *monitorPoller) finish() monitorReport {
	p.mu.Lock()
	already := p.finished
	p.finished = true
	p.mu.Unlock()
	if !already {
		close(p.stop)
		<-p.done
		p.poll(true)
	}
	return p.current(true)
}

// current returns a copy of the report so far.
func (p *monitorPoller) current(ended bool) monitorReport {
	p.mu.Lock()
	defer p.mu.Unlock()
	r := p.report
	r.Decisions = append([]compress.Decision(nil), p.report.Decisions...)
	// maps are shared by a shallow copy; the caller marshals outside the lock
	r.Chunks.PerCodec = make(map[string]int64, len(p.report.Chunks.PerCodec))
	for k, v := range p.report.Chunks.PerCodec {
		r.Chunks.PerCodec[k] = v
	}
	r.Features = make(map[string]bool, len(p.report.Features))
	for k, v := range p.report.Features {
		r.Features[k] = v
	}
	r.Series = append([]seriesPoint(nil), p.report.Series...)
	r.Stages = append([]croc.Stage(nil), p.report.Stages...)
	r.Conns = append([]croc.ConnStats(nil), p.report.Conns...)
	if ended && r.EndedAt.IsZero() {
		r.EndedAt = time.Now()
		p.report.EndedAt = r.EndedAt
	}
	return r
}

func rate(bps float64) string {
	switch {
	case bps >= 1e6:
		return fmt.Sprintf("%.2f MB/s", bps/1e6)
	case bps >= 1e3:
		return fmt.Sprintf("%.1f KB/s", bps/1e3)
	default:
		return fmt.Sprintf("%.0f B/s", bps)
	}
}

// costs renders a cost map as "zstd 0.41 µs/B · s2 0.62 µs/B", cheapest first.
func costs(m map[string]float64) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool { return m[keys[i]] < m[keys[j]] })
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s %.3f µs/B", k, m[k]*1e6))
	}
	return strings.Join(parts, " · ")
}

// formatDecision renders one controller decision as a log line.
func formatDecision(d compress.Decision) string {
	switch d.Kind {
	case "switch":
		from := d.From
		if from == "" {
			from = "bắt đầu"
		}
		return fmt.Sprintf("[switch] #%d %s → %s · gửi thô %.3f µs/B · %s · link %s",
			d.Chunk, from, d.To, d.StoredCost*1e6, costs(d.Costs), rate(d.Link))
	case "start":
		return fmt.Sprintf("[start] #%d chưa có số đo link: chunk đầu dùng %s", d.Chunk, d.To)
	case "measure-result", "refresh-result":
		return fmt.Sprintf("[%s] #%d %s: tỉ lệ nén %.2f · tốc độ nén %.0f MB/s · %s", d.Kind, d.Chunk, d.To, d.Ratio, d.Speed/1e6, costs(d.Costs))
	case "measure":
		return fmt.Sprintf("[measure] #%d đo lần đầu codec %s", d.Chunk, d.To)
	case "probe":
		return fmt.Sprintf("[probe] #%d thử codec %s khi đang gửi thô (chu kỳ ×%d)", d.Chunk, d.To, d.ProbeMult)
	case "probe-result":
		verdict := "không có lợi → thử thưa dần"
		if d.Gain {
			verdict = "nén có lợi → quay lại nén"
		}
		return fmt.Sprintf("[probe-result] #%d %s: %s · chu kỳ kế tiếp ×%d · %s", d.Chunk, d.To, verdict, d.ProbeMult, costs(d.Costs))
	case "entropy":
		return fmt.Sprintf("[entropy] #%d %d chunk gửi thô, không thử nén · entropy trung bình %.3f bit/B", d.Chunk, d.Count, d.Entropy)
	case "jump":
		return fmt.Sprintf("[jump] #%d %s tỉ lệ nén %.2f → %.2f: dữ liệu đã đổi, đo lại các codec khác", d.Chunk, d.To, d.OldRatio, d.NewRatio)
	case "refresh":
		return fmt.Sprintf("[refresh] #%d đo lại codec %s (đang chọn %s)", d.Chunk, d.To, d.From)
	case "link":
		change := 0.0
		if d.PrevLink > 0 {
			change = (d.Link/d.PrevLink - 1) * 100
		}
		return fmt.Sprintf("[link] #%d ước lượng %s → %s (%+.0f%%)", d.Chunk, rate(d.PrevLink), rate(d.Link), change)
	}
	return fmt.Sprintf("[%s] #%d", d.Kind, d.Chunk)
}

// --- bound methods ---

// GetMonitorReport returns the running transfer's report, or the last one.
func (a *App) GetMonitorReport() *monitorReport {
	a.tm.mu.Lock()
	p, last := a.tm.poller, a.tm.lastReport
	a.tm.mu.Unlock()
	if p != nil {
		r := p.current(false)
		return &r
	}
	return last
}

func (a *App) exportDir() (string, error) {
	a.settingsMu.Lock()
	dir := a.settings.DownloadDir
	a.settingsMu.Unlock()
	if dir == "" {
		var err error
		if dir, err = a.GetDefaultDownloadDir(); err != nil {
			return "", err
		}
	}
	return dir, os.MkdirAll(dir, 0o755)
}

// ExportMonitorReport writes the current or last monitor report as JSON to
// the download folder and returns the file path.
func (a *App) ExportMonitorReport() (string, error) {
	rep := a.GetMonitorReport()
	if rep == nil {
		return "", fmt.Errorf("no transfer has been monitored yet")
	}
	dir, err := a.exportDir()
	if err != nil {
		return "", err
	}
	b, err := json.MarshalIndent(rep, "", "  ")
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, fmt.Sprintf("croc-monitor-%s.json", time.Now().Format("20060102-150405")))
	return path, os.WriteFile(path, b, 0o644)
}

// ExportLogs writes the in-app log as text to the download folder.
func (a *App) ExportLogs() (string, error) {
	dir, err := a.exportDir()
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	for _, e := range a.lm.list() {
		fmt.Fprintf(&sb, "%s %-5s %-10s %s\n", e.Time.Format("2006-01-02 15:04:05.000"), e.Level, e.Source, e.Message)
	}
	path := filepath.Join(dir, fmt.Sprintf("croc-desktop-%s.log", time.Now().Format("20060102-150405")))
	return path, os.WriteFile(path, []byte(sb.String()), 0o644)
}

type controllerFacts struct {
	Config     compress.Config `json:"config"`
	Candidates []string        `json:"candidates"`
}

// GetControllerConfig returns the controller parameters croc uses (the
// defaults, plus zstd-best when the peer negotiates feature v2).
func (a *App) GetControllerConfig() controllerFacts {
	cfg := compress.DefaultConfig()
	f := controllerFacts{Config: cfg}
	for _, k := range append(cfg.Candidates, compress.CodecZstdBest) {
		f.Candidates = append(f.Candidates, k.String())
	}
	return f
}

type protocolFacts struct {
	ChunkBytes      int      `json:"chunkBytes"`
	PositionBytes   int      `json:"positionBytes"`
	FrameHeader     int      `json:"frameHeaderBytes"`
	DataConnections int      `json:"dataConnections"`
	PAKE            string   `json:"pake"`
	KDF             string   `json:"kdf"`
	KeyConfirm      string   `json:"keyConfirm"`
	Cipher          string   `json:"cipher"`
	KeyBits         int      `json:"keyBits"`
	Codecs          []string `json:"codecs"`
	Features        []string `json:"features"`
	MaxLinkRate     float64  `json:"maxLinkRate"`
}

// GetProtocolFacts returns the protocol constants the explainer shows.
func (a *App) GetProtocolFacts() protocolFacts {
	return protocolFacts{
		ChunkBytes: models.TCP_BUFFER_SIZE / 2, PositionBytes: 8, FrameHeader: 1, DataConnections: 4,
		PAKE: "PAKE (password-authenticated key exchange)", KDF: "HKDF-SHA256 over the PAKE transcript",
		KeyConfirm: "HMAC-SHA256", Cipher: "AES-256-GCM", KeyBits: 256,
		Codecs:      []string{"stored", "s2", "huffman", "zstd", "zstd-best"},
		Features:    []string{"adaptive-chunk-compression-v1", "adaptive-chunk-compression-v2"},
		MaxLinkRate: compress.DefaultConfig().MaxLinkRate,
	}
}

// applyMonitorOptions turns on the client monitor for GUI transfers and, when
// the setting is on, points the chunk trace at a file in the download folder.
func (a *App) applyMonitorOptions(opts *croc.Options) {
	opts.Monitor = true
	a.settingsMu.Lock()
	trace := a.settings.TraceChunks
	a.settingsMu.Unlock()
	path := ""
	if trace {
		if dir, err := a.exportDir(); err == nil {
			role := "receive"
			if opts.IsSender {
				role = "send"
			}
			path = filepath.Join(dir, fmt.Sprintf("croc-trace-%s-%s.csv", role, time.Now().Format("20060102-150405")))
		}
	}
	opts.TraceFile = path
	a.tm.setTraceFile(path)
	a.settingsMu.Lock()
	limit := a.settings.ThrottleUpload
	a.settingsMu.Unlock()
	a.tm.setRateLimit(parseThrottleMbps(limit))
	// croc keeps only one of the two relay fields when the other is custom
	relay := opts.RelayAddress
	if relay == "" {
		relay = opts.RelayAddress6
	}
	a.tm.setRelay(relay)
}

type techniquePreset struct {
	ID   string         `json:"id"`
	Name string         `json:"name"`
	Desc string         `json:"desc"`
	Tech croc.Technique `json:"tech"`
}

// GetTechniquePresets returns the ready-made technique selections.
func (a *App) GetTechniquePresets() []techniquePreset { return techniquePresetList() }

func techniquePresetList() []techniquePreset {
	opt := croc.DefaultTechnique()
	orig := croc.Technique{} // everything off: croc's own whole-file compression
	s2 := opt
	s2.ZstdBest = false
	return []techniquePreset{
		{"toi-uu", "Tối ưu (mặc định)", "Nén thích ứng theo chunk, kiểm tra entropy, thử nén thưa dần, zstd mạnh.", opt},
		{"croc-goc", "croc gốc", "Cách nén nguyên file của croc, không dùng bộ điều khiển.", orig},
		{"chi-s2", "Chỉ S2 (nhẹ CPU)", "Nén thích ứng nhưng không dùng zstd mạnh.", s2},
	}
}

// GetLastTechnique returns the techniques chosen last time (defaults at first).
func (a *App) GetLastTechnique() croc.Technique {
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()
	if a.settings.Technique != nil {
		return *a.settings.Technique
	}
	return croc.DefaultTechnique()
}

func (a *App) rememberTechnique(t croc.Technique) {
	a.settingsMu.Lock()
	a.settings.Technique = &t
	s := a.settings
	a.settingsMu.Unlock()
	_ = saveSettings(s) // a failed save only loses the convenience
}
