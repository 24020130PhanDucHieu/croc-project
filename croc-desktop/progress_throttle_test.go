package main

import (
	"sync"
	"testing"

	"github.com/schollz/croc/v11/src/croc"
)

func TestProgressEventsThrottled(t *testing.T) {
	tm := newTransferManager()
	var mu sync.Mutex
	emitted := 0
	tm.emit = func(ev string, _ interface{}) {
		if ev == eventProgress {
			mu.Lock()
			emitted++
			mu.Unlock()
		}
	}
	h := tm.hooks()
	for i := 1; i <= 300; i++ { // ~one event per 32 KiB chunk, back to back
		h.OnProgress(croc.ProgressEvent{Filename: "a.bin", BytesDone: int64(i) * 32768, BytesTotal: 400 * 32768})
	}
	mu.Lock()
	burst := emitted
	mu.Unlock()
	if burst > 3 {
		t.Fatalf("%d progress events emitted for a 300-chunk burst, want <= 3", burst)
	}
	h.OnProgress(croc.ProgressEvent{Filename: "a.bin", BytesDone: 400 * 32768, BytesTotal: 400 * 32768})
	h.OnProgress(croc.ProgressEvent{Filename: "b.bin", BytesDone: 1, BytesTotal: 10})
	mu.Lock()
	defer mu.Unlock()
	if emitted != burst+2 {
		t.Errorf("file completion and file change must always be emitted: %d -> %d", burst, emitted)
	}
	if tm.lastProgress == nil || tm.lastProgress.Filename != "b.bin" {
		t.Errorf("history tracking must still see every event")
	}
}
