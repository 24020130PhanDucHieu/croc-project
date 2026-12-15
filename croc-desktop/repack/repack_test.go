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
