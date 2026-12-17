package croc

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/schollz/croc/v11/src/message"
)

func TestUndecodableMessageIsErrBadMessage(t *testing.T) {
	c := &Client{Key: make([]byte, 32)}
	_, err := c.processMessage([]byte("this is not a croc message"), &transferAttemptState{})
	if !errors.Is(err, ErrBadMessage) {
		t.Fatalf("error = %v, want ErrBadMessage", err)
	}
	if !strings.Contains(err.Error(), "problem with decoding") {
		t.Fatalf("the wording older callers match on is gone: %v", err)
	}
}

func TestPeerErrorKinds(t *testing.T) {
	for _, fromSender := range []bool{true, false} {
		if err := newPeerError(peerMsgCancelled, fromSender); !errors.Is(err, ErrPeerCancelled) {
			t.Fatalf("%v is not ErrPeerCancelled", err)
		}
	}
	// the receiver refusing the offer is not a cancellation (the sender sees it)
	for _, msg := range []string{peerMsgRefused, "something else"} {
		err := newPeerError(msg, false)
		if errors.Is(err, ErrPeerCancelled) {
			t.Fatalf("%q must not look like a cancellation", msg)
		}
		if !strings.Contains(err.Error(), msg) {
			t.Fatalf("%q lost from %v", msg, err)
		}
	}
	// but a sender never refuses: whatever an older sender says when it stops
	// ("refusing files"), the receiver learns the sender cancelled
	if err := newPeerError(peerMsgRefused, true); !errors.Is(err, ErrPeerCancelled) {
		t.Fatalf("an older sender's stop message was not a cancellation: %v", err)
	}
}

func TestReceivedErrorMessageEndsTheReceive(t *testing.T) {
	// (receiver, message, is it a cancellation)
	for _, tc := range []struct {
		isSender bool
		msg      string
		cancel   bool
	}{
		{false, peerMsgCancelled, true},
		{false, peerMsgRefused, true}, // a receiver hearing from a sender
		{true, peerMsgCancelled, true},
		{true, peerMsgRefused, false}, // a sender hearing the receiver decline
	} {
		key := make([]byte, 32)
		payload, err := message.Encode(key, message.Message{Type: message.TypeError, Message: tc.msg})
		if err != nil {
			t.Fatal(err)
		}
		c := &Client{Key: key, stop: newStop(context.Background()), Options: Options{IsSender: tc.isSender}}
		done, err := c.processMessage(payload, &transferAttemptState{})
		if !done || err == nil || errors.Is(err, ErrPeerCancelled) != tc.cancel {
			t.Fatalf("%+v: done=%v err=%v", tc, done, err)
		}
	}
}

func TestReceiveTrackerKeepsFinishedFiles(t *testing.T) {
	var tr receiveTracker
	tr.markCreated("done.bin")
	tr.markCreated("half.bin")
	tr.markFinished("done.bin")
	if got := tr.unfinished(); len(got) != 1 || got[0] != "half.bin" {
		t.Fatalf("unfinished = %v, want [half.bin]", got)
	}
}

func TestDiscardUnfinishedFilesRemovesOnlyOurHalfFiles(t *testing.T) {
	dir := t.TempDir()
	for name, body := range map[string]string{"half.bin": "partial", "done.bin": "complete", "old.bin": "was here before"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	old, _ := os.Getwd()
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(old)
	c := &Client{stop: newStop(context.Background()), receiveMutex: &sync.Mutex{}, mutex: &sync.Mutex{}}
	defer c.closeReceiveFilesystem()
	c.received.markCreated("half.bin")
	c.received.markCreated("done.bin")
	c.received.markFinished("done.bin")
	// old.bin was never created by this transfer, so it is never tracked
	c.discardUnfinishedFiles()
	if _, err := os.Stat(filepath.Join(dir, "half.bin")); !os.IsNotExist(err) {
		t.Fatalf("half.bin still there: %v", err)
	}
	for _, keep := range []string{"done.bin", "old.bin"} {
		if _, err := os.Stat(filepath.Join(dir, keep)); err != nil {
			t.Fatalf("%s must stay: %v", keep, err)
		}
	}
	if got := c.DiscardedPartialFiles(); len(got) != 1 || got[0] != "half.bin" {
		t.Fatalf("discarded = %v", got)
	}
}

func TestSkippedFilesListsDeclinedOnly(t *testing.T) {
	c := &Client{FilesToTransfer: []FileInfo{
		{Name: "a.txt", FolderRemote: "."},
		{Name: "b.txt", FolderRemote: "sub", declined: true},
	}}
	if got := c.SkippedFiles(); len(got) != 1 || got[0] != "sub/b.txt" {
		t.Fatalf("skipped = %v", got)
	}
}

func TestIdleWatchReportsSilentPeerOnlyWhenExpectingData(t *testing.T) {
	defer SetTransferIdleTimeout(300 * time.Millisecond)()
	c := &Client{stop: newStop(context.Background())}
	attempt := &transferAttemptState{errc: make(chan error, 1), done: make(chan struct{})}
	defer close(attempt.done)
	go c.watchPeerIdle(attempt)

	// not expecting data (e.g. waiting for the user's answer): silence is fine
	select {
	case err := <-attempt.errc:
		t.Fatalf("reported %v while no data was expected", err)
	case <-time.After(900 * time.Millisecond):
	}

	// the receiver asked for data and nothing arrives
	c.updateLifecycle(func(s *transferLifecycle) { s.RecipientRequested = true })
	select {
	case err := <-attempt.errc:
		if !errors.Is(err, ErrPeerDisconnected) {
			t.Fatalf("error = %v, want ErrPeerDisconnected", err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("a silent peer was never reported")
	}
}

func TestIdleWatchIgnoresASlowButLivePeer(t *testing.T) {
	defer SetTransferIdleTimeout(400 * time.Millisecond)()
	c := &Client{stop: newStop(context.Background())}
	c.updateLifecycle(func(s *transferLifecycle) { s.RecipientRequested = true })
	attempt := &transferAttemptState{errc: make(chan error, 1), done: make(chan struct{})}
	defer close(attempt.done)
	go c.watchPeerIdle(attempt)
	deadline := time.After(1600 * time.Millisecond) // 4x the limit, one byte every 150 ms
	tick := time.NewTicker(150 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case err := <-attempt.errc:
			t.Fatalf("a live, slow peer was reported: %v", err)
		case <-tick.C:
			c.touchPeer(attempt)
		case <-deadline:
			return
		}
	}
}
