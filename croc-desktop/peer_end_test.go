package main

import (
	"bytes"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/schollz/croc/v11/src/croc"
	crlog "github.com/schollz/croc/v11/src/logger"
)

// Real local transfers where one side disappears or refuses: the other side
// must end with a clear, typed error instead of hanging, and no half-written
// file may be left looking like a finished one.

// debugOn turns croc's own logging up after the clients were created (New
// resets the level); only when PEER_DEBUG is set.
func debugOn() {
	if os.Getenv("PEER_DEBUG") != "" {
		crlog.SetLevel("trace")
		crlog.SetOutput(os.Stderr)
	}
}

// progressWatch wraps an app's emitter so a test can wait for the first
// progress event (the data phase has started).
type progressWatch struct {
	once  sync.Once
	first chan struct{}
}

func watchProgress(a *App) *progressWatch {
	w := &progressWatch{first: make(chan struct{})}
	inner := a.tm.emit
	a.tm.emit = func(event string, data interface{}) {
		if event == eventProgress {
			w.once.Do(func() { close(w.first) })
		}
		inner(event, data)
	}
	return w
}

func (w *progressWatch) wait(t *testing.T, what string) {
	t.Helper()
	select {
	case <-w.first:
	case <-time.After(30 * time.Second):
		t.Fatalf("no progress on %s within 30s", what)
	}
}

func writeRandomFile(t *testing.T, dir, name string, size int) string {
	t.Helper()
	p := filepath.Join(dir, name)
	f, err := os.Create(p)
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 1<<20)
	for left := size; left > 0; {
		n := min(left, len(buf))
		_, _ = rand.Read(buf[:n])
		if _, err := f.Write(buf[:n]); err != nil {
			t.Fatal(err)
		}
		left -= n
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return p
}

// waitEnd waits for the app's transfer to end, whatever way, and returns the
// error event text ("" on done/cancelled).
func waitEnd(l *eventLog, limit time.Duration) (errText string, ended bool) {
	deadline := time.After(limit)
	for {
		select {
		case e := <-l.errs:
			return e, true
		case <-l.done:
			return "", true
		case s := <-l.states:
			if s == "cancelled" {
				return "", true
			}
		case <-deadline:
			return "", false
		}
	}
}

func listDir(dir string) []string {
	var out []string
	_ = filepath.WalkDir(dir, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			rel, _ := filepath.Rel(dir, p)
			out = append(out, rel)
		}
		return nil
	})
	return out
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

type bigSend struct {
	sender, receiver       *App
	senderLog, receiverLog *eventLog
	srcDir                 string
}

// startBigSend sends a small and a 120 MiB file (throttled to ~20 MB/s so the
// big one takes seconds) to a receiver that accepts, and returns once the
// small file is complete and the big one is under way.
func startBigSend(t *testing.T, outDir string, setup func(sender, receiver *App)) *bigSend {
	t.Helper()
	b := &bigSend{srcDir: t.TempDir()}
	small := writeRandomFile(t, b.srcDir, "a-small.bin", 2<<20)
	big := writeRandomFile(t, b.srcDir, "b-big.bin", 120<<20)
	b.sender, b.senderLog = newTestApp()
	b.receiver, b.receiverLog = newTestApp()
	b.sender.settings.ThrottleUpload = "20m"
	if setup != nil {
		setup(b.sender, b.receiver)
	}
	b.receiverLog.onAccept = func() { b.receiver.RespondAccept(true) }
	w := watchProgress(b.receiver)
	code, err := b.sender.StartSend([]string{small, big})
	if err != nil {
		t.Fatal(err)
	}
	if err := b.receiver.StartReceive(code, outDir); err != nil {
		t.Fatal(err)
	}
	debugOn()
	w.wait(t, "receiver")
	time.Sleep(1500 * time.Millisecond)
	return b
}

func assertNoPartialBig(t *testing.T, outDir string) {
	t.Helper()
	time.Sleep(500 * time.Millisecond)
	files := listDir(outDir)
	if contains(files, "b-big.bin") {
		t.Fatalf("half-written b-big.bin left in the receive folder: %v", files)
	}
	if st, err := os.Stat(filepath.Join(outDir, "a-small.bin")); err != nil || st.Size() != 2<<20 {
		t.Fatalf("the file completed before the cancel must stay: %v %v (files %v)", st, err, files)
	}
}

// TestSenderCancelEndsReceiver: the sender cancels in the middle of a big
// file; the receiver must end with ErrPeerCancelled promptly and leave nothing
// that looks like a finished b-big.bin, while a file that completed earlier in
// the same send stays.
func TestSenderCancelEndsReceiver(t *testing.T) {
	outDir := t.TempDir()
	b := startBigSend(t, outDir, nil)
	start := time.Now()
	b.sender.CancelTransfer()

	errText, ended := waitEnd(b.receiverLog, 10*time.Second)
	if !ended {
		t.Fatalf("receiver still running %s after the sender cancelled (running=%v)", time.Since(start), b.receiver.IsTransferRunning())
	}
	if errText == "" {
		t.Fatalf("receiver ended without an error after the sender cancelled")
	}
	if err := b.receiver.tm.lastEndError(); !errors.Is(err, croc.ErrPeerCancelled) {
		t.Fatalf("receiver error = %v, want ErrPeerCancelled", err)
	}
	t.Logf("receiver ended %s after the cancel with: %q", time.Since(start), errText)
	assertNoPartialBig(t, outDir)
}

// TestSilentSenderEndsReceiver: the sender disappears without a word (no
// farewell message at all, its connections are just closed): the receiver's
// own watchdogs must still end it with ErrPeerDisconnected, and clean up.
func TestSilentSenderEndsReceiver(t *testing.T) {
	defer croc.SetFarewellDisabled(true)()
	defer croc.SetTransferIdleTimeout(3 * time.Second)()
	defer croc.SetReconnectIdleTimeout(3 * time.Second)()
	outDir := t.TempDir()
	b := startBigSend(t, outDir, nil)
	start := time.Now()
	b.sender.CancelTransfer()

	errText, ended := waitEnd(b.receiverLog, 30*time.Second)
	if !ended || errText == "" {
		t.Fatalf("receiver did not end with an error (ended=%v err=%q running=%v)", ended, errText, b.receiver.IsTransferRunning())
	}
	if err := b.receiver.tm.lastEndError(); !errors.Is(err, croc.ErrPeerDisconnected) {
		t.Fatalf("receiver error = %v, want ErrPeerDisconnected", err)
	}
	t.Logf("receiver ended %s after the sender vanished: %q", time.Since(start), errText)
	assertNoPartialBig(t, outDir)
}

// TestCancelKeepsPreexistingFile: a file that was already in the receive
// folder (and is being overwritten) is not ours to delete when the transfer
// is cancelled; only files this transfer created are removed.
func TestCancelKeepsPreexistingFile(t *testing.T) {
	outDir := t.TempDir()
	old := []byte("an older b-big.bin that was here before")
	if err := os.WriteFile(filepath.Join(outDir, "b-big.bin"), old, 0o644); err != nil {
		t.Fatal(err)
	}
	b := startBigSend(t, outDir, func(_, receiver *App) { receiver.settings.Overwrite = true })
	b.sender.CancelTransfer()
	if _, ended := waitEnd(b.receiverLog, 10*time.Second); !ended {
		t.Fatal("receiver did not end")
	}
	time.Sleep(500 * time.Millisecond)
	if _, err := os.Stat(filepath.Join(outDir, "b-big.bin")); err != nil {
		t.Fatalf("a file that existed before this transfer must not be deleted: %v", err)
	}
	if st, err := os.Stat(filepath.Join(outDir, "a-small.bin")); err != nil || st.Size() != 2<<20 {
		t.Fatalf("completed file lost: %v %v", st, err)
	}
}

// TestReceiverCancelEndsSender: the receiver cancels mid-transfer; the sender
// must learn that the other side cancelled (ErrPeerCancelled), not report a
// relay failure.
func TestReceiverCancelEndsSender(t *testing.T) {
	outDir := t.TempDir()
	b := startBigSend(t, outDir, nil)
	start := time.Now()
	b.receiver.CancelTransfer()

	errText, ended := waitEnd(b.senderLog, 10*time.Second)
	if !ended {
		t.Fatalf("sender still running %s after the receiver cancelled", time.Since(start))
	}
	if err := b.sender.tm.lastEndError(); !errors.Is(err, croc.ErrPeerCancelled) {
		t.Fatalf("sender error = %v (%q), want ErrPeerCancelled", err, errText)
	}
	if strings.Contains(strings.ToLower(errText), "relay") {
		t.Fatalf("the sender blamed the relay: %q", errText)
	}
	t.Logf("sender ended %s after the receiver cancelled: %q", time.Since(start), errText)
	assertNoPartialBig(t, outDir)
}

// TestSilentReceiverEndsSenderWithoutBlamingTheRelay: the receiver vanishes
// without a word; whatever the sender reports, it must be a typed peer error
// and not "could not reach the relay".
func TestSilentReceiverEndsSenderWithoutBlamingTheRelay(t *testing.T) {
	defer croc.SetFarewellDisabled(true)()
	outDir := t.TempDir()
	b := startBigSend(t, outDir, nil)
	b.receiver.CancelTransfer()
	errText, ended := waitEnd(b.senderLog, 30*time.Second)
	if !ended {
		t.Fatal("sender did not end")
	}
	err := b.sender.tm.lastEndError()
	if !errors.Is(err, croc.ErrPeerDisconnected) && !errors.Is(err, croc.ErrPeerCancelled) {
		t.Fatalf("sender error = %v (%q), want a typed peer error", err, errText)
	}
	if strings.Contains(err.Error(), "could not reconnect to any relay") {
		t.Fatalf("misleading relay error: %v", err)
	}
}

// TestWaitForRecipientTimesOut: a sender nobody joins ends with ErrWaitTimeout
// after the (here shortened) limit, with default settings and with the local
// relay disabled.
func TestWaitForRecipientTimesOut(t *testing.T) {
	defer croc.SetWaitForRecipientTimeout(2 * time.Second)()
	src := writeRandomFile(t, t.TempDir(), "wait.bin", 1<<20)
	for name, mk := range map[string]func() (*App, *eventLog){"local-relay-off": newTestApp, "defaults": newTestAppDefault} {
		t.Run(name, func(t *testing.T) {
			a, l := mk()
			if _, err := a.StartSend([]string{src}); err != nil {
				t.Fatal(err)
			}
			start := time.Now()
			errText, ended := waitEnd(l, 15*time.Second)
			if !ended {
				t.Fatalf("still waiting after %s", time.Since(start))
			}
			if err := a.tm.lastEndError(); !errors.Is(err, croc.ErrWaitTimeout) {
				t.Fatalf("error = %v (%q), want ErrWaitTimeout", err, errText)
			}
			if d := time.Since(start); d < 1500*time.Millisecond || d > 8*time.Second {
				t.Fatalf("timed out after %s, want about 2s", d)
			}
			if a.IsTransferRunning() {
				t.Fatal("transfer still marked running")
			}
		})
	}
}

// TestManualCancelWhileWaitingStillImmediate: the wait limit does not get in
// the way of a manual cancel.
func TestManualCancelWhileWaitingStillImmediate(t *testing.T) {
	defer croc.SetWaitForRecipientTimeout(time.Minute)()
	src := writeRandomFile(t, t.TempDir(), "wait.bin", 1<<20)
	a, l := newTestApp()
	if _, err := a.StartSend([]string{src}); err != nil {
		t.Fatal(err)
	}
	waitState(t, l, "waiting")
	start := time.Now()
	a.CancelTransfer()
	waitState(t, l, "cancelled")
	if d := time.Since(start); d > 2*time.Second {
		t.Fatalf("cancel took %s", d)
	}
	if err := a.tm.lastEndError(); errors.Is(err, croc.ErrWaitTimeout) {
		t.Fatalf("a manual cancel reported a wait timeout: %v", err)
	}
}

// TestSlowLinkIsNotAnIdleTimeout: a transfer that takes far longer than the
// idle limit, because the link is slow, but keeps delivering, must complete.
// The limit is time without any byte, never a speed floor.
func TestSlowLinkIsNotAnIdleTimeout(t *testing.T) {
	defer croc.SetTransferIdleTimeout(4 * time.Second)()
	defer croc.SetReconnectIdleTimeout(4 * time.Second)()
	srcDir := t.TempDir()
	src := writeRandomFile(t, srcDir, "slow.bin", 220<<10)
	sender, senderLog := newTestApp()
	receiver, receiverLog := newTestApp()
	sender.settings.ThrottleUpload = "16k" // one 32 KiB chunk every ~2 s after the initial burst
	receiverLog.onAccept = func() { receiver.RespondAccept(true) }
	code, err := sender.StartSend([]string{src})
	if err != nil {
		t.Fatal(err)
	}
	outDir := t.TempDir()
	start := time.Now()
	if err := receiver.StartReceive(code, outDir); err != nil {
		t.Fatal(err)
	}
	waitDone(t, receiverLog, "receive")
	waitDone(t, senderLog, "send")
	took := time.Since(start)
	if took < 5*time.Second {
		t.Fatalf("the transfer took only %s: not slow enough to prove anything", took)
	}
	want, _ := os.ReadFile(src)
	got, _ := os.ReadFile(filepath.Join(outDir, "slow.bin"))
	if !bytes.Equal(want, got) {
		t.Fatal("received content differs")
	}
	t.Logf("slow transfer took %s with a 4s idle limit and finished", took)
}

// TestOverwriteDeclinedIsReportedAsSkipped: refusing to overwrite a same-named
// file still ends the transfer without error, but the result says one file
// was skipped, does not list it as received, and the old file is untouched.
func TestOverwriteDeclinedIsReportedAsSkipped(t *testing.T) {
	srcDir := t.TempDir()
	srcA := writeRandomFile(t, srcDir, "same.bin", 300<<10)
	srcB := writeRandomFile(t, srcDir, "fresh.bin", 100<<10)
	outDir := t.TempDir()
	old := bytes.Repeat([]byte("old content "), 20000)
	if err := os.WriteFile(filepath.Join(outDir, "same.bin"), old, 0o644); err != nil {
		t.Fatal(err)
	}
	sender, senderLog := newTestApp()
	receiver, receiverLog := newTestApp()
	receiverLog.onAccept = func() { receiver.RespondAccept(true) }
	inner := receiver.tm.emit
	receiver.tm.emit = func(event string, data interface{}) {
		inner(event, data)
		if event == eventOverwrite {
			go receiver.RespondOverwrite(false)
		}
	}
	code, err := sender.StartSend([]string{srcA, srcB})
	if err != nil {
		t.Fatal(err)
	}
	if err := receiver.StartReceive(code, outDir); err != nil {
		t.Fatal(err)
	}
	p := waitDone(t, receiverLog, "receive")
	waitDone(t, senderLog, "send")
	if p.SkippedFiles != 1 || len(p.SkippedNames) != 1 || p.SkippedNames[0] != "same.bin" {
		t.Fatalf("skipped = %d %v, want 1 [same.bin]", p.SkippedFiles, p.SkippedNames)
	}
	for _, f := range p.Files {
		if f.Name == "same.bin" {
			t.Fatalf("the skipped file is listed as received: %+v", p.Files)
		}
	}
	if len(p.Files) != 1 || p.Files[0].Name != "fresh.bin" {
		t.Fatalf("received files = %+v, want only fresh.bin", p.Files)
	}
	got, _ := os.ReadFile(filepath.Join(outDir, "same.bin"))
	if !bytes.Equal(got, old) {
		t.Fatal("the existing file was changed although the overwrite was declined")
	}
	if _, err := os.Stat(filepath.Join(outDir, "fresh.bin")); err != nil {
		t.Fatalf("the other file was not received: %v", err)
	}
}

// TestSendAgainRightAfterCancel: cancelling mid-transfer and immediately
// sending again must work, with nothing stuck holding the one-transfer lock.
func TestSendAgainRightAfterCancel(t *testing.T) {
	outDir := t.TempDir()
	b := startBigSend(t, outDir, nil)
	b.sender.CancelTransfer()
	waitState(t, b.senderLog, "cancelled")
	if b.sender.IsTransferRunning() {
		t.Fatal("sender still marked running after cancelled")
	}
	if _, ended := waitEnd(b.receiverLog, 10*time.Second); !ended {
		t.Fatal("first receiver did not end")
	}

	src := writeRandomFile(t, t.TempDir(), "again.bin", 400<<10)
	b.sender.settings.ThrottleUpload = ""
	code, err := b.sender.StartSend([]string{src})
	if err != nil {
		t.Fatalf("sending again right after a cancel: %v", err)
	}
	receiver2, log2 := newTestApp()
	log2.onAccept = func() { receiver2.RespondAccept(true) }
	out2 := t.TempDir()
	if err := receiver2.StartReceive(code, out2); err != nil {
		t.Fatal(err)
	}
	waitDone(t, log2, "second receive")
	waitDone(t, b.senderLog, "second send")
	if st, err := os.Stat(filepath.Join(out2, "again.bin")); err != nil || st.Size() != 400<<10 {
		t.Fatalf("second transfer incomplete: %v %v", st, err)
	}
}
