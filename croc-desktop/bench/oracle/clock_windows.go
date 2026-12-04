//go:build windows

package oracle

import (
	"syscall"
	"time"
	"unsafe"
)

// Go's time.Now on Windows ticks at about 0.5 ms, far coarser than a 32 KiB
// encode (10-100 µs). QueryPerformanceCounter ticks at about 100 ns.
var (
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	procQPC  = kernel32.NewProc("QueryPerformanceCounter")
	procQPF  = kernel32.NewProc("QueryPerformanceFrequency")
	qpcFreq  = func() int64 {
		var f int64
		procQPF.Call(uintptr(unsafe.Pointer(&f)))
		return f
	}()
)

// tick returns an opaque high-resolution timestamp; use elapsed to compare two.
func tick() int64 {
	var v int64
	procQPC.Call(uintptr(unsafe.Pointer(&v)))
	return v
}

// elapsed returns the time since a tick.
func elapsed(since int64) time.Duration {
	d := tick() - since
	return time.Duration(float64(d) / float64(qpcFreq) * float64(time.Second))
}
