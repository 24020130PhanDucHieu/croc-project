//go:build !windows

package receivefs

import (
	"errors"
	"os"
	"time"
)

// SetFileModTime is only implemented on Windows; callers fall back to Chtimes.
func SetFileModTime(*os.File, time.Time) error {
	return errors.ErrUnsupported
}
