package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGuardStdStreamsReplacesClosedAndNil(t *testing.T) {
	closed, err := os.Create(filepath.Join(t.TempDir(), "x"))
	if err != nil {
		t.Fatal(err)
	}
	closed.Close() // writes and Stat now fail, like an invalid console handle
	var nilFile *os.File
	good, err := os.Create(filepath.Join(t.TempDir(), "y"))
	if err != nil {
		t.Fatal(err)
	}
	defer good.Close()
	keep := good

	guardStdStreams(&closed, &nilFile, &good)

	for name, f := range map[string]*os.File{"closed": closed, "nil": nilFile} {
		if f == nil {
			t.Fatalf("%s stream was not replaced", name)
		}
		if _, err := f.WriteString("progress"); err != nil {
			t.Fatalf("%s stream still fails to write: %v", name, err)
		}
	}
	if good != keep {
		t.Fatal("a working stream must be left alone")
	}
}
