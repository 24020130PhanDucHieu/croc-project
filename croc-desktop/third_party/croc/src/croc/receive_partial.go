package croc

import (
	"errors"
	"os"
	"path"
	"sort"
	"sync"

	log "github.com/schollz/croc/v11/src/logger"
)

// receiveTracker remembers which files THIS transfer created on the receiving
// side and which of them were received completely. croc preallocates every
// file to its full size when the transfer of it starts, so after a cancel or a
// dropped connection a half-written file looks exactly like a complete one
// (right size, wrong content). When a receive fails, the files that this
// transfer created and did not finish are removed, so nothing that is not the
// real file is left behind.
//
// Only files created here (exclusive create, the name did not exist) are
// tracked: a file that was already in the folder and is being overwritten or
// resumed is never deleted. Overwriting an existing file that is cut short
// cannot be undone (croc writes into it in place), and that limit remains.
type receiveTracker struct {
	mu        sync.Mutex
	created   map[string]bool
	finished  map[string]bool
	discarded []string
}

func (t *receiveTracker) markCreated(p string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.created == nil {
		t.created = map[string]bool{}
	}
	t.created[p] = true
}

func (t *receiveTracker) markFinished(p string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.finished == nil {
		t.finished = map[string]bool{}
	}
	t.finished[p] = true
}

func (t *receiveTracker) unfinished() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	var out []string
	for p := range t.created {
		if !t.finished[p] {
			out = append(out, p)
		}
	}
	sort.Strings(out)
	return out
}

// DiscardedPartialFiles lists (relative to the receive folder) the unfinished
// files that were removed after the receive failed.
func (c *Client) DiscardedPartialFiles() []string {
	c.received.mu.Lock()
	defer c.received.mu.Unlock()
	return append([]string(nil), c.received.discarded...)
}

// SkippedFiles lists (relative to the receive folder) the files of the offer
// that were not received because the user refused to overwrite or resume them.
// A receive that skipped files still ends successfully; this is how a caller
// tells "everything arrived" from "some files were skipped".
func (c *Client) SkippedFiles() []string {
	var out []string
	for _, fi := range c.FilesToTransfer {
		if fi.declined {
			out = append(out, path.Join(fi.FolderRemote, fi.Name))
		}
	}
	return out
}

// discardUnfinishedFiles removes the files this transfer left half-written.
// Called once the receive is over, with the transfer already failed.
func (c *Client) discardUnfinishedFiles() {
	paths := c.received.unfinished()
	if len(paths) == 0 {
		return
	}
	// stop every writer and release the file handles first (Windows cannot
	// delete an open file), then delete
	c.stop.Cancel()
	c.closeAttempt()
	root, err := c.receiveFilesystem()
	if err != nil {
		log.Debugf("cannot open the receive folder to remove unfinished files: %v", err)
		return
	}
	for _, p := range paths {
		if err := root.Remove(p); err != nil && !errors.Is(err, os.ErrNotExist) {
			log.Warnf("could not remove unfinished file %s: %v", p, err)
			continue
		}
		log.Debugf("removed unfinished file %s", p)
		c.received.mu.Lock()
		c.received.discarded = append(c.received.discarded, p)
		delete(c.received.created, p)
		c.received.mu.Unlock()
	}
}
