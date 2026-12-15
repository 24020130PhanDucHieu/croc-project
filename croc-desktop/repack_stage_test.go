package main

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"croc-desktop/repack"
	"github.com/schollz/croc/v11/src/croc"
)

func makePackableXlsx(t *testing.T, path string) (xmlBytes, binBytes []byte) {
	t.Helper()
	// Make it >= 64 KiB on disk (incompressible media + compressible XML) so repack.Detect returns true.
	xmlBytes = bytes.Repeat([]byte("<row r=\"1\"><c t=\"s\"><v>hello smart repack spreadsheet</v></c></row>\n"), 2000)
	binBytes = make([]byte, 80<<10)
	if _, err := rand.Read(binBytes); err != nil {
		t.Fatalf("rand.Read: %v", err)
	}

	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("create xlsx: %v", err)
	}
	zw := zip.NewWriter(f)

	w1, err := zw.CreateHeader(&zip.FileHeader{
		Name:     "xl/worksheets/sheet1.xml",
		Method:   zip.Deflate,
		Modified: time.Date(2025, 5, 10, 9, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("create sheet1.xml: %v", err)
	}
	if _, err := w1.Write(xmlBytes); err != nil {
		t.Fatalf("write sheet1.xml: %v", err)
	}

	w2, err := zw.CreateHeader(&zip.FileHeader{
		Name:     "xl/media/chart.bin",
		Method:   zip.Deflate,
		Modified: time.Date(2025, 5, 10, 9, 0, 2, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("create chart.bin: %v", err)
	}
	if _, err := w2.Write(binBytes); err != nil {
		t.Fatalf("write chart.bin: %v", err)
	}

	if err := zw.Close(); err != nil {
		t.Fatalf("close zip: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("close file: %v", err)
	}
	return xmlBytes, binBytes
}

func TestStageReplacesOnlyPackableFiles(t *testing.T) {
	dir := t.TempDir()
	xlsxPath := filepath.Join(dir, "report.xlsx")
	jpgPath := filepath.Join(dir, "photo.jpg")
	makePackableXlsx(t, xlsxPath)
	if err := os.WriteFile(jpgPath, bytes.Repeat([]byte{0xff, 0xd8, 0xff}, 30000), 0o644); err != nil {
		t.Fatalf("write jpg: %v", err)
	}

	staged, cleanup, err := stageRepack([]string{xlsxPath, jpgPath})
	if err != nil {
		t.Fatalf("stageRepack: %v", err)
	}
	defer cleanup()

	if len(staged) != 2 {
		t.Fatalf("len(staged) = %d, want 2", len(staged))
	}
	if staged[0] == xlsxPath || !strings.HasSuffix(staged[0], ".crocpack") {
		t.Fatalf("staged[0] = %q, want a .crocpack temp file", staged[0])
	}
	if _, err := os.Stat(staged[0]); err != nil {
		t.Fatalf("staged[0] missing: %v", err)
	}
	if staged[1] != jpgPath {
		t.Fatalf("staged[1] = %q, want unchanged %q", staged[1], jpgPath)
	}
}

func TestStageCleanupRemovesTemp(t *testing.T) {
	dir := t.TempDir()
	xlsxPath := filepath.Join(dir, "report.xlsx")
	makePackableXlsx(t, xlsxPath)

	staged, cleanup, err := stageRepack([]string{xlsxPath})
	if err != nil {
		t.Fatalf("stageRepack: %v", err)
	}
	tempFile := staged[0]
	tempDir := filepath.Dir(tempFile)
	if _, err := os.Stat(tempFile); err != nil {
		t.Fatalf("expected temp file to exist: %v", err)
	}

	cleanup()

	if _, err := os.Stat(tempFile); !os.IsNotExist(err) {
		t.Fatalf("expected temp file %q to be removed", tempFile)
	}
	if _, err := os.Stat(tempDir); !os.IsNotExist(err) {
		t.Fatalf("expected temp dir %q to be removed", tempDir)
	}
	if _, err := os.Stat(xlsxPath); err != nil {
		t.Fatalf("original file must remain untouched: %v", err)
	}
}

func TestStageFallsBackOnCorruptZip(t *testing.T) {
	dir := t.TempDir()
	corruptPath := filepath.Join(dir, "broken.xlsx")
	// Starts with zip magic PK\x03\x04 and >= 64 KiB so Detect returns true,
	// but is corrupt so Pack fails and stageRepack must fall back to original.
	data := make([]byte, 70<<10)
	copy(data, []byte{0x50, 0x4b, 0x03, 0x04})
	if err := os.WriteFile(corruptPath, data, 0o644); err != nil {
		t.Fatalf("write corrupt xlsx: %v", err)
	}

	staged, cleanup, err := stageRepack([]string{corruptPath})
	if err != nil {
		t.Fatalf("stageRepack returned error on corrupt zip: %v", err)
	}
	defer cleanup()

	if len(staged) != 1 || staged[0] != corruptPath {
		t.Fatalf("staged = %v, want fallback to [%q]", staged, corruptPath)
	}
}

func TestRestoreKeepsPackOnFailure(t *testing.T) {
	dir := t.TempDir()
	badPack := filepath.Join(dir, "broken.xlsx.crocpack")
	if err := os.WriteFile(badPack, []byte("CRPK1-not-valid-pack"), 0o644); err != nil {
		t.Fatalf("write bad pack: %v", err)
	}

	failed := restoreRepacked(dir, []string{"broken.xlsx.crocpack"})
	if len(failed) != 1 || failed[0] != "broken.xlsx.crocpack" {
		t.Fatalf("failed = %v, want [broken.xlsx.crocpack]", failed)
	}
	if _, err := os.Stat(badPack); err != nil {
		t.Fatalf("corrupt .crocpack must be kept on restore failure: %v", err)
	}
}

func TestRepackedTransferEndToEnd(t *testing.T) {
	srcDir := t.TempDir()
	srcXlsx := filepath.Join(srcDir, "quarterly.xlsx")
	wantXML, wantBin := makePackableXlsx(t, srcXlsx)

	sender, senderLog := newTestApp()
	receiver, receiverLog := newTestApp()
	receiverLog.onAccept = func() { receiver.RespondAccept(true) }

	tech := croc.DefaultTechnique()
	tech.Repack = true
	code, err := sender.StartSendWith([]string{srcXlsx}, tech)
	if err != nil {
		t.Fatalf("StartSendWith: %v", err)
	}

	outDir := t.TempDir()
	if err := receiver.StartReceive(code, outDir); err != nil {
		t.Fatalf("StartReceive: %v", err)
	}

	p := waitDone(t, receiverLog, "receive")
	waitDone(t, senderLog, "send")

	restoredPath := filepath.Join(outDir, "quarterly.xlsx")
	if _, err := os.Stat(restoredPath); err != nil {
		t.Fatalf("restored xlsx missing at %s: %v", restoredPath, err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "quarterly.xlsx.crocpack")); !os.IsNotExist(err) {
		t.Fatalf("expected .crocpack to be removed after successful restore")
	}
	if len(p.Files) != 1 || p.Files[0].Name != "quarterly.xlsx" || p.Files[0].Path != restoredPath {
		t.Fatalf("done payload files = %+v, want quarterly.xlsx at %s", p.Files, restoredPath)
	}

	zr, err := zip.OpenReader(restoredPath)
	if err != nil {
		t.Fatalf("open restored xlsx: %v", err)
	}
	defer zr.Close()

	if len(zr.File) != 2 {
		t.Fatalf("restored member count = %d, want 2", len(zr.File))
	}
	checkMember := func(idx int, wantName string, wantBytes []byte) {
		t.Helper()
		f := zr.File[idx]
		if f.Name != wantName {
			t.Fatalf("member[%d].Name = %q, want %q", idx, f.Name, wantName)
		}
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open %s: %v", wantName, err)
		}
		got, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			t.Fatalf("read %s: %v", wantName, err)
		}
		if !bytes.Equal(got, wantBytes) {
			t.Fatalf("member %s content mismatch: got %d bytes, want %d", wantName, len(got), len(wantBytes))
		}
	}
	checkMember(0, "xl/worksheets/sheet1.xml", wantXML)
	checkMember(1, "xl/media/chart.bin", wantBin)
}

func TestRestoreDoesNotBlockWhenTargetExists(t *testing.T) {
	dir := t.TempDir()
	srcXlsx := filepath.Join(t.TempDir(), "existing.xlsx")
	makePackableXlsx(t, srcXlsx)

	packPath := filepath.Join(dir, "existing.xlsx.crocpack")
	if _, err := repack.Pack(srcXlsx, packPath); err != nil {
		t.Fatalf("repack.Pack: %v", err)
	}

	targetPath := filepath.Join(dir, "existing.xlsx")
	oldContent := []byte("original-file-must-stay-untouched")
	if err := os.WriteFile(targetPath, oldContent, 0o644); err != nil {
		t.Fatalf("write existing target: %v", err)
	}

	// 1) Direct restoreRepackedWithPolicy must return quickly when overwrite is denied.
	donePolicy := make(chan []string, 1)
	go func() {
		_, failed := restoreRepackedWithPolicy(dir, []string{"existing.xlsx.crocpack"}, func(string) bool { return false })
		donePolicy <- failed
	}()
	select {
	case failed := <-donePolicy:
		if len(failed) != 1 || failed[0] != "existing.xlsx.crocpack" {
			t.Fatalf("failed = %v, want [existing.xlsx.crocpack]", failed)
		}
	case <-time.After(time.Second):
		t.Fatal("restoreRepackedWithPolicy blocked > 1s when target exists")
	}

	// 2) transferManager.finish must NOT emit overwrite prompt or block waiting for user input.
	tm := newTransferManager()
	var emittedErr string
	tm.setEmit(func(event string, data interface{}) {
		if event == eventError {
			emittedErr = data.(string)
		}
	})
	if _, err := tm.tryStart(false); err != nil {
		t.Fatalf("tryStart: %v", err)
	}
	tm.setReceiveDir(dir)
	tm.mu.Lock()
	tm.overwrite = false
	tm.forceResend = false
	tm.lastAccept = &acceptPayload{
		Files: []fileEntry{{Name: "existing.xlsx.crocpack", Size: 123}},
	}
	tm.mu.Unlock()

	doneFinish := make(chan struct{})
	go func() {
		tm.finish(nil)
		close(doneFinish)
	}()
	select {
	case <-doneFinish:
	case <-time.After(time.Second):
		tm.cancelTransfer()
		t.Fatal("transferManager.finish blocked > 1s waiting for overwrite answer")
	}

	if _, err := os.Stat(packPath); err != nil {
		t.Fatalf(".crocpack must be kept when target exists: %v", err)
	}
	got, err := os.ReadFile(targetPath)
	if err != nil {
		t.Fatalf("read target: %v", err)
	}
	if !bytes.Equal(got, oldContent) {
		t.Fatalf("existing target content was modified")
	}
	if !strings.Contains(emittedErr, ".crocpack") || !strings.Contains(emittedErr, "tồn tại") {
		t.Fatalf("expected error mentioning .crocpack kept and target exists, got %q", emittedErr)
	}
}

func TestRestoreOverwritesWhenAllowed(t *testing.T) {
	dir := t.TempDir()
	srcXlsx := filepath.Join(t.TempDir(), "replace.xlsx")
	wantXML, wantBin := makePackableXlsx(t, srcXlsx)

	packPath := filepath.Join(dir, "replace.xlsx.crocpack")
	if _, err := repack.Pack(srcXlsx, packPath); err != nil {
		t.Fatalf("repack.Pack: %v", err)
	}

	targetPath := filepath.Join(dir, "replace.xlsx")
	if err := os.WriteFile(targetPath, []byte("old-placeholder"), 0o644); err != nil {
		t.Fatalf("write old target: %v", err)
	}

	restored, failed := restoreRepackedWithPolicy(dir, []string{"replace.xlsx.crocpack"}, func(string) bool { return true })
	if len(failed) != 0 {
		t.Fatalf("expected no failures, got %v", failed)
	}
	if restored["replace.xlsx.crocpack"] != targetPath {
		t.Fatalf("restored map = %v, want %s", restored, targetPath)
	}
	if _, err := os.Stat(packPath); !os.IsNotExist(err) {
		t.Fatalf("expected .crocpack to be removed after overwrite restore")
	}

	zr, err := zip.OpenReader(targetPath)
	if err != nil {
		t.Fatalf("open restored xlsx: %v", err)
	}
	defer zr.Close()
	if len(zr.File) != 2 {
		t.Fatalf("member count = %d, want 2", len(zr.File))
	}
	rc, err := zr.File[0].Open()
	if err != nil {
		t.Fatalf("open member 0: %v", err)
	}
	gotXML, _ := io.ReadAll(rc)
	rc.Close()
	if !bytes.Equal(gotXML, wantXML) {
		t.Fatalf("xml content mismatch after overwrite restore")
	}
	rc2, err := zr.File[1].Open()
	if err != nil {
		t.Fatalf("open member 1: %v", err)
	}
	gotBin, _ := io.ReadAll(rc2)
	rc2.Close()
	if !bytes.Equal(gotBin, wantBin) {
		t.Fatalf("bin content mismatch after overwrite restore")
	}
}

func TestStartSendWithFolderKeepsOriginalWhenRepackOn(t *testing.T) {
	folder := filepath.Join(t.TempDir(), "docs")
	if err := os.MkdirAll(folder, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	makePackableXlsx(t, filepath.Join(folder, "sheet.xlsx"))

	staged, cleanup, err := stageRepack([]string{folder})
	if err != nil {
		t.Fatalf("stageRepack: %v", err)
	}
	defer cleanup()
	if len(staged) != 1 || staged[0] != folder {
		t.Fatalf("stageRepack on folder = %v, want unchanged [%q]", staged, folder)
	}

	sender, _ := newTestApp()
	tech := croc.DefaultTechnique()
	tech.Repack = true
	if _, err := sender.StartSendWith([]string{folder}, tech); err != nil {
		t.Fatalf("StartSendWith: %v", err)
	}
	defer sender.CancelTransfer()

	sender.tm.mu.Lock()
	files := append([]historyFile(nil), sender.tm.sendFiles...)
	sender.tm.mu.Unlock()
	if len(files) != 1 {
		t.Fatalf("expected 1 queued send file, got %+v", files)
	}
	if strings.HasSuffix(files[0].Name, ".crocpack") || !strings.HasSuffix(files[0].Name, "sheet.xlsx") {
		t.Fatalf("expected original sheet.xlsx without .crocpack, got %+v", files[0])
	}
}

