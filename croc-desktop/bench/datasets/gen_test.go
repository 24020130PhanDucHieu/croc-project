package datasets

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateSizes(t *testing.T) {
	const size = 1 << 20
	for _, k := range []Kind{Text, Log, Random, ZipStored, MixedHalfHalf} {
		p, err := Generate(t.TempDir(), k, size)
		if err != nil {
			t.Fatalf("%s: %v", k, err)
		}
		st, err := os.Stat(p)
		if err != nil {
			t.Fatal(err)
		}
		if st.Size() != size {
			t.Errorf("%s: size %d, want %d", k, st.Size(), size)
		}
	}
}

func deflateRatio(t *testing.T, b []byte) float64 {
	t.Helper()
	var out bytes.Buffer
	w, _ := flate.NewWriter(&out, flate.BestSpeed)
	w.Write(b)
	w.Close()
	return float64(out.Len()) / float64(len(b))
}

func TestKindsHaveExpectedCompressibility(t *testing.T) {
	const size = 1 << 20
	read := func(k Kind) []byte {
		p, err := Generate(t.TempDir(), k, size)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(p)
		return b
	}
	if r := deflateRatio(t, read(Text)); r > 0.6 {
		t.Errorf("Text ratio %.2f, want compressible (<0.6)", r)
	}
	if r := deflateRatio(t, read(Random)); r < 0.98 {
		t.Errorf("Random ratio %.2f, want incompressible (>=0.98)", r)
	}
	mixed := read(MixedHalfHalf)
	if r := deflateRatio(t, mixed[:size/2]); r > 0.6 {
		t.Errorf("Mixed head ratio %.2f, want compressible", r)
	}
	if r := deflateRatio(t, mixed[size/2:]); r < 0.98 {
		t.Errorf("Mixed tail ratio %.2f, want incompressible", r)
	}
}

func TestZipStoredIsValidZip(t *testing.T) {
	p, err := Generate(t.TempDir(), ZipStored, 1<<20)
	if err != nil {
		t.Fatal(err)
	}
	r, err := zip.OpenReader(p)
	if err != nil {
		t.Fatalf("not a valid zip: %v", err)
	}
	r.Close()
}

func TestAltBlocksAlternate(t *testing.T) {
	const block = 1 << 20
	p, err := Generate(t.TempDir(), Alt, 4*block)
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) != 4*block {
		t.Fatalf("size %d, want %d", len(b), 4*block)
	}
	for i := 0; i < 4; i++ {
		r := deflateRatio(t, b[i*block:(i+1)*block])
		if i%2 == 0 && r > 0.6 {
			t.Errorf("block %d ratio %.2f, want compressible (text)", i, r)
		}
		if i%2 == 1 && r < 0.98 {
			t.Errorf("block %d ratio %.2f, want incompressible (random)", i, r)
		}
	}
}

func TestAltSmallerThanOneBlock(t *testing.T) {
	p, err := Generate(t.TempDir(), Alt, 100)
	if err != nil {
		t.Fatal(err)
	}
	if st, _ := os.Stat(p); st.Size() != 100 {
		t.Fatalf("size %d, want 100", st.Size())
	}
}

func TestManyFilesLayout(t *testing.T) {
	dir := t.TempDir()
	root, err := Generate(dir, ManyFiles, 2<<20)
	if err != nil {
		t.Fatal(err)
	}
	var files int
	var total int64
	err = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		files++
		total += info.Size()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if total != 2<<20 {
		t.Fatalf("total %d bytes, want %d", total, 2<<20)
	}
	if files < 32 {
		t.Fatalf("only %d files: not many small files", files)
	}
	again, err := Generate(t.TempDir(), ManyFiles, 2<<20)
	if err != nil {
		t.Fatal(err)
	}
	var files2 int
	filepath.WalkDir(again, func(p string, d os.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			files2++
		}
		return nil
	})
	if files2 != files {
		t.Fatalf("not deterministic: %d then %d files", files, files2)
	}
}
