package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/schollz/croc/v11/src/croc"
)

// connectingBudget is how long a transfer may sit in "connecting" before it is
// ended with an error; a var so tests can shorten it.
var connectingBudget = 90 * time.Second

// events emitted to the frontend
const (
	eventState     = "transfer:state"     // string: connecting | waiting | transferring | cancelled
	eventProgress  = "transfer:progress"  // croc.ProgressEvent
	eventAccept    = "transfer:accept"    // acceptPayload
	eventOverwrite = "transfer:overwrite" // overwritePayload
	eventDone      = "transfer:done"      // donePayload
	eventError     = "transfer:error"     // string
)

type fileEntry struct {
	Name   string `json:"name"`
	Folder string `json:"folder"`
	Size   int64  `json:"size"`
}

type acceptPayload struct {
	Files        []fileEntry `json:"files"`
	TotalSize    int64       `json:"totalSize"`
	TotalFolders int         `json:"totalFolders"`
	SenderID     string      `json:"senderId"`
	IsText       bool        `json:"isText"`
}

type overwritePayload struct {
	Path      string  `json:"path"`
	ResumePct float64 `json:"resumePct"`
}

// receivedFile is a file written to disk by a completed receive; Path is
// absolute, Name is relative to the receive directory.
type receivedFile struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Size int64  `json:"size"`
}

type donePayload struct {
	IsText bool           `json:"isText"`
	Text   string         `json:"text,omitempty"`
	Files  []receivedFile `json:"files,omitempty"`
	// SkippedFiles counts the files of the offer that were NOT received
	// because the user refused to overwrite/resume a same-named file; the
	// transfer still completes, and those files are absent from Files.
	// SkippedNames lists them (paths relative to the receive folder).
	SkippedFiles int      `json:"skippedFiles,omitempty"`
	SkippedNames []string `json:"skippedNames,omitempty"`
}

// transferManager runs at most one croc transfer at a time and bridges the
// croc.Hooks callbacks to Wails frontend events.
type transferManager struct {
	// emit publishes a frontend event; set by setEmit, swappable in tests
	emit func(event string, data interface{})

	mu              sync.Mutex
	running         bool
	cancelRequested bool
	// declined is set when the local user declines an incoming transfer, so
	// finish() reports a cancellation instead of a scary "refused" error
	declined bool
	isSender bool
	// watchdog ends a transfer stuck connecting; timedOut tells finish() so
	watchdog *time.Timer
	timedOut bool
	// endErr is the raw error the latest transfer ended with, so callers and
	// tests can use errors.Is on the typed croc sentinels
	endErr error

	ctx    context.Context
	cancel context.CancelFunc
	// client is the in-flight croc client; its connections are force-closed
	// on cancel so blocked network reads unwind immediately
	client *croc.Client

	acceptChan    chan bool
	overwriteChan chan bool

	receivedText *string
	lastAccept   *acceptPayload
	receiveDir   string
	forceResend  bool // receive same-name, same-size files again instead of skipping them
	overwrite    bool // replace existing files without prompting

	// history records every transfer outcome; send-side metadata below is
	// captured at start since the accept payload only exists on the receiver
	history        *historyManager
	logger         *logManager
	sendFiles      []historyFile
	sendTotalFiles int
	sendTotalSize  int64
	sendText       string

	// data-phase tracking for the history compression summary
	firstProgress time.Time
	lastProgress  *croc.ProgressEvent
	// per file, keyed by its index (FilesDone) so two files with the same
	// name in different folders stay separate: last bytes done, and the
	// bytes already present when the file was first seen (a resume)
	doneFiles  map[int]int64
	startFiles map[int]int64

	// progress events arrive once per 32 KiB chunk; the UI gets at most one
	// per progressInterval, plus every file change and file completion
	lastEmitAt   time.Time
	lastEmitName string
	lastEmitFile int

	// monitor: polls the client while a transfer runs; lastReport keeps the
	// finished transfer's report for export
	poller     *monitorPoller
	evLog      *evidenceLog // every chunk/decision of the latest send, kept after it ends
	lastReport *monitorReport
	traceFile  string

	// runs archives every finished transfer as a benchmark run
	runs      *runStore
	rateLimit float64 // Mbit/s upload limit of the running transfer, 0 = none
	relay     string  // relay address of the running transfer
}

func (t *transferManager) setRateLimit(mbps float64) {
	t.mu.Lock()
	t.rateLimit = mbps
	t.mu.Unlock()
}

func (t *transferManager) rateMbps() float64 {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.rateLimit
}

// setRelay remembers the relay of the running transfer for its run record.
func (t *transferManager) setRelay(addr string) {
	t.mu.Lock()
	t.relay = addr
	t.mu.Unlock()
}

func (t *transferManager) relayAddr() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.relay
}

// setClient records the in-flight client and starts monitoring it.
func (t *transferManager) setClient(cr *croc.Client) {
	t.mu.Lock()
	t.client = cr
	old := t.poller
	t.poller = nil
	t.mu.Unlock()
	if old != nil {
		old.finish()
	}
	if cr == nil {
		return
	}
	p := startMonitorPoller(cr.MonitorSnapshot, t.emitEvent, func(line string) {
		if t.logger != nil {
			t.logger.log(levelInfo, "controller", "%s", line)
		}
	}, monitorPollInterval)
	t.mu.Lock()
	t.poller = p
	t.evLog = p.log // a new send starts a fresh log: nothing leaks between runs
	t.mu.Unlock()
}

// stopMonitor ends monitoring of the finished transfer and keeps its report.
func (t *transferManager) stopMonitor() *monitorReport {
	t.mu.Lock()
	p, cr, trace := t.poller, t.client, t.traceFile
	t.poller = nil
	t.mu.Unlock()
	if p == nil {
		return nil
	}
	rep := p.finish()
	if cr != nil {
		cr.CloseTrace()
	}
	rep.TraceFile = trace
	t.mu.Lock()
	t.lastReport = &rep
	t.mu.Unlock()
	return &rep
}

func (t *transferManager) setTraceFile(path string) {
	t.mu.Lock()
	t.traceFile = path
	t.mu.Unlock()
}

const progressInterval = 150 * time.Millisecond

// resumeThreshold: a file whose first progress event already reports more
// than this was resumed; a fresh file has at most a few 32 KiB chunks done.
const resumeThreshold = 256 << 10

// recordProgress keeps what the history summary needs from a progress event
// and reports whether the event should be forwarded to the frontend.
func (t *transferManager) recordProgress(p croc.ProgressEvent) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	now := time.Now()
	emit := p.Filename != t.lastEmitName || p.FilesDone != t.lastEmitFile ||
		(p.BytesTotal > 0 && p.BytesDone >= p.BytesTotal) ||
		now.Sub(t.lastEmitAt) >= progressInterval
	if emit {
		t.lastEmitAt, t.lastEmitName, t.lastEmitFile = now, p.Filename, p.FilesDone
	}
	if t.firstProgress.IsZero() {
		t.firstProgress = now
	}
	cp := p
	t.lastProgress = &cp
	if t.doneFiles == nil {
		t.doneFiles = map[int]int64{}
		t.startFiles = map[int]int64{}
	}
	if _, seen := t.doneFiles[p.FilesDone]; !seen && p.BytesDone > resumeThreshold {
		t.startFiles[p.FilesDone] = p.BytesDone
	}
	t.doneFiles[p.FilesDone] = p.BytesDone
	return emit
}

// summaryLocked builds the history compression summary. Caller holds t.mu.
func (t *transferManager) summaryLocked(end time.Time) *compressionSummary {
	if t.lastProgress == nil || t.firstProgress.IsZero() {
		return nil
	}
	p := t.lastProgress
	s := &compressionSummary{RawBytes: p.RawBytes, WireBytes: p.WireBytes, Side: p.Side}
	if len(p.CodecMix) > 0 {
		s.CodecMix = make(map[string]int64, len(p.CodecMix))
		for k, v := range p.CodecMix {
			s.CodecMix[k] = v
		}
	}
	var total int64
	for i, b := range t.doneFiles {
		if moved := b - t.startFiles[i]; moved > 0 {
			total += moved
		}
	}
	if p.RawBytes > total {
		total = p.RawBytes
	}
	dur := end.Sub(t.firstProgress)
	if dur <= 0 {
		dur = time.Millisecond
	}
	s.DurationMs = dur.Milliseconds()
	if s.DurationMs == 0 {
		s.DurationMs = 1
	}
	s.BytesPerSec = float64(total) / dur.Seconds()
	return s
}

func newTransferManager() *transferManager {
	return &transferManager{}
}

// setEmit wires the manager to a frontend event publisher.
func (t *transferManager) setEmit(emit func(event string, data interface{})) {
	t.emit = emit
}

func (t *transferManager) emitEvent(event string, data interface{}) {
	if t.emit != nil {
		t.emit(event, data)
	}
}

// tryStart marks a transfer as running and returns its cancellable context.
func (t *transferManager) tryStart(isSender bool) (context.Context, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.running {
		return nil, fmt.Errorf("a transfer is already in progress")
	}
	t.running = true
	t.cancelRequested = false
	t.declined = false
	t.timedOut = false
	t.isSender = isSender
	t.lastAccept = nil
	t.receivedText = nil
	t.client = nil
	t.sendFiles = nil
	t.sendTotalFiles = 0
	t.sendTotalSize = 0
	t.sendText = ""
	t.firstProgress = time.Time{}
	t.lastProgress = nil
	t.doneFiles, t.startFiles = nil, nil
	t.lastEmitAt, t.lastEmitName, t.lastEmitFile = time.Time{}, "", 0
	t.ctx, t.cancel = context.WithCancel(context.Background())
	t.acceptChan = make(chan bool, 1)
	t.overwriteChan = make(chan bool, 1)
	t.armWatchdogLocked()
	if t.logger != nil {
		dir := "receive"
		if isSender {
			dir = "send"
		}
		t.logger.log(levelDebug, "transfer", "transfer started (%s)", dir)
	}
	return t.ctx, nil
}

// armWatchdogLocked (re)starts the connecting timer for the current transfer.
// When it fires while the transfer is still the same one and still running, it
// marks the transfer timed out and cancels it; finish() then reports an error
// instead of a cancellation. A user Cancel that gets there first wins.
func (t *transferManager) armWatchdogLocked() {
	if t.watchdog != nil {
		t.watchdog.Stop()
	}
	ctx := t.ctx
	t.watchdog = time.AfterFunc(connectingBudget, func() {
		t.mu.Lock()
		if !t.running || t.ctx != ctx || t.cancelRequested {
			t.mu.Unlock()
			return
		}
		t.timedOut = true
		cancel := t.cancel
		client := t.client
		t.mu.Unlock()
		if cancel != nil {
			cancel()
		}
		if client != nil {
			client.Cancel()
		}
	})
}

func (t *transferManager) stopWatchdog() {
	t.mu.Lock()
	t.stopWatchdogLocked()
	t.mu.Unlock()
}

func (t *transferManager) stopWatchdogLocked() {
	if t.watchdog != nil {
		t.watchdog.Stop()
		t.watchdog = nil
	}
}

// reset clears the running flag without emitting anything; used when a
// transfer fails before it starts.
func (t *transferManager) reset() {
	t.mu.Lock()
	t.stopWatchdogLocked()
	t.running = false
	if t.cancel != nil {
		t.cancel()
		t.cancel = nil
	}
	p := t.poller
	t.poller = nil
	t.mu.Unlock()
	if p != nil { // a transfer that failed to start must not keep a live monitor
		p.finish()
	}
}

// finish reports the end of a transfer to the frontend and records it in the
// transfer history.
func (t *transferManager) finish(err error) {
	runRep := t.stopMonitor() // final snapshot before the done/error events
	t.mu.Lock()
	client := t.client
	accept := t.lastAccept
	text := t.receivedText
	dir := t.receiveDir
	overwrite := t.overwrite
	forceResend := t.forceResend
	t.stopWatchdogLocked()
	cancelRequested := t.cancelRequested
	declined := t.declined
	timedOut := t.timedOut
	t.timedOut = false
	t.endErr = err
	isSender := t.isSender
	sendFiles := t.sendFiles
	sendTotalFiles := t.sendTotalFiles
	sendTotalSize := t.sendTotalSize
	sendText := t.sendText
	history := t.history
	summary := t.summaryLocked(time.Now())
	t.firstProgress = time.Time{}
	t.lastProgress = nil
	t.doneFiles, t.startFiles = nil, nil
	t.lastAccept = nil
	t.receivedText = nil
	t.sendFiles = nil
	t.sendTotalFiles = 0
	t.sendTotalSize = 0
	t.sendText = ""
	t.running = false
	t.cancelRequested = false
	t.mu.Unlock()

	status := "completed"
	errMsg := ""
	var payload donePayload
	switch {
	case cancelRequested || declined:
		status = "cancelled"
	case timedOut && err != nil:
		status = "error"
		if isSender {
			errMsg = fmt.Sprintf("Không kết nối được relay sau %d giây. Kiểm tra địa chỉ relay và kết nối mạng rồi thử lại.", int(connectingBudget.Seconds()))
		} else {
			errMsg = msgWrongCode90s
		}
	case errors.Is(err, context.Canceled):
		status = "cancelled"
	case err != nil:
		status = "error"
		errMsg = err.Error()
		if isSender && strings.Contains(errMsg, "refusing files") {
			errMsg = "The recipient declined the transfer"
		} else {
			errMsg = friendlyTransferErrorFor(err, isSender)
		}
	default:
		// Croc validates and reads text inside its receive root, then removes
		// its temporary file. Capture the callback instead of reopening it.
		if accept != nil && accept.IsText && text != nil {
			payload.IsText = true
			payload.Text = *text
		}
		// include the received files so the UI can display them; text transfers
		// show the message inline instead
		if !payload.IsText && accept != nil && client != nil && !isSender {
			// files the user refused to overwrite were not written: report them
			// as skipped instead of listing them as received
			if skipped := client.SkippedFiles(); len(skipped) > 0 {
				gone := make(map[string]bool, len(skipped))
				for _, s := range skipped {
					gone[filepath.ToSlash(filepath.Clean(s))] = true
				}
				kept := accept.Files[:0:0]
				for _, f := range accept.Files {
					rel := filepath.ToSlash(filepath.Clean(filepath.Join(f.Folder, f.Name)))
					if gone[rel] {
						payload.SkippedNames = append(payload.SkippedNames, filepath.FromSlash(rel))
						continue
					}
					kept = append(kept, f)
				}
				payload.SkippedFiles = len(payload.SkippedNames)
				accept.Files = kept
				if t.logger != nil {
					t.logger.log(levelInfo, "transfer", "skipped %d file(s) that already exist: %s", payload.SkippedFiles, strings.Join(payload.SkippedNames, ", "))
				}
			}
		}
		if !payload.IsText && accept != nil {
			var restored map[string]string
			var restoreFailed []string
			if !isSender && dir != "" {
				relFiles := make([]string, 0, len(accept.Files))
				for _, f := range accept.Files {
					relFiles = append(relFiles, filepath.Join(f.Folder, f.Name))
				}
				canOverwrite := func(string) bool {
					return overwrite || forceResend
				}
				restored, restoreFailed = restoreRepackedLogged(dir, relFiles, canOverwrite, func(st processStep) { t.emitEvent(eventProcessStep, st) })
			}
			for i, f := range accept.Files {
				rel := filepath.Join(f.Folder, f.Name)
				path := filepath.Join(dir, f.Folder, f.Name)
				size := f.Size
				if dstPath, ok := restored[rel]; ok {
					path = dstPath
					if r, rerr := filepath.Rel(dir, dstPath); rerr == nil {
						rel = r
					} else {
						rel = filepath.Base(dstPath)
					}
					if st, serr := os.Stat(dstPath); serr == nil {
						size = st.Size()
					}
					accept.Files[i].Name = filepath.Base(dstPath)
					accept.Files[i].Size = size
				}
				payload.Files = append(payload.Files, receivedFile{
					Name: rel,
					Path: path,
					Size: size,
				})
			}
			if len(restoreFailed) > 0 {
				status = "error"
				errMsg = fmt.Sprintf("Không khôi phục được file đã nén lại (%s — file đích đã tồn tại hoặc gói lỗi); file .crocpack vẫn được giữ nguyên.", strings.Join(restoreFailed, ", "))
			}
		}
	}

	if client != nil && t.logger != nil {
		if gone := client.DiscardedPartialFiles(); len(gone) > 0 {
			t.logger.log(levelWarn, "transfer", "removed %d unfinished file(s) left by this transfer: %s", len(gone), strings.Join(gone, ", "))
		}
	}

	if history != nil {
		item := buildHistoryItem(isSender, status, errMsg, accept, payload, dir,
			sendFiles, sendTotalFiles, sendTotalSize, sendText)
		item.Compression = summary
		history.add(item)
	}

	{ // archive the run: measurements only, base file name only
		var first string
		var total int
		var size int64
		switch {
		case isSender && sendText == "":
			if len(sendFiles) > 0 {
				first = sendFiles[0].Name
			}
			total, size = sendTotalFiles, sendTotalSize
		case !isSender && accept != nil && !payload.IsText:
			if len(accept.Files) > 0 {
				first = filepath.Join(accept.Files[0].Folder, accept.Files[0].Name)
			}
			total, size = len(accept.Files), accept.TotalSize
		}
		isText := sendText != "" || payload.IsText
		t.recordRun(isSender, status, runFileLabel(first, total, isText), size, time.Now(), runRep, summary,
			techniquePresetList(), t.rateMbps())
	}

	switch status {
	case "cancelled":
		if t.logger != nil {
			t.logger.log(levelWarn, "transfer", "transfer cancelled")
		}
		t.emitEvent(eventState, "cancelled")
	case "error":
		if t.logger != nil {
			t.logger.log(levelError, "transfer", "transfer failed: %s", errMsg)
		}
		notify("croc-desktop", errMsg)
		t.emitEvent(eventError, errMsg)
	default:
		if t.logger != nil {
			t.logger.log(levelInfo, "transfer", "transfer complete")
		}
		notify("croc-desktop", "Transfer complete")
		t.emitEvent(eventDone, payload)
	}
}

var couldNotConnect = regexp.MustCompile(`could not connect to (\S+?):(\d+)`)

// relayTimeout explains a relay dial that ran out of time, naming the address.
// "" when msg is not such an error.
func relayTimeout(msg string) string {
	if !strings.Contains(msg, "context deadline exceeded") && !strings.Contains(msg, "i/o timeout") {
		return ""
	}
	m := couldNotConnect.FindStringSubmatch(msg)
	if m == nil {
		return ""
	}
	addr := m[1] + ":" + m[2]
	return "The relay at " + addr + " did not answer in time — check the relay address in Settings, that the relay is running and your network connection"
}

// connectionDropped reports whether a handshake error came from the network
// (timeout, reset, closed socket) rather than from a wrong code.
func connectionDropped(msg string) bool {
	for _, s := range []string{"i/o timeout", "EOF", "connection reset", "closed network connection", "broken pipe", "timed out"} {
		if strings.Contains(msg, s) {
			return true
		}
	}
	return false
}

// friendlyTransferError rewrites known croc error strings into actionable
// messages; unknown errors pass through unchanged.
func friendlyTransferError(msg string) string {
	if m := friendlyLocalError(msg); m != "" {
		return m
	}
	switch {
	case strings.Contains(msg, "unsupported PAKE protocol version"):
		return "The other device uses an incompatible croc version — update both devices to croc v11 or newer"
	case strings.Contains(msg, "relay admission rate limited"):
		return "The relay is receiving too many connection attempts — wait a minute and try again"
	case strings.Contains(msg, "password mismatch"):
		return "The relay rejected the connection (password mismatch) — check the relay password in Settings"
	case strings.Contains(msg, "could not secure channel") && connectionDropped(msg):
		return "The connection to the relay dropped before the transfer could start — check the network and the relay, then try again"
	case relayTimeout(msg) != "":
		return relayTimeout(msg)
	case strings.Contains(msg, "actively refused"), strings.Contains(msg, "connection refused"):
		return "Couldn't reach the relay — check the relay address in Settings and your network connection"
	case strings.Contains(msg, "could not secure channel"):
		return "Couldn't establish a secure channel — double-check the code, and that both machines use the same relay address and password (Settings), then try again"
	case strings.Contains(msg, "found no addresses to connect"),
		strings.Contains(msg, "could not reconnect to any relay"):
		return "Couldn't reach the relay — check the relay address in Settings and your network connection"
	case strings.Contains(msg, "room full"):
		return "That code is already in use on the relay — wait a moment or pick a different code"
	case strings.Contains(msg, "not enough disk space"):
		return "Not enough disk space to receive the files"
	default:
		return msg
	}
}

// buildHistoryItem assembles the history entry for a finished transfer.
func buildHistoryItem(isSender bool, status, errMsg string, accept *acceptPayload,
	payload donePayload, dir string, sendFiles []historyFile, sendTotalFiles int,
	sendTotalSize int64, sendText string) historyItem {
	item := historyItem{
		Time:   time.Now(),
		Status: status,
		Error:  errMsg,
	}
	if isSender {
		item.Direction = "send"
		if sendText != "" {
			item.IsText = true
			item.Text = truncateText(sendText, maxHistoryText)
		} else {
			item.TotalFiles = sendTotalFiles
			item.TotalSize = sendTotalSize
			for i, f := range sendFiles {
				if i >= maxHistoryFiles {
					break
				}
				item.Files = append(item.Files, f)
			}
		}
		return item
	}
	item.Direction = "receive"
	item.Dir = dir
	if payload.IsText {
		item.IsText = true
		item.Text = truncateText(payload.Text, maxHistoryText)
		return item
	}
	if accept != nil {
		item.IsText = accept.IsText
		item.TotalFiles = len(accept.Files)
		item.TotalSize = accept.TotalSize
		for i, f := range accept.Files {
			if i >= maxHistoryFiles {
				break
			}
			item.Files = append(item.Files, historyFile{
				Name: filepath.Join(f.Folder, f.Name),
				Path: filepath.Join(dir, f.Folder, f.Name),
				Size: f.Size,
			})
		}
	}
	return item
}

func (t *transferManager) cancelTransfer() {
	t.mu.Lock()
	t.cancelRequested = true
	cancel := t.cancel
	client := t.client
	t.mu.Unlock()
	// client.Cancel first: it tells the other side "cancelled" before any
	// connection is closed; cancelling the context first would close them
	// under the message. It also force-closes connections so goroutines parked
	// in network reads (e.g. waiting on a relay that doesn't ping) unwind.
	if client != nil {
		client.Cancel()
	}
	if cancel != nil {
		cancel()
	}
}


// setSendInfo captures send-side metadata for the history entry; the accept
// payload that describes the files only exists on the receiver.
func (t *transferManager) setSendInfo(files []historyFile, totalFiles int, totalSize int64, text string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.sendFiles = files
	t.sendTotalFiles = totalFiles
	t.sendTotalSize = totalSize
	t.sendText = text
}

// dropIdenticalTargets removes already-received copies (same name, same size)
// so croc receives them again instead of reporting "already up to date". Only
// with the force-resend setting, only inside the receive folder, only regular files.
func (t *transferManager) dropIdenticalTargets(files []croc.FileInfo) {
	t.mu.Lock()
	force, dir := t.forceResend, t.receiveDir
	t.mu.Unlock()
	if !force || dir == "" {
		return
	}
	for _, f := range files {
		if f.Size <= 0 || f.Symlink != "" {
			continue
		}
		p := filepath.Join(dir, filepath.FromSlash(f.FolderRemote), filepath.FromSlash(f.Name))
		if rel, err := filepath.Rel(dir, p); err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		if st, err := os.Lstat(p); err == nil && st.Mode().IsRegular() && st.Size() == f.Size {
			if err := os.Remove(p); err == nil && t.logger != nil {
				t.logger.log(levelInfo, "transfer", "force resend: replacing %s", f.Name)
			}
		}
	}
}

func (t *transferManager) respondAccept(ok bool) {
	t.mu.Lock()
	if !ok {
		t.declined = true
	}
	ch := t.acceptChan
	t.mu.Unlock()
	if t.logger != nil {
		if ok {
			t.logger.log(levelInfo, "transfer", "transfer accepted")
		} else {
			t.logger.log(levelWarn, "transfer", "transfer declined")
		}
	}
	if ch == nil {
		return
	}
	select {
	case ch <- ok:
	default:
	}
}

func (t *transferManager) respondOverwrite(ok bool) {
	t.mu.Lock()
	ch := t.overwriteChan
	t.mu.Unlock()
	if t.logger != nil {
		if ok {
			t.logger.log(levelInfo, "transfer", "overwrite accepted")
		} else {
			t.logger.log(levelInfo, "transfer", "overwrite declined (skip)")
		}
	}
	if ch == nil {
		return
	}
	select {
	case ch <- ok:
	default:
	}
}

func (t *transferManager) setReceiveDir(dir string) {
	t.mu.Lock()
	t.receiveDir = dir
	t.mu.Unlock()
}

// hooks builds the croc.Hooks that divert progress and prompts to the
// frontend.
func (t *transferManager) hooks() *croc.Hooks {
	return &croc.Hooks{
		OnText: func(text string) {
			t.mu.Lock()
			t.receivedText = &text
			t.mu.Unlock()
		},
		OnProgress: func(p croc.ProgressEvent) {
			if t.recordProgress(p) {
				t.emitEvent(eventProgress, p)
			}
		},
		OnStateChange: func(state string) {
			if t.logger != nil {
				t.logger.log(levelDebug, "transfer", "state → %s", state)
			}
			t.mu.Lock()
			if state == "connecting" {
				t.armWatchdogLocked()
			} else {
				t.stopWatchdogLocked()
			}
			t.mu.Unlock()
			t.emitEvent(eventState, state)
		},
		OnAcceptRequest: func(req croc.AcceptRequest) bool {
			t.stopWatchdog() // the wait for the user's answer is not a network stall
			payload := acceptPayload{
				TotalSize:    req.TotalSize,
				TotalFolders: req.TotalFolders,
				SenderID:     req.SenderID,
				IsText:       req.IsText,
			}
			for _, f := range req.Files {
				payload.Files = append(payload.Files, fileEntry{
					Name:   f.Name,
					Folder: f.FolderRemote,
					Size:   f.Size,
				})
			}
			t.mu.Lock()
			t.lastAccept = &payload
			ch := t.acceptChan
			ctx := t.ctx
			t.mu.Unlock()
			if t.logger != nil {
				what := fmt.Sprintf("%d file(s), %s", len(payload.Files), humanBytes(payload.TotalSize))
				if payload.IsText {
					what = "a text message"
				}
				t.logger.log(levelInfo, "transfer", "incoming transfer: %s", what)
			}
			t.emitEvent(eventAccept, payload)
			select {
			case ok := <-ch:
				if ok && !payload.IsText {
					t.dropIdenticalTargets(req.Files)
				}
				return ok
			case <-ctx.Done():
				return false
			}
		},
		OnOverwriteRequest: func(path string, resumePct float64) bool {
			t.stopWatchdog()
			t.mu.Lock()
			ch := t.overwriteChan
			ctx := t.ctx
			t.mu.Unlock()
			if t.logger != nil {
				t.logger.log(levelInfo, "transfer", "overwrite prompt for %s (%.0f%% already present)", path, resumePct)
			}
			t.emitEvent(eventOverwrite, overwritePayload{
				Path:      path,
				ResumePct: resumePct,
			})
			select {
			case ok := <-ch:
				return ok
			case <-ctx.Done():
				return false
			}
		},
		// the GUI user explicitly initiated the send, so no extra confirmation
		OnConfirmSendToPeer: func(machineID string) bool { return true },
	}
}

// humanBytes formats a byte count compactly for log messages.
func humanBytes(n int64) string {
	const unit = 1000
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for x := n / unit; x >= unit; x /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

// lastEndError returns the error the latest transfer ended with (nil when it
// completed or was cancelled locally).
func (t *transferManager) lastEndError() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	return t.endErr
}
