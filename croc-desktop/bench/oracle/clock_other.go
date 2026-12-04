//go:build !windows

package oracle

import "time"

var base = time.Now()

// tick returns an opaque high-resolution timestamp; use elapsed to compare two.
func tick() int64 { return int64(time.Since(base)) }

// elapsed returns the time since a tick.
func elapsed(since int64) time.Duration { return time.Duration(tick() - since) }
