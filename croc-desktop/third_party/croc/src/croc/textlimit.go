package croc

import (
	"errors"
	"io"
)

// maxReceivedText caps text received into memory (a peer can announce any size).
var maxReceivedText int64 = 64 << 20

// ErrTextTooLarge is returned when received text exceeds maxReceivedText.
var ErrTextTooLarge = errors.New("received text is too large (limit 64 MiB)")

func readAllLimited(r io.Reader, limit int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, ErrTextTooLarge
	}
	return b, nil
}
