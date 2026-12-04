package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/schollz/croc/v11/src/croc"
)

func rec(file string, at time.Time) runRecord {
	return runRecord{StartedAt: at, Source: "truyền", Side: "send", FileName: file, SizeBytes: 100,
		Technique: croc.DefaultTechnique(), TechniqueName: "Tối ưu", DurationMs: 1000, MBps: 1,
		Series: []seriesPoint{{T: 0, Eff: 1, Wire: 1}, {T: 250, Eff: 2, Wire: 1}}, Status: "completed"}
}

func TestRunStoreAddListNewestFirst(t *testing.T) {
	s := newRunStore("")
	now := time.Now()
	s.Add(rec("a.log", now.Add(-2*time.Minute)))
	s.Add(rec("b.log", now))
	s.Add(rec("c.log", now.Add(-time.Minute)))
	got := s.List()
	if len(got) != 3 || got[0].FileName != "b.log" || got[1].FileName != "c.log" || got[2].FileName != "a.log" {
		t.Fatalf("order %+v", got)
	}
	if got[0].ID == "" || got[0].ID == got[1].ID {
		t.Errorf("runs need distinct ids: %q %q", got[0].ID, got[1].ID)
	}
	if got[0].Series != nil {
		t.Error("List must not carry the series (kept light); Get does")
	}
	full, ok := s.Get(got[0].ID)
	if !ok || len(full.Series) != 2 {
		t.Errorf("Get lost the series: %+v ok=%v", full, ok)
	}
}

func TestRunStorePersistsAndSkipsCorruptFiles(t *testing.T) {
	dir := t.TempDir()
	s := newRunStore(dir)
	id := s.Add(rec("keep.log", time.Now()))
	if err := os.WriteFile(filepath.Join(dir, "broken.json"), []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}
	s2 := newRunStore(dir)
	got := s2.List()
	if len(got) != 1 || got[0].ID != id || got[0].FileName != "keep.log" {
		t.Fatalf("reload %+v", got)
	}
}

func TestRunStoreCapDropsOldest(t *testing.T) {
	dir := t.TempDir()
	s := newRunStore(dir)
	base := time.Now().Add(-time.Hour)
	for i := 0; i < maxRuns+5; i++ {
		s.Add(rec("f.log", base.Add(time.Duration(i)*time.Second)))
	}
	got := s.List()
	if len(got) != maxRuns {
		t.Fatalf("%d runs, want cap %d", len(got), maxRuns)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.json"))
	if len(files) != maxRuns {
		t.Errorf("%d files on disk, want %d: dropped runs must be removed from disk too", len(files), maxRuns)
	}
	if !got[len(got)-1].StartedAt.After(base.Add(4 * time.Second)) {
		t.Error("the oldest runs should be the ones dropped")
	}
}

func TestRunStoreNoteDeleteClear(t *testing.T) {
	dir := t.TempDir()
	s := newRunStore(dir)
	a := s.Add(rec("a.log", time.Now()))
	b := s.Add(rec("b.log", time.Now().Add(time.Second)))
	if err := s.SetNote(a, "lần đo chuẩn"); err != nil {
		t.Fatal(err)
	}
	if r, _ := newRunStore(dir).Get(a); r.Note != "lần đo chuẩn" {
		t.Errorf("note not persisted: %q", r.Note)
	}
	if err := s.Delete(b); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.Get(b); ok {
		t.Error("deleted run still there")
	}
	s.Clear()
	if len(s.List()) != 0 {
		t.Error("clear left runs")
	}
	if files, _ := filepath.Glob(filepath.Join(dir, "*.json")); len(files) != 0 {
		t.Errorf("clear left %d files", len(files))
	}
	if err := s.SetNote("nope", "x"); err == nil {
		t.Error("note on an unknown run must fail")
	}
}

func TestRunStoreKeepsOnlyBaseName(t *testing.T) {
	s := newRunStore("")
	for _, p := range []string{`D:\croc-test\secret dir\a.log`, "/home/u/private/b.log", "plain.log"} {
		id := s.Add(rec(p, time.Now()))
		r, _ := s.Get(id)
		if r.FileName == p && p != "plain.log" || filepath.Base(r.FileName) != r.FileName || r.FileName == "" {
			t.Errorf("%q stored as %q", p, r.FileName)
		}
	}
}

func TestRunStoreBackdatedRunBeyondCapIsNotPersisted(t *testing.T) {
	dir := t.TempDir()
	s := newRunStore(dir)
	recent := time.Now()
	for i := 0; i < maxRuns; i++ {
		s.Add(rec("f.log", recent.Add(time.Duration(i)*time.Millisecond)))
	}
	old := s.Add(rec("old.log", recent.Add(-48*time.Hour))) // older than every stored run
	if _, ok := s.Get(old); ok {
		t.Fatal("a run older than all stored runs must be dropped at the cap")
	}
	if _, err := os.Stat(filepath.Join(dir, old+".json")); err == nil {
		t.Fatal("the dropped run's file was still written: it would come back after a restart")
	}
	if n := len(newRunStore(dir).List()); n != maxRuns {
		t.Fatalf("%d runs after restart, want %d", n, maxRuns)
	}
}

func TestRunStoreTrimsOrphanFilesOnLoad(t *testing.T) {
	dir := t.TempDir()
	s := newRunStore(dir)
	base := time.Now()
	for i := 0; i < maxRuns+7; i++ { // simulate files left by an older build
		r := rec("f.log", base.Add(time.Duration(i)*time.Second))
		r.ID = fmt.Sprintf("x%04d", i)
		s.writeLocked(r)
	}
	loaded := newRunStore(dir)
	if n := len(loaded.List()); n != maxRuns {
		t.Fatalf("%d runs loaded, want the cap %d", n, maxRuns)
	}
	if files, _ := filepath.Glob(filepath.Join(dir, "*.json")); len(files) != maxRuns {
		t.Errorf("%d files left on disk, want %d", len(files), maxRuns)
	}
}

func TestRunStoreEqualTimestampsKeepTheNewest(t *testing.T) {
	s := newRunStore("")
	at := time.Now()
	var last string
	for i := 0; i < maxRuns+1; i++ {
		last = s.Add(rec("f.log", at))
	}
	if _, ok := s.Get(last); !ok {
		t.Fatal("with equal start times the newest run must survive the cap")
	}
}

func TestRunNoteIsCapped(t *testing.T) {
	s := newRunStore("")
	id := s.Add(rec("a.log", time.Now()))
	if err := s.SetNote(id, strings.Repeat("ế", 500)); err != nil {
		t.Fatal(err)
	}
	if r, _ := s.Get(id); len([]rune(r.Note)) != maxNoteRunes {
		t.Fatalf("note has %d runes, want %d", len([]rune(r.Note)), maxNoteRunes)
	}
}
