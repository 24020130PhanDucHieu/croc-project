package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/schollz/croc/v11/src/croc"
	"github.com/schollz/croc/v11/src/utils"
)

// maxRuns bounds how many runs are kept; the oldest are dropped.
const maxRuns = 500

// maxNoteRunes bounds a run's note.
const maxNoteRunes = 200

// seriesPoint is the transfer speed at one moment (one per monitor poll).
type seriesPoint struct {
	T    int64   `json:"t"`    // ms since the transfer's data started
	Eff  float64 `json:"eff"`  // file bytes delivered per second
	Wire float64 `json:"wire"` // bytes on the wire per second
}

// runRecord is one saved benchmark run: a transfer (either side) or one
// preset of an in-app comparison. It holds measurements only, never file
// contents, and the file's base name only (no local path).
type runRecord struct {
	ID            string           `json:"id"`
	StartedAt     time.Time        `json:"startedAt"`
	Source        string           `json:"source"` // truyền | so sánh
	Side          string           `json:"side"`   // send | receive
	FileName      string           `json:"fileName"`
	SizeBytes     int64            `json:"sizeBytes"`
	Technique     croc.Technique   `json:"technique"`
	TechniqueName string           `json:"techniqueName"`
	RateLimitMbps float64          `json:"rateLimitMbps,omitempty"` // throttle or comparison bandwidth; 0 = none
	Relay         string           `json:"relay,omitempty"`         // relay the transfer went through
	DurationMs    int64            `json:"durationMs"`
	MBps          float64          `json:"mbps"`
	RawBytes      int64            `json:"rawBytes"`
	WireBytes     int64            `json:"wireBytes"`
	SavedPct      float64          `json:"savedPct"`
	CodecMix      map[string]int64 `json:"codecMix,omitempty"`
	Series        []seriesPoint    `json:"series,omitempty"`
	Decisions     map[string]int   `json:"decisions,omitempty"` // count per decision kind
	Chunks        int64            `json:"chunks"`
	HashOK        *bool            `json:"hashOk,omitempty"`
	Note          string           `json:"note,omitempty"`
	Status        string           `json:"status"` // completed | cancelled | error

	order int64 // insertion order, breaks ties between equal start times
}

// runStore keeps runs in memory and, when dir is set, one JSON file per run.
type runStore struct {
	mu    sync.Mutex
	dir   string // empty = memory only
	items []runRecord
	seq   int64
}

func runsPath() string {
	dir, err := utils.GetConfigDir(false)
	if err != nil {
		return ""
	}
	return filepath.Join(dir, "runs")
}

func newRunStore(dir string) *runStore {
	s := &runStore{dir: dir}
	if dir == "" {
		return s
	}
	_ = os.MkdirAll(dir, 0o755)
	files, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var r runRecord
		if json.Unmarshal(b, &r) != nil || r.ID == "" {
			continue // a corrupt run is skipped, never fatal
		}
		s.items = append(s.items, r)
	}
	s.sortLocked()
	s.trimLocked() // files left by an older build must not grow without bound
	return s
}

func (s *runStore) sortLocked() {
	sort.SliceStable(s.items, func(i, j int) bool {
		a, b := s.items[i], s.items[j]
		if !a.StartedAt.Equal(b.StartedAt) {
			return a.StartedAt.After(b.StartedAt)
		}
		return a.order > b.order // newest insertion first
	})
}

// trimLocked drops the oldest runs past the cap, from disk too.
func (s *runStore) trimLocked() {
	for len(s.items) > maxRuns {
		old := s.items[len(s.items)-1]
		s.items = s.items[:len(s.items)-1]
		if s.dir != "" {
			_ = os.Remove(s.file(old.ID))
		}
	}
}

// baseName keeps only the last element of a path of either separator style.
func baseName(p string) string {
	return path.Base(strings.ReplaceAll(p, `\`, "/"))
}

func (s *runStore) file(id string) string { return filepath.Join(s.dir, id+".json") }

func (s *runStore) writeLocked(r runRecord) {
	if s.dir == "" {
		return
	}
	if b, err := json.Marshal(r); err == nil {
		_ = os.WriteFile(s.file(r.ID), b, 0o644)
	}
}

// Add stores a run and returns its id. The newest runs are kept.
func (s *runStore) Add(r runRecord) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.seq++
	if r.ID == "" {
		r.ID = fmt.Sprintf("%d-%d", time.Now().UnixNano(), s.seq)
	}
	if r.StartedAt.IsZero() {
		r.StartedAt = time.Now()
	}
	r.FileName = baseName(r.FileName)
	r.order = s.seq
	s.items = append(s.items, r)
	s.sortLocked()
	s.trimLocked()
	if s.index(r.ID) >= 0 { // a backdated run older than all others may just have been dropped
		s.writeLocked(r)
	}
	return r.ID
}

// List returns the runs newest first, without their series.
func (s *runStore) List() []runRecord {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]runRecord, len(s.items))
	for i, r := range s.items {
		r.Series = nil
		out[i] = r
	}
	return out
}

// Get returns one run with its series.
func (s *runStore) Get(id string) (runRecord, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range s.items {
		if r.ID == id {
			return r, true
		}
	}
	return runRecord{}, false
}

func (s *runStore) index(id string) int {
	for i, r := range s.items {
		if r.ID == id {
			return i
		}
	}
	return -1
}

func (s *runStore) SetNote(id, note string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.index(id)
	if i < 0 {
		return fmt.Errorf("run %q not found", id)
	}
	if n := []rune(note); len(n) > maxNoteRunes {
		note = string(n[:maxNoteRunes])
	}
	s.items[i].Note = note
	s.writeLocked(s.items[i])
	return nil
}

func (s *runStore) Delete(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	i := s.index(id)
	if i < 0 {
		return fmt.Errorf("run %q not found", id)
	}
	s.items = append(s.items[:i], s.items[i+1:]...)
	if s.dir != "" {
		_ = os.Remove(s.file(id))
	}
	return nil
}

func (s *runStore) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.dir != "" {
		for _, r := range s.items {
			_ = os.Remove(s.file(r.ID))
		}
	}
	s.items = nil
}
