package main

import "os"

// The Windows release is linked with -H windowsgui, so the process has no
// console and its stdout/stderr handles are invalid. The embedded croc code
// writes progress to os.Stderr and treats a failed write as a transfer error
// ("write /dev/stderr: The handle is invalid."). Point any unusable standard
// stream at the null device so those writes succeed and are discarded.
func init() {
	guardStdStreams(&os.Stdout, &os.Stderr)
}

func guardStdStreams(files ...**os.File) {
	for _, fp := range files {
		if usable(*fp) {
			continue
		}
		if null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0); err == nil {
			*fp = null
		}
	}
}

// usable reports whether f can be written to: a nil file or one whose handle
// the OS rejects (Stat fails) cannot.
func usable(f *os.File) bool {
	if f == nil {
		return false
	}
	_, err := f.Stat()
	return err == nil
}
