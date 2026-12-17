// ctx.go
package croc

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	log "github.com/schollz/croc/v11/src/logger"
	"github.com/schollz/croc/v11/src/message"
	"github.com/schollz/croc/v11/src/tcp"
	"github.com/schollz/croc/v11/src/utils"
)

const (
	// cancelFlushDelay is how long a cancelling side waits, after sending its
	// "transfer cancelled" message, before it closes its connections: closing a
	// socket that still holds unread data makes the OS reset the connection,
	// and a reset throws away what was just written before the relay forwarded it.
	cancelFlushDelay = 120 * time.Millisecond
	// cancelSendBudget caps how long a blocked farewell may delay a cancel.
	cancelSendBudget = 250 * time.Millisecond
)

// stop manages graceful shutdown
type stop struct {
	ctx        context.Context
	cancel     context.CancelFunc
	cancelOnce sync.Once
	doneOnce   sync.Once
	stopChan   chan struct{} //peerdiscovery
	run        func(debugLevel string, host string, port string, password string, banner ...string) (err error)
	hash       func(fname string, algorithm string, showProgress ...bool) (hash256 []byte, err error)
	gui        bool
}

// newStop creates a new stop manager instance
func newStop(ctx context.Context) *stop {
	s := &stop{
		stopChan: make(chan struct{}),
		run:      tcp.Run,
		hash:     utils.HashFile,
	}
	if ctx == nil {
		ctx = context.Background()
	}
	s.ctx, s.cancel = context.WithCancel(ctx)

	return s
}

func (c *Client) clientContext() context.Context {
	if c != nil && c.stop != nil && c.stop.ctx != nil {
		return c.stop.ctx
	}
	return context.Background()
}

func (s *stop) done() {
	<-s.ctx.Done()
	s.doneOnce.Do(func() {
		time.Sleep(time.Millisecond)
		close(s.stopChan)
		log.Trace("croc done")
	})
}

// NewCtx creates a client with context support
func NewCtx(ctx context.Context, ops Options) (*Client, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	// Create a regular c
	c, err := New(ops)
	if err != nil {
		return nil, err
	}
	c.stop = newStop(ctx)
	c.stop.gui = true
	c.stop.run = func(debugLevel string, host string, port string, password string, banner ...string) (err error) {
		return tcp.RunCtx(c.stop.ctx, debugLevel, host, port, password, banner...)
	}
	c.stop.hash = func(fname string, algorithm string, showProgress ...bool) (hash256 []byte, err error) {
		return utils.HashFileCtx(c.stop.ctx, fname, algorithm, showProgress...)
	}

	go func() {
		select {
		case <-ctx.Done():
			log.Trace("parent context canceled")
			// Notify the peer when possible, but never let a blocked best-effort
			// notification delay local shutdown. Closing every active connection
			// then wakes reads and writes that cannot select on the context.
			notified := make(chan struct{})
			go func() {
				c.SendError()
				close(notified)
			}()
			timer := time.NewTimer(25 * time.Millisecond)
			select {
			case <-notified:
				timer.Stop()
			case <-timer.C:
			}
			c.closeAttempt()
		case <-c.stopChan:
			// for stop goroutine
		}
		log.Trace("croc NewCtx done")
	}()

	return c, nil
}

// ctxErr checks whether it is necessary to interrupt my loops and goroutines
func (s *stop) ctxErr() error {
	select {
	case <-s.ctx.Done():
		return s.ctx.Err()
	default:
		return nil
	}
}

// Cancel initiates interruption of my loops and goroutines
func (s *stop) Cancel() {
	s.cancelOnce.Do(func() {
		log.Trace("croc Cancel")
		s.cancel()
	})
}

var farewellDisabled atomic.Bool

// SetFarewellDisabled is a test hook: while set, a side that cancels does not
// tell the other side (it only closes its connections), which is how a peer
// that vanished without a word is simulated. Returns a function that restores
// the previous setting.
func SetFarewellDisabled(disabled bool) (restore func()) {
	old := farewellDisabled.Swap(disabled)
	return func() { farewellDisabled.Store(old) }
}

// Cancel stops the transfer. When the other side is connected it is first told,
// explicitly, that this side cancelled; the connections are closed only after
// that, so the other side ends with a clear "cancelled" instead of seeing a
// dropped link and waiting for a peer that is not coming back.
func (c *Client) Cancel() {
	c.farewellOnce.Do(c.sendFarewell)
	c.stop.Cancel()
}

func (c *Client) sendFarewell() {
	if farewellDisabled.Load() || c.stop == nil || c.stop.ctx.Err() != nil || c.lifecycleSnapshot().Successful {
		return
	}
	control := c.connection(0)
	if c.Key == nil || control == nil {
		return
	}
	sent := make(chan struct{})
	go func() {
		message.Send(control, c.Key, message.Message{Type: message.TypeError, Message: peerMsgCancelled})
		close(sent)
	}()
	timer := time.NewTimer(cancelSendBudget)
	defer timer.Stop()
	select {
	case <-sent:
		time.Sleep(cancelFlushDelay)
	case <-timer.C:
	}
}

// SendError tells the peer to interrupt their loops and goroutines
func (c *Client) SendError() {
	control := c.connection(0)
	if c.Key != nil && control != nil {
		text := peerMsgRefused
		if c.stop != nil && c.stop.ctx.Err() != nil {
			if farewellDisabled.Load() {
				return
			}
			// we are the one stopping (user cancel): say so, so the other side
			// ends with a clear "cancelled" instead of waiting for us
			text = peerMsgCancelled
		}
		message.Send(control, c.Key, message.Message{
			Type:    message.TypeError,
			Message: text,
		})
		time.Sleep(time.Millisecond)
	}
}
