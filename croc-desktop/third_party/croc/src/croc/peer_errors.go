package croc

import (
	"errors"
	"fmt"
	"sync/atomic"
	"time"

	log "github.com/schollz/croc/v11/src/logger"
)

// Typed endings of a transfer, so a caller (the GUI) can tell them apart with
// errors.Is and word the message itself instead of parsing croc's text.
var (
	// ErrPeerCancelled: the other side cancelled the transfer on purpose and
	// told us so (an explicit error message on the control channel).
	ErrPeerCancelled = errors.New("peer cancelled the transfer")
	// ErrPeerDisconnected: the other side went silent or its connection broke
	// and it did not come back in time.
	ErrPeerDisconnected = errors.New("peer disconnected")
	// ErrWaitTimeout: a sender waited for a recipient longer than allowed.
	ErrWaitTimeout = errors.New("wait timeout: no recipient joined in time")
	// ErrBadMessage: a control message could not be decoded (corrupt, truncated
	// or sent by an incompatible version).
	ErrBadMessage = errors.New("received a message that could not be decoded")
)

// Text of the error message a side sends before it leaves on purpose. An
// unmodified croc prints any error message it receives and stops, so both are
// safe for older peers; "refusing files" is the text croc itself has always
// used, "transfer cancelled" is how a side that stops mid-flight says so.
const (
	peerMsgRefused   = "refusing files"
	peerMsgCancelled = "transfer cancelled"
)

// peerError is an error message received from the other side.
type peerError struct {
	msg  string
	kind error
}

func (e peerError) Error() string { return "peer error: " + e.msg }
func (e peerError) Unwrap() error { return e.kind }

// newPeerError wraps an error message received from the other side. A
// "transfer cancelled" message is a cancellation. So is any message a receiver
// gets from a sender: a sender never refuses anything (refusing is the
// receiver's decision), so an older croc that says "refusing files" when it
// stops can only mean it stopped.
func newPeerError(msg string, fromSender bool) error {
	e := peerError{msg: msg}
	if msg == peerMsgCancelled || fromSender {
		e.kind = ErrPeerCancelled
	}
	return e
}

// badMessageError keeps croc's wording ("problem with decoding: ...") for logs
// and older string matching while matching ErrBadMessage with errors.Is.
type badMessageError struct{ err error }

func (e badMessageError) Error() string { return fmt.Sprintf("problem with decoding: %v", e.err) }
func (e badMessageError) Unwrap() []error {
	return []error{ErrBadMessage, e.err}
}

// Timing knobs. Variables so tests can shorten them; set them through the
// Set... functions, which are safe while no transfer is running.
var (
	waitForRecipientTimeout atomic.Int64 // sender waits this long for a recipient
	transferIdleTimeout     atomic.Int64 // no byte of real traffic this long = peer lost
	reconnectIdleTimeout    atomic.Int64 // a reconnect attempt that hears nothing this long ends the transfer
	peerSignalGrace         atomic.Int64 // wait for the peer's explicit message before treating a closed data link as a drop
)

const (
	// DefaultWaitForRecipientTimeout is how long a sender waits for someone to
	// enter its code.
	DefaultWaitForRecipientTimeout = 15 * time.Minute
	// DefaultTransferIdleTimeout is how long a receiver tolerates not getting
	// a single data chunk or control message (relay keepalives do not count)
	// while it expects data. It is time without any byte, not a speed floor:
	// a slow link that keeps delivering never trips it.
	DefaultTransferIdleTimeout = 45 * time.Second
	// DefaultReconnectIdleTimeout bounds the wait for a vanished peer in the
	// reconnect that follows an idle drop.
	DefaultReconnectIdleTimeout = 20 * time.Second
	// DefaultPeerSignalGrace is how long a closed data link waits for the
	// control message that explains it (cancel) before it is called a drop.
	DefaultPeerSignalGrace = time.Second
)

func init() {
	waitForRecipientTimeout.Store(int64(DefaultWaitForRecipientTimeout))
	transferIdleTimeout.Store(int64(DefaultTransferIdleTimeout))
	reconnectIdleTimeout.Store(int64(DefaultReconnectIdleTimeout))
	peerSignalGrace.Store(int64(DefaultPeerSignalGrace))
}

func setDuration(v *atomic.Int64, d time.Duration) (restore func()) {
	old := v.Swap(int64(d))
	return func() { v.Store(old) }
}

// SetWaitForRecipientTimeout changes how long a sender waits for a recipient
// (<= 0 disables the limit) and returns a function that restores the old value.
func SetWaitForRecipientTimeout(d time.Duration) (restore func()) {
	return setDuration(&waitForRecipientTimeout, d)
}

// SetTransferIdleTimeout changes the receiver's no-traffic limit (<= 0 disables
// it) and returns a function that restores the old value.
func SetTransferIdleTimeout(d time.Duration) (restore func()) {
	return setDuration(&transferIdleTimeout, d)
}

// SetReconnectIdleTimeout changes how long a reconnect waits for a peer that
// has not come back.
func SetReconnectIdleTimeout(d time.Duration) (restore func()) {
	return setDuration(&reconnectIdleTimeout, d)
}

func duration(v *atomic.Int64) time.Duration { return time.Duration(v.Load()) }

// peerWatch is the receiver's view of whether the sender is still there.
type peerWatch struct {
	lastTraffic atomic.Int64 // unix nano of the last real byte: data chunk or control message
	busy        atomic.Int32 // >0 while the control loop works on a message (hashing, prompts)
	attemptNo   atomic.Int32 // 0 for the first connection, n for the n-th reconnect
}

// touchPeer records real traffic from the peer; relay keepalives must not call it.
func (c *Client) touchPeer(attempt *transferAttemptState) {
	c.peer.lastTraffic.Store(time.Now().UnixNano())
	if attempt != nil {
		attempt.traffic.Store(true)
	}
}

// watchPeerIdle ends a receive whose sender went silent without saying so.
//
// A sender that cancels says so (ErrPeerCancelled) and a closed connection is
// noticed at once; this is the backstop for a peer that simply stops, which
// the relay's own keepalives hide: the connection looks alive but nothing
// real arrives. It measures time without ANY real byte (data chunk or control
// message), never speed, so a slow link that keeps delivering is not touched,
// and it stands still while the control loop is busy locally (hashing an
// existing file, waiting for the user's answer).
func (c *Client) watchPeerIdle(attempt *transferAttemptState) {
	if c.Options.IsSender {
		return
	}
	idle := duration(&transferIdleTimeout)
	if idle <= 0 {
		return
	}
	c.touchPeer(nil)
	tick := min(max(idle/10, 5*time.Millisecond), time.Second)
	ticker := time.NewTicker(tick)
	defer ticker.Stop()
	for {
		select {
		case <-attempt.done:
			return
		case <-c.stop.ctx.Done():
			return
		case <-ticker.C:
		}
		if c.peer.busy.Load() > 0 {
			c.touchPeer(nil)
			continue
		}
		state := c.lifecycleSnapshot()
		limit := idle
		expecting := state.RecipientRequested && !state.Successful
		if !expecting && c.peer.attemptNo.Load() > 0 && !state.FileInfoTransferred {
			// a reconnect waiting for the sender to show up again
			expecting, limit = true, duration(&reconnectIdleTimeout)
		}
		if !expecting {
			c.touchPeer(nil)
			continue
		}
		quiet := time.Since(time.Unix(0, c.peer.lastTraffic.Load()))
		if quiet < limit {
			continue
		}
		log.Debugf("no traffic from the sender for %s, giving up on this connection", quiet.Round(time.Millisecond))
		lost := fmt.Errorf("%w: nothing received for %s", ErrPeerDisconnected, quiet.Round(time.Second))
		if attempt.traffic.Load() {
			attempt.report(transferDisconnectError{err: lost}) // it was alive: reconnect once
		} else {
			attempt.report(lost) // nobody answered the reconnect: give up
		}
		return
	}
}

// startRecipientWait returns a channel that is closed when the sender has
// waited the allowed time and nobody has joined. Once any message from a
// recipient arrives the wait is over for good: from then on the transfer is
// governed by the connection, not by this limit. A manual cancel does not need
// it (the context ends the send at once).
func (c *Client) startRecipientWait() <-chan struct{} {
	expired := make(chan struct{})
	limit := duration(&waitForRecipientTimeout)
	if limit <= 0 {
		return expired // never closed: no limit
	}
	go func() {
		timer := time.NewTimer(limit)
		defer timer.Stop()
		select {
		case <-timer.C:
			if !c.peerJoined.Load() {
				close(expired)
			}
		case <-c.stop.ctx.Done():
		}
	}()
	return expired
}
