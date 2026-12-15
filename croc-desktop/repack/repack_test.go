package repack

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/klauspost/compress/zstd"
)

type testMember struct {
	name    string
	content []byte
	modTime time.Time
	isDir   bool
}

func writeTestZip(t *testing.T, path string, members []testMember) {
	t.Helper()
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create zip: %v", err)
	}
	defer f.Close()

	zw := zip.NewWriter(f)
	for _, m := range members {
		fh := &zip.FileHeader{
			Name:     m.name,
			Modified: m.modTime,
		}
		if m.isDir {
			fh.Method = zip.Store
			fh.SetMode(os.ModeDir | 0o755)
		} else {
			fh.Method = zip.Deflate
			fh.SetMode(0o644)
		}
		w, err := zw.CreateHeader(fh)
		if err != nil {
			t.Fatalf("create zip header %s: %v", m.name, err)
		}
		if !m.isDir && len(m.content) > 0 {
			if _, err := w.Write(m.content); err != nil {
				t.Fatalf("write zip member %s: %v", m.name, err)
			}
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
}

func TestRoundTripPreservesMembers(t *testing.T) {
	dir := t.TempDir()
	srcZip := filepath.Join(dir, "sample.docx")
	packed := filepath.Join(dir, "sample.docx.crocpack")
	restored := filepath.Join(dir, "restored.docx")

	t1 := time.Date(2025, 3, 10, 8, 15, 22, 0, time.UTC)
	t2 := time.Date(2025, 7, 20, 14, 30, 44, 0, time.UTC)
	t3 := time.Date(2025, 11, 5, 19, 45, 0, 0, time.UTC)

	binData := make([]byte, 4096)
	for i := range binData {
		binData[i] = byte((i*37 + 13) & 0xff)
	}

	want := []testMember{
		{
			name:    "word/document.xml",
			content: bytes.Repeat([]byte("<w:p><w:r><w:t>Hello smart repack</w:t></w:r></w:p>\n"), 50),
			modTime: t1,
		},
		{
			name:    "word/media/image1.bin",
			content: binData,
			modTime: t2,
		},
		{
			name:    "empty-dir/",
			modTime: t3,
			isDir:   true,
		},
	}

	writeTestZip(t, srcZip, want)

	inflated, err := Pack(srcZip, packed)
	if err != nil {
		t.Fatalf("Pack failed: %v", err)
	}
	wantInflated := int64(len(want[0].content) + len(want[1].content))
	if inflated != wantInflated {
		t.Fatalf("inflated = %d, want %d", inflated, wantInflated)
	}

	if err := Unpack(packed, restored); err != nil {
		t.Fatalf("Unpack failed: %v", err)
	}

	zr, err := zip.OpenReader(restored)
	if err != nil {
		t.Fatalf("open restored zip: %v", err)
	}
	defer zr.Close()

	if len(zr.File) != len(want) {
		t.Fatalf("member count = %d, want %d", len(zr.File), len(want))
	}

	for i, f := range zr.File {
		w := want[i]
		if f.Name != w.name {
			t.Errorf("member[%d].Name = %q, want %q", i, f.Name, w.name)
		}
		if !f.Modified.UTC().Equal(w.modTime) {
			t.Errorf("member[%d].Modified = %v, want %v", i, f.Modified.UTC(), w.modTime)
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open member[%d]: %v", i, err)
		}
		got, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatalf("read member[%d]: %v", i, err)
		}
		if !bytes.Equal(got, w.content) {
			t.Errorf("member[%d] content mismatch: got %d bytes, want %d bytes", i, len(got), len(w.content))
		}
	}
}

func TestPackRejectsZipSlip(t *testing.T) {
	dir := t.TempDir()
	cases := []struct {
		name       string
		memberName string
	}{
		{"parent_traversal", "../../evil.txt"},
		{"nested_traversal", "a/b/../../../evil.txt"},
		{"absolute_posix", "/etc/passwd"},
		{"backslash_traversal", `..\evil.txt`},
		{"drive_letter", "C:/evil.txt"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srcZip := filepath.Join(dir, tc.name+".zip")
			dstPack := filepath.Join(dir, tc.name+".crocpack")
			writeTestZip(t, srcZip, []testMember{
				{name: tc.memberName, content: []byte("bad"), modTime: time.Now().UTC()},
			})

			_, err := Pack(srcZip, dstPack)
			if err == nil {
				t.Fatalf("expected error for zip-slip member %q, got nil", tc.memberName)
			}
			if !errors.Is(err, ErrUnsupported) {
				t.Errorf("expected ErrUnsupported, got %v", err)
			}
			if _, statErr := os.Stat(dstPack); !os.IsNotExist(statErr) {
				t.Errorf("expected dstPack to be cleaned up on error")
			}
		})
	}
}

func TestPackRejectsEncrypted(t *testing.T) {
	dir := t.TempDir()
	srcZip := filepath.Join(dir, "encrypted.zip")
	dstPack := filepath.Join(dir, "encrypted.crocpack")

	// Build a valid zip first, then flip the encryption bit (bit 0) in both
	// local file header and central directory header.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("secret.txt")
	if err != nil {
		t.Fatalf("create member: %v", err)
	}
	if _, err := w.Write([]byte("top secret")); err != nil {
		t.Fatalf("write member: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}

	raw := buf.Bytes()
	// Local file header signature PK\x03\x04: general purpose bit flag is at offset +6.
	locIdx := bytes.Index(raw, []byte{0x50, 0x4b, 0x03, 0x04})
	if locIdx < 0 {
		t.Fatal("local file header not found")
	}
	raw[locIdx+6] |= 0x01

	// Central directory header signature PK\x01\x02: general purpose bit flag is at offset +8.
	cdIdx := bytes.Index(raw, []byte{0x50, 0x4b, 0x01, 0x02})
	if cdIdx < 0 {
		t.Fatal("central directory header not found")
	}
	raw[cdIdx+8] |= 0x01

	if err := os.WriteFile(srcZip, raw, 0o644); err != nil {
		t.Fatalf("write encrypted zip: %v", err)
	}

	_, err = Pack(srcZip, dstPack)
	if err == nil {
		t.Fatal("expected error for encrypted zip, got nil")
	}
	if !errors.Is(err, ErrUnsupported) {
		t.Errorf("expected ErrUnsupported, got %v", err)
	}
}

func TestPackRejectsBomb(t *testing.T) {
	dir := t.TempDir()
	srcZip := filepath.Join(dir, "bomb.zip")
	dstPack := filepath.Join(dir, "bomb.crocpack")

	// 4 MiB of zeros compresses to ~4 KiB with Deflate -> ratio ~1000x (> 200x).
	zeros := make([]byte, 4<<20)
	writeTestZip(t, srcZip, []testMember{
		{name: "zeros.bin", content: zeros, modTime: time.Now().UTC()},
	})

	_, err := Pack(srcZip, dstPack)
	if err == nil {
		t.Fatal("expected error for zip bomb (ratio > 200x), got nil")
	}
	if !errors.Is(err, ErrTooLarge) {
		t.Errorf("expected ErrTooLarge, got %v", err)
	}
	if _, statErr := os.Stat(dstPack); !os.IsNotExist(statErr) {
		t.Errorf("expected dstPack to be cleaned up on error")
	}
}

func TestUnpackRejectsTraversalName(t *testing.T) {
	dir := t.TempDir()
	badPack := filepath.Join(dir, "malicious.crocpack")
	dstZip := filepath.Join(dir, "out.zip")

	// Hand-craft a CRPK1 pack whose JSON header contains a traversal member name "../x".
	payload := []byte("evil payload")
	hdr := map[string]any{
		"originalName": "evil.zip",
		"members": []map[string]any{
			{
				"name":    "../x",
				"size":    len(payload),
				"modTime": time.Now().UTC().Unix(),
			},
		},
	}
	hdrBytes, err := json.Marshal(hdr)
	if err != nil {
		t.Fatalf("marshal header: %v", err)
	}

	var out bytes.Buffer
	out.WriteString("CRPK1")
	var lenBuf [4]byte
	binary.BigEndian.PutUint32(lenBuf[:], uint32(len(hdrBytes)))
	out.Write(lenBuf[:])
	out.Write(hdrBytes)

	zw, err := zstd.NewWriter(&out)
	if err != nil {
		t.Fatalf("zstd writer: %v", err)
	}
	if _, err := zw.Write(payload); err != nil {
		t.Fatalf("zstd write: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zstd close: %v", err)
	}

	if err := os.WriteFile(badPack, out.Bytes(), 0o644); err != nil {
		t.Fatalf("write bad pack: %v", err)
	}

	err = Unpack(badPack, dstZip)
	if err == nil {
		t.Fatal("expected Unpack to reject traversal member name '../x', got nil")
	}
	if !errors.Is(err, ErrUnsupported) {
		t.Errorf("expected ErrUnsupported, got %v", err)
	}
	if _, statErr := os.Stat(dstZip); !os.IsNotExist(statErr) {
		t.Errorf("expected dstZip to be cleaned up on error")
	}
}

func TestDetect(t *testing.T) {
	dir := t.TempDir()

	// Valid docx >= 64 KiB (use incompressible random data so zip size >= 64 KiB).
	largeData := make([]byte, 80<<10)
	if _, err := rand.Read(largeData); err != nil {
		t.Fatalf("rand.Read: %v", err)
	}
	validDocx := filepath.Join(dir, "report.DOCX")
	writeTestZip(t, validDocx, []testMember{
		{name: "data.bin", content: largeData, modTime: time.Now().UTC()},
	})

	ok, err := Detect(validDocx)
	if err != nil || !ok {
		t.Fatalf("Detect(validDocx) = (%v, %v), want (true, nil)", ok, err)
	}

	// Too small (< 64 KiB).
	smallZip := filepath.Join(dir, "small.zip")
	writeTestZip(t, smallZip, []testMember{
		{name: "a.txt", content: []byte("tiny"), modTime: time.Now().UTC()},
	})
	ok, err = Detect(smallZip)
	if err != nil || ok {
		t.Fatalf("Detect(smallZip) = (%v, %v), want (false, nil)", ok, err)
	}

	// Wrong extension even with zip magic and >= 64 KiB.
	wrongExt := filepath.Join(dir, "archive.bin")
	writeTestZip(t, wrongExt, []testMember{
		{name: "data.bin", content: largeData, modTime: time.Now().UTC()},
	})
	ok, err = Detect(wrongExt)
	if err != nil || ok {
		t.Fatalf("Detect(wrongExt) = (%v, %v), want (false, nil)", ok, err)
	}

	// Right extension and size >= 64 KiB, but not a zip (wrong magic).
	fakeXlsx := filepath.Join(dir, "fake.xlsx")
	if err := os.WriteFile(fakeXlsx, bytes.Repeat([]byte("A"), 70<<10), 0o644); err != nil {
		t.Fatalf("write fake xlsx: %v", err)
	}
	ok, err = Detect(fakeXlsx)
	if err != nil || ok {
		t.Fatalf("Detect(fakeXlsx) = (%v, %v), want (false, nil)", ok, err)
	}
}

func TestRestorePreservesStoreMethod(t *testing.T) {
	dir := t.TempDir()
	srcZip := filepath.Join(dir, "doc.odt")
	packed := filepath.Join(dir, "doc.odt.crocpack")
	restored := filepath.Join(dir, "restored.odt")

	mimeContent := []byte("application/vnd.oasis.opendocument.text")
	payload := make([]byte, 100<<10) // ~100 KiB random data to avoid zip bomb ratio
	if _, err := rand.Read(payload); err != nil {
		t.Fatalf("rand.Read: %v", err)
	}

	f, err := os.Create(srcZip)
	if err != nil {
		t.Fatalf("create odt: %v", err)
	}
	zw := zip.NewWriter(f)
	w1, err := zw.CreateHeader(&zip.FileHeader{
		Name:     "mimetype",
		Method:   zip.Store,
		Modified: time.Date(2025, 1, 2, 3, 4, 6, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("create mimetype: %v", err)
	}
	if _, err := w1.Write(mimeContent); err != nil {
		t.Fatalf("write mimetype: %v", err)
	}
	w2, err := zw.CreateHeader(&zip.FileHeader{
		Name:     "content.xml",
		Method:   zip.Deflate,
		Modified: time.Date(2025, 1, 2, 3, 4, 8, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("create content.xml: %v", err)
	}
	if _, err := w2.Write(payload); err != nil {
		t.Fatalf("write content.xml: %v", err)
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close file: %v", err)
	}

	if _, err := Pack(srcZip, packed); err != nil {
		t.Fatalf("Pack failed: %v", err)
	}
	if err := Unpack(packed, restored); err != nil {
		t.Fatalf("Unpack failed: %v", err)
	}

	zr, err := zip.OpenReader(restored)
	if err != nil {
		t.Fatalf("open restored zip: %v", err)
	}
	defer zr.Close()

	if len(zr.File) != 2 {
		t.Fatalf("member count = %d, want 2", len(zr.File))
	}
	if zr.File[0].Name != "mimetype" {
		t.Fatalf("member[0].Name = %q, want %q", zr.File[0].Name, "mimetype")
	}
	if zr.File[0].Method != zip.Store {
		t.Fatalf("member[0].Method = %d, want zip.Store (%d)", zr.File[0].Method, zip.Store)
	}
	if zr.File[1].Name != "content.xml" {
		t.Fatalf("member[1].Name = %q, want %q", zr.File[1].Name, "content.xml")
	}
	if zr.File[1].Method != zip.Deflate {
		t.Fatalf("member[1].Method = %d, want zip.Deflate (%d)", zr.File[1].Method, zip.Deflate)
	}

	rc0, err := zr.File[0].Open()
	if err != nil {
		t.Fatalf("open member[0]: %v", err)
	}
	got0, err := io.ReadAll(rc0)
	rc0.Close()
	if err != nil {
		t.Fatalf("read member[0]: %v", err)
	}
	if !bytes.Equal(got0, mimeContent) {
		t.Fatalf("mimetype content mismatch")
	}

	rc1, err := zr.File[1].Open()
	if err != nil {
		t.Fatalf("open member[1]: %v", err)
	}
	got1, err := io.ReadAll(rc1)
	rc1.Close()
	if err != nil {
		t.Fatalf("read member[1]: %v", err)
	}
	if !bytes.Equal(got1, payload) {
		t.Fatalf("content.xml content mismatch")
	}
}

func TestUnpackTruncatedPack(t *testing.T) {
	dir := t.TempDir()
	srcZip := filepath.Join(dir, "sample.docx")
	packed := filepath.Join(dir, "sample.docx.crocpack")
	truncated := filepath.Join(dir, "truncated.crocpack")
	dstZip := filepath.Join(dir, "restored.docx")

	payload := make([]byte, 32<<10)
	if _, err := rand.Read(payload); err != nil {
		t.Fatalf("rand.Read: %v", err)
	}
	writeTestZip(t, srcZip, []testMember{
		{name: "data.bin", content: payload, modTime: time.Now().UTC()},
	})

	if _, err := Pack(srcZip, packed); err != nil {
		t.Fatalf("Pack failed: %v", err)
	}
	raw, err := os.ReadFile(packed)
	if err != nil {
		t.Fatalf("read packed: %v", err)
	}
	if err := os.WriteFile(truncated, raw[:len(raw)/2], 0o644); err != nil {
		t.Fatalf("write truncated pack: %v", err)
	}

	if err := Unpack(truncated, dstZip); err == nil {
		t.Fatal("expected error for truncated pack, got nil")
	}
	if _, statErr := os.Stat(dstZip); !os.IsNotExist(statErr) {
		t.Fatalf("expected dstZip to be removed on truncated pack error")
	}
}

func TestPackEmptyMember(t *testing.T) {
	dir := t.TempDir()
	srcZip := filepath.Join(dir, "empty.zip")
	packed := filepath.Join(dir, "empty.zip.crocpack")
	restored := filepath.Join(dir, "restored.zip")

	t1 := time.Date(2025, 4, 1, 12, 0, 0, 0, time.UTC)
	t2 := time.Date(2025, 4, 2, 12, 0, 0, 0, time.UTC)

	writeTestZip(t, srcZip, []testMember{
		{name: "empty.txt", content: nil, modTime: t1, isDir: false},
		{name: "folder/", modTime: t2, isDir: true},
	})

	inflated, err := Pack(srcZip, packed)
	if err != nil {
		t.Fatalf("Pack failed: %v", err)
	}
	if inflated != 0 {
		t.Fatalf("inflated = %d, want 0", inflated)
	}
	if err := Unpack(packed, restored); err != nil {
		t.Fatalf("Unpack failed: %v", err)
	}

	zr, err := zip.OpenReader(restored)
	if err != nil {
		t.Fatalf("open restored zip: %v", err)
	}
	defer zr.Close()

	if len(zr.File) != 2 {
		t.Fatalf("member count = %d, want 2", len(zr.File))
	}
	if zr.File[0].Name != "empty.txt" || zr.File[0].FileInfo().IsDir() || zr.File[0].UncompressedSize64 != 0 {
		t.Fatalf("member[0] = (name=%q, isDir=%v, size=%d), want regular empty file",
			zr.File[0].Name, zr.File[0].FileInfo().IsDir(), zr.File[0].UncompressedSize64)
	}
	if zr.File[1].Name != "folder/" || !zr.File[1].FileInfo().IsDir() {
		t.Fatalf("member[1] = (name=%q, isDir=%v), want directory",
			zr.File[1].Name, zr.File[1].FileInfo().IsDir())
	}
}

func TestPackCorruptZip(t *testing.T) {
	dir := t.TempDir()
	corrupt := filepath.Join(dir, "corrupt.xlsx")
	dstPack := filepath.Join(dir, "corrupt.xlsx.crocpack")

	if err := os.WriteFile(corrupt, []byte("not a valid zip file at all"), 0o644); err != nil {
		t.Fatalf("write corrupt xlsx: %v", err)
	}

	if _, err := Pack(corrupt, dstPack); err == nil {
		t.Fatal("expected error for corrupt xlsx, got nil")
	}
	if _, statErr := os.Stat(dstPack); !os.IsNotExist(statErr) {
		t.Fatalf("expected dstPack not to be left behind on error")
	}
}
