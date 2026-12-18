package receivefs

import (
	"os"
	"syscall"
	"time"
)

// SetFileModTime sets the access and modification time through an open,
// writable handle. Reopening a freshly written file by name, as Chtimes does,
// can stall for milliseconds per file on Windows while it is being scanned.
func SetFileModTime(f *os.File, modTime time.Time) error {
	ft := syscall.NsecToFiletime(modTime.UnixNano())
	return syscall.SetFileTime(syscall.Handle(f.Fd()), nil, &ft, &ft)
}
