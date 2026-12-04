//go:build windows

package compress

import (
	"syscall"
	"time"
	"unsafe"
)

// Go's time.Now on Windows ticks at about 0.5 ms, far coarser than encoding a
// 32 KiB chunk (10-100 µs). QueryPerformanceCounter ticks at about 100 ns.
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

// Tick returns an opaque high-resolution timestamp. Pass it to Elapsed.
func Tick() int64 {
	var v int64
	procQPC.Call(uintptr(unsafe.Pointer(&v)))
	return v
}

// Elapsed returns the time since a Tick. Safe for concurrent use.
func Elapsed(since int64) time.Duration {
	d := Tick() - since
	return time.Duration(float64(d) / float64(qpcFreq) * float64(time.Second))
}
