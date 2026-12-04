//go:build windows

package main

import (
	"runtime"
	"syscall"
)

const (
	esContinuous     = 0x80000000
	esSystemRequired = 0x00000001
)

// keepAwake asks Windows not to sleep while this process runs. It changes no
// power setting: the request ends when the process (its locked thread) exits.
func keepAwake() {
	runtime.LockOSThread() // the request is tied to this thread; main never unlocks
	k32 := syscall.NewLazyDLL("kernel32.dll")
	k32.NewProc("SetThreadExecutionState").Call(uintptr(esContinuous | esSystemRequired))
}
