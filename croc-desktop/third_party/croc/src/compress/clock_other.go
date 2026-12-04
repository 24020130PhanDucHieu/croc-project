//go:build !windows

package compress

import "time"

var clockBase = time.Now()

// Tick returns an opaque high-resolution timestamp. Pass it to Elapsed.
func Tick() int64 { return int64(time.Since(clockBase)) }

// Elapsed returns the time since a Tick. Safe for concurrent use.
func Elapsed(since int64) time.Duration { return time.Duration(Tick() - since) }
