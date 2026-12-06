package main

import (
	"context"
	"encoding/base64"
	"fmt"
	"mime"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/schollz/croc/v11/src/comm"
	"github.com/schollz/croc/v11/src/croc"
	"github.com/schollz/croc/v11/src/utils"
	"github.com/skip2/go-qrcode"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// App is the Wails-bound backend service. All exported methods are callable
// from the frontend via generated bindings.
type App struct {
	tm *transferManager
	rm *relayManager
	hm *historyManager
	lm *logManager

	bench benchState

	// tn is the embedded tailnet member; relayFwd makes a locally hosted relay
	// reachable on it.
	tn       *tailnetManager
	fwdMu    sync.Mutex
	relayFwd func()

	settingsMu sync.Mutex
	settings   Settings
}

func NewApp() *App {
	tm := newTransferManager()
	hm := newHistoryManager(historyPath())
	lm := newLogManager(logPath())
	rm := newRelayManager()
	tm.history = hm
	tm.runs = newRunStore(runsPath())
	tm.logger = lm
	rm.logger = lm
	a := &App{
		tm: tm,
		rm: rm,
		hm: hm,
		lm: lm,
		tn: newTailnetManager(tailnetDir(), func(dir, hostname, authKey string) tailnetNode {
			return newTsnetNode(dir, hostname, authKey, func(level, format string, args ...interface{}) {
				lm.log(level, "tailnet", format, args...)
			})
		}, func(level, format string, args ...interface{}) {
			lm.log(level, "tailnet", format, args...)
		}),
		settings: loadSettings(),
	}
	a.tn.onOnline = a.syncRelayForward // a background rejoin must share a running relay too
	return a
}

// ServiceStartup wires managers to the Wails event bus. File drops are handled
// on the window in main.go.
func (a *App) ServiceStartup(_ context.Context, _ application.ServiceOptions) error {
	a.wireEmit(func(event string, data interface{}) {
		if app := application.Get(); app != nil {
			app.Event.Emit(event, data)
		}
	})
	a.logInfo("app", "croc-desktop started")
	a.tn.reconnectIfSaved() // rejoin the tailnet from an earlier session, if any
	return nil
}

// ServiceShutdown cancels any in-flight transfer and stops a hosted relay.
func (a *App) ServiceShutdown() error {
	a.tm.cancelTransfer()
	a.stopRelayForward()
	a.rm.stop()
	a.tn.disconnect()
	return nil
}

// wireEmit publishes frontend events; tests inject a capture sink instead.
func (a *App) wireEmit(emit func(event string, data interface{})) {
	a.tm.setEmit(emit)
	a.lm.setEmit(emit)
	a.rm.setEmit(emit)
}

// --- dialogs ---

func (a *App) PickFiles() ([]string, error) {
	app := application.Get()
	if app == nil {
		return nil, fmt.Errorf("application not ready")
	}
	return app.Dialog.OpenFile().
		CanChooseFiles(true).
		SetTitle("Choose files to send").
		PromptForMultipleSelection()
}

func (a *App) PickDirectory() (string, error) {
	app := application.Get()
	if app == nil {
		return "", fmt.Errorf("application not ready")
	}
	return app.Dialog.OpenFile().
		CanChooseDirectories(true).
		CanChooseFiles(false).
		SetTitle("Choose a folder").
		PromptForSingleSelection()
}

// PathsIsDir reports which of the given paths are directories, so the UI can
// show folder icons for them.
func (a *App) PathsIsDir(paths []string) []string {
	var dirs []string
	for _, p := range paths {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			dirs = append(dirs, p)
		}
	}
	return dirs
}

func (a *App) GetDefaultDownloadDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dl := filepath.Join(home, "Downloads")
	if st, err := os.Stat(dl); err == nil && st.IsDir() {
		return dl, nil
	}
	return home, nil
}

// --- transfers ---

// StartSend begins sending the given files/folders and returns the code
// phrase the recipient should enter.
func (a *App) StartSend(paths []string) (string, error) {
	if len(paths) == 0 {
		return "", fmt.Errorf("no files selected")
	}
	return a.startSend(paths, "", nil, nil)
}

// StartSendWith is StartSend with the compression techniques chosen for this
// transfer; the choice is remembered for the next one.
func (a *App) StartSendWith(paths []string, tech croc.Technique) (string, error) {
	if len(paths) == 0 {
		return "", fmt.Errorf("no files selected")
	}
	code, err := a.startSend(paths, "", nil, &tech)
	if err == nil { // remember only a choice that actually started a transfer
		a.rememberTechnique(tech)
	}
	return code, err
}

const maxTextTransferBytes = 1 << 20

// StartSendText sends a text snippet; it is wrapped in a temp file, matching
// the CLI's --text behavior.
func (a *App) StartSendText(text string) (string, error) {
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("no text to send")
	}
	if len(text) > maxTextTransferBytes {
		return "", fmt.Errorf("text exceeds 1 MiB; save it as a file and use Send files")
	}
	f, err := os.CreateTemp("", "croc-stdin-")
	if err != nil {
		return "", err
	}
	if _, err = f.WriteString(text); err != nil {
		_ = f.Close()
		_ = os.Remove(f.Name())
		return "", err
	}
	if err = f.Close(); err != nil {
		_ = os.Remove(f.Name())
		return "", err
	}
	cleanup := func() { _ = os.Remove(f.Name()) }
	code, err := a.startSend([]string{f.Name()}, text, cleanup, nil)
	if err != nil {
		cleanup()
	}
	return code, err
}

// relayPreflight fails fast when the configured relay is on this machine but
// not running, instead of letting the transfer time out.
func (a *App) relayPreflight() error {
	a.settingsMu.Lock()
	addr := a.settings.RelayAddress
	a.settingsMu.Unlock()
	return checkRelayReachable(addr)
}

func (a *App) startSend(paths []string, sendText string, cleanup func(), tech *croc.Technique) (string, error) {
	if err := a.relayPreflight(); err != nil {
		if cleanup != nil {
			cleanup()
		}
		return "", err
	}
	ctx, err := a.tm.tryStart(true)
	if err != nil {
		return "", err
	}
	a.settingsMu.Lock()
	opts := buildCrocOptions(a.settings, true)
	ctx = a.withTransferProxy(ctx)
	a.settingsMu.Unlock()
	a.applyMonitorOptions(&opts)
	if tech != nil {
		opts.Technique, opts.TechniqueSet = *tech, true
	}
	opts.SharedSecret = utils.GetRandomName()
	opts.SendingText = sendText != ""

	filesInfo, emptyFolders, totalFolders, err := croc.GetFilesInfoWithExactExclusionsContext(ctx, paths, opts.ZipFolder, false, opts.Exclude, nil)
	if err != nil {
		a.tm.reset()
		a.logError("transfer", "send failed to start: %s", err)
		return "", err
	}
	if len(filesInfo) == 0 && len(emptyFolders) == 0 {
		a.tm.reset()
		return "", fmt.Errorf("nothing to send")
	}
	var sendFiles []historyFile
	var sendTotalSize int64
	for _, f := range filesInfo {
		sendTotalSize += f.Size
		sendFiles = append(sendFiles, historyFile{
			Name: filepath.Join(f.FolderRemote, f.Name),
			Path: filepath.Join(f.FolderSource, f.Name),
			Size: f.Size,
		})
	}
	a.tm.setSendInfo(sendFiles, len(filesInfo), sendTotalSize, sendText)
	cr, err := croc.NewCtx(ctx, opts)
	if err != nil {
		a.tm.reset()
		a.logError("transfer", "send failed to start: %s", err)
		return "", err
	}
	cr.SetHooks(a.tm.hooks())
	a.tm.setClient(cr)
	if opts.SendingText {
		a.logInfo("transfer", "sending text, code %s", opts.SharedSecret)
	} else {
		a.logInfo("transfer", "sending %d item(s), code %s", len(paths), opts.SharedSecret)
	}
	warmAddr := a.tailnetWarmTarget()
	go func() {
		if werr := a.warmTailnet(ctx, warmAddr); werr != nil { // cancelled while warming up
			if cleanup != nil {
				cleanup()
			}
			a.tm.finish(werr)
			return
		}
		err := cr.Send(filesInfo, emptyFolders, totalFolders)
		if cleanup != nil {
			cleanup()
		}
		a.tm.finish(err)
	}()
	return opts.SharedSecret, nil
}

// StartReceive connects with the given code phrase and receives into outDir.
// Progress and prompts arrive as events.
func (a *App) StartReceive(code string, outDir string) error {
	code = strings.TrimSpace(code)
	if len(code) < 6 {
		return fmt.Errorf("code is too short (must be at least 6 characters)")
	}
	if outDir == "" {
		var err error
		outDir, err = a.GetDefaultDownloadDir()
		if err != nil {
			return err
		}
	}
	absDir, err := filepath.Abs(outDir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(absDir, 0o755); err != nil {
		return err
	}
	if err := a.relayPreflight(); err != nil {
		return err
	}
	ctx, err := a.tm.tryStart(false)
	if err != nil {
		return err
	}
	a.settingsMu.Lock()
	opts := buildCrocOptions(a.settings, false)
	ctx = a.withTransferProxy(ctx)
	a.settingsMu.Unlock()
	a.applyMonitorOptions(&opts)
	opts.SharedSecret = code

	cr, err := croc.NewCtx(ctx, opts)
	if err != nil {
		a.tm.reset()
		a.logError("transfer", "receive failed to start: %s", err)
		return err
	}
	cr.SetHooks(a.tm.hooks())
	a.tm.setClient(cr)
	a.tm.setReceiveDir(absDir)
	a.logInfo("transfer", "receiving with code %s into %s", code, absDir)
	// croc writes received files relative to the working directory (same
	// mechanism as the CLI's --out)
	oldWd, _ := os.Getwd()
	if err := os.Chdir(absDir); err != nil {
		a.tm.reset()
		return err
	}
	warmAddr := a.tailnetWarmTarget()
	go func() {
		if werr := a.warmTailnet(ctx, warmAddr); werr != nil { // cancelled while warming up
			_ = os.Chdir(oldWd)
			a.tm.finish(werr)
			return
		}
		err := cr.Receive()
		_ = os.Chdir(oldWd)
		a.tm.finish(err)
	}()
	return nil
}

// tailnetWarmTarget returns the relay address (host:port) to warm up when the
// transfer will go over the tailnet, or "" when no warm-up is needed.
func (a *App) tailnetWarmTarget() string {
	a.settingsMu.Lock()
	addr := a.settings.RelayAddress
	a.settingsMu.Unlock()
	if a.tn.routeFor(addr) == "" {
		return ""
	}
	if _, _, err := net.SplitHostPort(addr); err != nil {
		addr = net.JoinHostPort(strings.Trim(addr, "[]"), "9009")
	}
	return addr
}

// warmTailnet brings the tailnet path up before croc dials, announcing it as
// its own state. It returns an error only when ctx ended (the transfer was
// cancelled); a path that stays cold is left to croc, which reports the real error.
func (a *App) warmTailnet(ctx context.Context, addr string) error {
	if addr == "" {
		return nil
	}
	a.tm.mu.Lock()
	a.tm.stopWatchdogLocked() // the warm-up has its own budget
	a.tm.mu.Unlock()
	a.tm.emitEvent(eventState, "tailnet-warming")
	if err := a.tn.warm(ctx, addr, tailnetWarmBudget); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		a.logWarn("tailnet", "warm-up: %s", err)
	}
	return nil
}

func (a *App) CancelTransfer() {
	a.logWarn("transfer", "cancel requested")
	a.tm.cancelTransfer()
}

// IsTransferRunning reports whether a transfer is in progress; used by the
// E2E harness to wait for the backend to settle between tests.
func (a *App) IsTransferRunning() bool {
	a.tm.mu.Lock()
	defer a.tm.mu.Unlock()
	return a.tm.running
}

func (a *App) RespondAccept(accept bool) {
	a.tm.respondAccept(accept)
}

func (a *App) RespondOverwrite(overwrite bool) {
	a.tm.respondOverwrite(overwrite)
}

// GetQrPng returns a base64-encoded PNG QR code for the given text.
func (a *App) GetQrPng(text string) (string, error) {
	png, err := qrcode.Encode(text, qrcode.Medium, 256)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(png), nil
}

// maxPreviewBytes caps how much data GetFileDataURL loads into memory and
// pushes across the bridge; larger files are listed without a preview.
const maxPreviewBytes = 64 << 20 // 64 MiB

// GetFileDataURL reads a local file and returns it as a data: URL so the
// frontend can preview received media without a local file server.
func (a *App) GetFileDataURL(path string) (string, error) {
	st, err := os.Stat(path)
	if err != nil {
		return "", err
	}
	if st.IsDir() {
		return "", fmt.Errorf("%s is a directory", path)
	}
	if st.Size() > maxPreviewBytes {
		return "", fmt.Errorf("file is too large to preview")
	}
	b, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	// extension-based types cover markup/media the sniffer can't identify
	// (e.g. SVG); fall back to sniffing the content otherwise
	mimeType := mime.TypeByExtension(filepath.Ext(path))
	if mimeType == "" {
		mimeType = http.DetectContentType(b)
	}
	return "data:" + mimeType + ";base64," + base64.StdEncoding.EncodeToString(b), nil
}

// --- history ---

// GetHistory returns the recorded transfer history, newest first.
func (a *App) GetHistory() []historyItem {
	return a.hm.list()
}

// ClearHistory removes all recorded history entries.
func (a *App) ClearHistory() {
	a.hm.clear()
}

// --- logs ---

// GetLogs returns the buffered log entries, oldest first.
func (a *App) GetLogs() []logEntry {
	return a.lm.list()
}

// ClearLogs empties the log buffer.
func (a *App) ClearLogs() {
	a.lm.clear()
}

// --- settings ---

func (a *App) GetSettings() Settings {
	a.settingsMu.Lock()
	defer a.settingsMu.Unlock()
	return a.settings
}

func (a *App) SaveSettings(s Settings) error {
	if !validThrottle(s.ThrottleUpload) {
		return fmt.Errorf("invalid upload limit %q — use a number with an optional k/m/g suffix, e.g. 500k or 2m", s.ThrottleUpload)
	}
	if err := saveSettings(s); err != nil {
		return err
	}
	a.settingsMu.Lock()
	a.settings = s
	a.settingsMu.Unlock()
	a.logDebug("settings", "settings saved")
	return nil
}

// --- relay ---

func (a *App) StartRelay(ports []string, password string) error {
	if err := a.rm.start(ports, password); err != nil {
		return err
	}
	a.syncRelayForward()
	return nil
}

func (a *App) StopRelay() {
	a.stopRelayForward()
	a.rm.stop()
}

// --- tailnet ---

// TailnetConnect joins the tailnet with an auth key (empty when this machine
// joined before). It blocks until the node is online or has failed.
func (a *App) TailnetConnect(authKey string, hostname string) error {
	if err := a.tn.connect(strings.TrimSpace(authKey), hostname); err != nil {
		return err
	}
	a.syncRelayForward()
	return nil
}

func (a *App) TailnetDisconnect() {
	a.stopRelayForward()
	a.tn.disconnect()
}

func (a *App) GetTailnetState() tailnetState {
	return a.tn.state()
}

// transferProxy is the SOCKS5/HTTP proxy a transfer starts with now. Caller
// must hold settingsMu.
func (a *App) transferProxy() (socks5, httpProxy string) {
	// croc keeps only one relay field when the other is custom, so check both
	route := a.tn.routeFor(a.settings.RelayAddress)
	if route == "" {
		route = a.tn.routeFor(a.settings.RelayAddress6)
	}
	return proxyFor(a.settings, route)
}

func (a *App) withTransferProxy(ctx context.Context) context.Context {
	socks5, httpProxy := a.transferProxy()
	return comm.WithProxy(ctx, socks5, httpProxy)
}

// syncRelayForward makes the relay hosted by this app reachable on the
// tailnet, when both are up. Safe to call at any time.
func (a *App) syncRelayForward() {
	a.fwdMu.Lock()
	defer a.fwdMu.Unlock()
	if a.relayFwd != nil {
		a.relayFwd()
		a.relayFwd = nil
	}
	st := a.rm.state()
	if !st.Running || a.tn.state().State != "online" {
		return
	}
	stop, err := a.tn.forwardRelay(st.Ports)
	if err != nil {
		a.logWarn("tailnet", "could not share the relay on the tailnet: %s", err)
		return
	}
	a.relayFwd = stop
}

func (a *App) stopRelayForward() {
	a.fwdMu.Lock()
	defer a.fwdMu.Unlock()
	if a.relayFwd != nil {
		a.relayFwd()
		a.relayFwd = nil
	}
}

func (a *App) GetRelayState() relayState {
	return a.rm.state()
}
