package croc

import (
	"bytes"
	"errors"
	"testing"
)

func TestReadAllLimited(t *testing.T) {
	b, err := readAllLimited(bytes.NewReader([]byte("hello")), 5)
	if err != nil || string(b) != "hello" {
		t.Fatalf("at limit: %q %v", b, err)
	}
	_, err = readAllLimited(bytes.NewReader([]byte("hello!")), 5)
	if !errors.Is(err, ErrTextTooLarge) {
		t.Fatalf("over limit err = %v", err)
	}
}
