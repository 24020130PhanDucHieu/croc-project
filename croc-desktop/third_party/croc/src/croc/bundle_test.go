package croc

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/schollz/croc/v11/src/receivefs"
	"github.com/schollz/croc/v11/src/utils"
)

// makeTree writes n files of size bytes plus an empty subfolder into dir/name.
func makeTree(t *testing.T, dir, name string, n, size int) (string, time.Time) {
	t.Helper()
	folder := filepath.Join(dir, name)
	stamp := time.Date(2020, 3, 4, 5, 6, 8, 0, time.UTC)
	for _, sub := range []string{"a", "empty"} {
		if err := os.MkdirAll(filepath.Join(folder, sub), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for i := range n {
		p := filepath.Join(folder, "a", fmt.Sprintf("f%03d.txt", i))
		data := make([]byte, size)
		copy(data, fmt.Sprintf("file %d", i))
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(p, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	return folder, stamp
}

func listFiles(t *testing.T, folder string) []FileInfo {
	t.Helper()
	files, _, _, err := GetFilesInfo([]string{folder}, false, false, nil)
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestBundleManySmallFiles(t *testing.T) {
	folder, stamp := makeTree(t, t.TempDir(), "photos", 40, 100)
	work := t.TempDir()
	t.Chdir(work)
	t.Setenv("CROC_ADAPT", "v2")

	if got := len(listFiles(t, folder)); got != 40 {
		t.Fatalf("without the flag: %d entries, want 40", got)
	}
	t.Setenv("CROC_ADAPT_BUNDLE", "on")
	files := listFiles(t, folder)
	if len(files) != 1 || !files[0].TempFile || files[0].Name != "photos"+bundleSuffix {
		t.Fatalf("expected one bundle, got %+v", files)
	}

	// Resuming an interrupted send relies on getting the same bytes again.
	first, _ := os.ReadFile(files[0].Name)
	os.Remove(files[0].Name)
	listFiles(t, folder)
	if second, _ := os.ReadFile(files[0].Name); !bytes.Equal(first, second) {
		t.Fatal("bundling the same folder twice gave different bytes")
	}

	out := t.TempDir()
	if err := utils.UnzipDirectory(out, filepath.Join(files[0].FolderSource, files[0].Name)); err != nil {
		t.Fatal(err)
	}
	for i := range 40 {
		rel := filepath.Join("photos", "a", fmt.Sprintf("f%03d.txt", i))
		want, _ := os.ReadFile(filepath.Join(filepath.Dir(folder), rel))
		got, err := os.ReadFile(filepath.Join(out, rel))
		if err != nil || string(got) != string(want) {
			t.Fatalf("%s differs after extraction: %v", rel, err)
		}
		info, _ := os.Stat(filepath.Join(out, rel))
		if d := info.ModTime().Sub(stamp).Abs(); d > 2*time.Second {
			t.Fatalf("%s: modification time off by %v", rel, d)
		}
	}
	if info, err := os.Stat(filepath.Join(out, "photos", "empty")); err != nil || !info.IsDir() {
		t.Fatalf("empty folder was not restored: %v", err)
	}
}

func TestBundleLeavesOtherFoldersAlone(t *testing.T) {
	src := t.TempDir()
	few, _ := makeTree(t, src, "few", bundleMinFiles-1, 10)
	big, _ := makeTree(t, src, "big", bundleMinFiles, bundleMaxAverage+1)
	many, _ := makeTree(t, src, "many", bundleMinFiles, 10)
	work := t.TempDir()
	t.Chdir(work)
	for _, folder := range []string{few, big} {
		if dest, ok := buildBundle(context.Background(), folder); ok {
			t.Fatalf("%s: bundled into %s", folder, dest)
		}
	}

	t.Chdir(many)
	if _, ok := buildBundle(context.Background(), "."); ok {
		t.Fatal("bundled the folder we are standing in")
	}
	t.Chdir(work)

	// A file that already has the bundle's name must survive untouched.
	if err := os.WriteFile("many"+bundleSuffix, []byte("keep me"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, ok := buildBundle(context.Background(), many); ok {
		t.Fatal("overwrote an existing file")
	}
	if got, _ := os.ReadFile("many" + bundleSuffix); string(got) != "keep me" {
		t.Fatalf("existing file changed: %q", got)
	}
	os.Remove("many" + bundleSuffix)

	t.Setenv("CROC_ADAPT", "v2")
	t.Setenv("CROC_ADAPT_BUNDLE", "on")
	files, _, _, err := GetFilesInfo([]string{many}, false, false, []string{"f001"})
	if err != nil || len(files) < 2 {
		t.Fatalf("--exclude must keep the per-file path: %d entries, %v", len(files), err)
	}

	link := filepath.Join(many, "link")
	if err := os.Symlink(filepath.Join(many, "a", "f000.txt"), link); err != nil {
		t.Logf("symlink case skipped: %v", err)
	} else if _, ok := buildBundle(context.Background(), many); ok {
		t.Fatal("bundled a folder containing a symlink")
	}
	if left, _ := filepath.Glob("*" + bundleSuffix); len(left) != 0 {
		t.Fatalf("bundle left behind: %v", left)
	}
}

// Sending a folder again must not stop at a prompt for every file the receiver
// already has.
func TestBundleExtractsOverExistingFolder(t *testing.T) {
	folder, _ := makeTree(t, t.TempDir(), "docs", bundleMinFiles, 50)
	t.Chdir(t.TempDir())
	dest, ok := buildBundle(context.Background(), folder)
	if !ok {
		t.Fatal("not bundled")
	}
	out := t.TempDir()
	root, err := receivefs.OpenRoot(out)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	extract := func(overwrite bool) error {
		archive, err := os.Open(dest)
		if err != nil {
			t.Fatal(err)
		}
		defer archive.Close()
		return utils.UnzipReceivedArchiveContext(context.Background(), root, archive, 1<<30, overwrite)
	}
	if err := extract(false); err != nil {
		t.Fatal(err)
	}
	// Identical files: nothing to ask, even without --overwrite.
	if err := extract(false); err != nil {
		t.Fatalf("identical folder: %v", err)
	}
	changed := filepath.Join(out, "docs", "a", "f000.txt")
	if err := os.WriteFile(changed, []byte("changed by receiver"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := extract(true); err != nil {
		t.Fatalf("overwrite: %v", err)
	}
	want, _ := os.ReadFile(filepath.Join(folder, "a", "f000.txt"))
	if got, _ := os.ReadFile(changed); string(got) != string(want) {
		t.Fatalf("changed file was not replaced: %q", got)
	}
}
