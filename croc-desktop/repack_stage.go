package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"croc-desktop/repack"
)

const crocPackExt = ".crocpack"

// stageRepack replaces packable zip-based files in paths with temporary .crocpack
// files stored in an os.MkdirTemp directory. Original files are never modified.
// If Pack fails on any file (corrupt, encrypted, or over limit), the original
// path is kept without returning an error.
func stageRepack(paths []string) (staged []string, cleanup func(), err error) {
	return stageRepackLogged(paths, nil)
}

// stageRepackLogged is stageRepack that narrates each file to log (may be nil).
func stageRepackLogged(paths []string, log stepSink) (staged []string, cleanup func(), err error) {
	staged = make([]string, len(paths))
	copy(staged, paths)

	var tmpDir string
	var once sync.Once
	cleanup = func() {
		once.Do(func() {
			if tmpDir != "" {
				_ = os.RemoveAll(tmpDir)
			}
		})
	}

	ensureTmpDir := func() error {
		if tmpDir != "" {
			return nil
		}
		d, err := os.MkdirTemp("", "croc-repack-stage-*")
		if err != nil {
			return err
		}
		tmpDir = d
		return nil
	}

	usedNames := make(map[string]bool)
	packedAny := false

	for i, p := range paths {
		st, statErr := os.Lstat(p)
		if statErr != nil || !st.Mode().IsRegular() {
			continue
		}
		ok, detectErr := repack.Detect(p)
		if detectErr != nil || !ok {
			continue
		}
		if mkErr := ensureTmpDir(); mkErr != nil {
			cleanup()
			return nil, func() {}, mkErr
		}

		packName := filepath.Base(p) + crocPackExt
		dst := filepath.Join(tmpDir, packName)
		if usedNames[strings.ToLower(packName)] {
			sub := filepath.Join(tmpDir, fmt.Sprintf("%d", i))
			if mkErr := os.MkdirAll(sub, 0o700); mkErr != nil {
				continue
			}
			dst = filepath.Join(sub, packName)
		}

		t0 := time.Now()
		inflated, packErr := repack.Pack(p, dst)
		if packErr != nil {
			// Fall back to sending the original file untouched.
			_ = os.Remove(dst)
			log.send("repack", "warn", "Không giải nén được: gửi file gốc", filepath.Base(p)+": "+packErr.Error())
			continue
		}
		if ps, statErr := os.Stat(dst); statErr == nil {
			log.send("repack", "ok", "Đã giải nén thành gói thô: "+filepath.Base(p),
				"Các thành phần bên trong được gói không nén để các kỹ thuật nén của croc chọn cách nén khi truyền.",
				stepRow{Label: "File gốc", Value: mbStr(st.Size())},
				stepRow{Label: "Dữ liệu sau giải nén", Value: mbStr(inflated)},
				stepRow{Label: "Gói tạm (.crocpack)", Value: mbStr(ps.Size())},
				stepRow{Label: "Thời gian", Value: fmt.Sprintf("%.2f s", time.Since(t0).Seconds())},
			)
		}
		usedNames[strings.ToLower(packName)] = true
		staged[i] = dst
		packedAny = true
	}

	if !packedAny {
		log.send("repack", "info", "Không có file nào được giải nén", "Gửi các file gốc.")
		cleanup()
	}
	return staged, cleanup, nil
}

// restoreRepacked restores any .crocpack files in dir and returns the list of
// files that could not be restored (leaving their .crocpack files intact).
func restoreRepacked(dir string, files []string) []string {
	_, failed := restoreRepackedWithPolicy(dir, files, nil)
	return failed
}

// restoreRepackedWithPolicy restores .crocpack files in dir. When a target file
// already exists and canOverwrite is non-nil, canOverwrite(dstPath) decides
// whether replacing it is allowed. On any failure or declined overwrite, the
// .crocpack file is kept intact and listed in failed.
func restoreRepackedWithPolicy(dir string, files []string, canOverwrite func(dstPath string) bool) (restored map[string]string, failed []string) {
	return restoreRepackedLogged(dir, files, canOverwrite, nil)
}

// restoreRepackedLogged is restoreRepackedWithPolicy that narrates each file to log (may be nil).
func restoreRepackedLogged(dir string, files []string, canOverwrite func(dstPath string) bool, log stepSink) (restored map[string]string, failed []string) {
	restored = make(map[string]string)
	absRoot, rootErr := filepath.Abs(dir)

	for _, f := range files {
		if !strings.HasSuffix(strings.ToLower(f), crocPackExt) {
			continue
		}
		packPath := f
		if !filepath.IsAbs(packPath) {
			packPath = filepath.Join(dir, f)
		}

		origName, err := repack.ReadOriginalName(packPath)
		if err != nil {
			failed = append(failed, f)
			continue
		}

		targetDir := filepath.Dir(packPath)
		dstPath := filepath.Join(targetDir, origName)
		if rootErr == nil {
			absDst, err := filepath.Abs(dstPath)
			if err != nil {
				failed = append(failed, f)
				continue
			}
			rel, err := filepath.Rel(absRoot, absDst)
			if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				failed = append(failed, f)
				continue
			}
		}

		tmpFile, err := os.CreateTemp(targetDir, ".croc-restore-*")
		if err != nil {
			failed = append(failed, f)
			continue
		}
		tmpPath := tmpFile.Name()
		_ = tmpFile.Close()

		if err := repack.Unpack(packPath, tmpPath); err != nil {
			_ = os.Remove(tmpPath)
			failed = append(failed, f)
			continue
		}

		if _, statErr := os.Lstat(dstPath); statErr == nil {
			if canOverwrite != nil && !canOverwrite(dstPath) {
				_ = os.Remove(tmpPath)
				failed = append(failed, f)
				continue
			}
			if err := os.Remove(dstPath); err != nil {
				_ = os.Remove(tmpPath)
				failed = append(failed, f)
				continue
			}
		}

		if err := os.Rename(tmpPath, dstPath); err != nil {
			_ = os.Remove(tmpPath)
			failed = append(failed, f)
			continue
		}

		// Delete .crocpack only after the restored file is safely in place.
		_ = os.Remove(packPath)
		restored[f] = dstPath
		log.send("restore", "ok", "Đã khôi phục file zip/Office: "+origName, "Gói .crocpack được ghép lại thành file gốc và đã xoá gói tạm.")
	}
	for _, f := range failed {
		log.send("restore", "warn", "Chưa khôi phục được: "+filepath.Base(f), "File đích đã tồn tại, gói bị lỗi hoặc không được phép ghi đè. Gói .crocpack vẫn được giữ nguyên.")
	}

	return restored, failed
}
