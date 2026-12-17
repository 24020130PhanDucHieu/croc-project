package main

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/schollz/croc/v11/src/croc"
)

func shortBudget(t *testing.T, d time.Duration) {
	t.Helper()
	old := connectingBudget
	connectingBudget = d
	t.Cleanup(func() { connectingBudget = old })
}

func TestConnectingWatchdogEndsStuckReceive(t *testing.T) {
	shortBudget(t, 2*time.Second)
	a, l := newTestAppDefault()
	a.settings.RelayAddress = blackholeRelay(t)
	a.settings.RelayAddress6 = ""
	if err := a.StartReceive("1234-watchdog-blackhole-code", t.TempDir()); err != nil {
		t.Fatal(err)
	}
	select {
	case e := <-l.errs:
		if !strings.Contains(e, "Không tìm thấy phiên với mã này") {
			t.Fatalf("error = %q, want the connecting-timeout text", e)
		}
	case <-time.After(15 * time.Second):
		t.Fatal("a receive stuck connecting was not ended by the watchdog")
	}
	if a.IsTransferRunning() {
		t.Fatal("transfer still running after the watchdog fired")
	}
}

func TestWatchdogStopsWhenPhaseAdvances(t *testing.T) {
	shortBudget(t, 300*time.Millisecond)
	a, _ := newTestApp()
	if _, err := a.tm.tryStart(false); err != nil {
		t.Fatal(err)
	}
	defer a.tm.reset()
	a.tm.hooks().OnStateChange("waiting")
	time.Sleep(900 * time.Millisecond)
	a.tm.mu.Lock()
	timedOut, running := a.tm.timedOut, a.tm.running
	a.tm.mu.Unlock()
	if timedOut || !running {
		t.Fatalf("a transfer past connecting was cut: timedOut=%v running=%v", timedOut, running)
	}
}

func TestWatchdogAndCancelRaceGivesOneTerminalEvent(t *testing.T) {
	shortBudget(t, 40*time.Millisecond)
	a, l := newTestApp()
	if _, err := a.tm.tryStart(false); err != nil {
		t.Fatal(err)
	}
	a.tm.hooks().OnStateChange("connecting")
	time.Sleep(40 * time.Millisecond) // the watchdog and the user's Cancel meet here
	a.tm.cancelTransfer()
	a.tm.finish(context.Canceled)

	terminal := 0
	deadline := time.After(500 * time.Millisecond)
	for done := false; !done; {
		select {
		case s := <-l.states:
			if s == "cancelled" {
				terminal++
			}
		case <-l.errs:
			terminal++
		case <-deadline:
			done = true
		}
	}
	if terminal != 1 {
		t.Fatalf("%d terminal events, want exactly 1", terminal)
	}
}

// While the receiver shows the accept or overwrite prompt croc is still in
// "connecting": the wait is the user's, not the network's.
func TestWatchdogStopsWhilePromptingTheUser(t *testing.T) {
	for _, prompt := range []string{"accept", "overwrite"} {
		t.Run(prompt, func(t *testing.T) {
			shortBudget(t, 200*time.Millisecond)
			a, _ := newTestApp()
			if _, err := a.tm.tryStart(false); err != nil {
				t.Fatal(err)
			}
			defer a.tm.reset()
			h := a.tm.hooks()
			go func() {
				if prompt == "accept" {
					h.OnAcceptRequest(croc.AcceptRequest{})
				} else {
					h.OnOverwriteRequest("x.txt", 0)
				}
			}()
			time.Sleep(700 * time.Millisecond)
			a.tm.mu.Lock()
			timedOut := a.tm.timedOut
			a.tm.mu.Unlock()
			if timedOut {
				t.Fatalf("the watchdog fired while the %s prompt was open", prompt)
			}
		})
	}
}

// a transfer that finished fine must be reported as done even if the timer
// fired in the same instant
func TestFinishWithoutErrorIgnoresTimeout(t *testing.T) {
	a, l := newTestApp()
	if _, err := a.tm.tryStart(true); err != nil {
		t.Fatal(err)
	}
	a.tm.mu.Lock()
	a.tm.timedOut = true
	a.tm.mu.Unlock()
	a.tm.finish(nil)
	select {
	case <-l.done:
	case e := <-l.errs:
		t.Fatalf("a successful transfer was reported as an error: %s", e)
	case <-time.After(2 * time.Second):
		t.Fatal("no terminal event")
	}
}
