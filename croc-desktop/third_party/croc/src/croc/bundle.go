package croc

// Croc-Adapt folder bundling (CROC_ADAPT=v2 and CROC_ADAPT_BUNDLE=on).
//
// croc transfers a folder one file at a time, with a few round trips per file.
// For folders of many small files those round trips dominate, so the folder is
// packed into one store-only zip that the receiver already knows how to extract
// (the same TempFile protocol as --zip, so an upstream receiver works too).

import (
	"archive/zip"
	"context"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/schollz/croc/v11/src/adapt"
	log "github.com/schollz/croc/v11/src/logger"
	"github.com/schollz/croc/v11/src/utils"
)

const (
	bundleMinFiles   = 32        // fewer files: round trips are not worth a temporary copy
	bundleMaxAverage = 256 << 10 // larger files: transfer time dominates
	bundleMaxTotal   = 1 << 30   // bounds the temporary disk space on both sides
	bundleSuffix     = ".crocbundle.zip"
)

type bundleKey struct{}

// WithBundle makes GetFilesInfo* calls made with the returned context bundle
// folders of many small files, regardless of the environment.
func WithBundle(ctx context.Context) context.Context {
	return context.WithValue(ctx, bundleKey{}, true)
}

func bundleEnabled(ctx context.Context) bool {
	if on, _ := ctx.Value(bundleKey{}).(bool); on {
		return true
	}
	cfg := adapt.LoadConfigFromEnv()
	return cfg.Mode == adapt.ModeV2 && cfg.EnableBundle
}

type bundleEntry struct {
	path string
	name string
	info fs.FileInfo
}

// scanBundle lists what a bundle of folder would contain. It reports false when
// the folder should be sent file by file, including whenever anything in it
// cannot be represented exactly (symlinks, devices, unreadable entries).
func scanBundle(ctx context.Context, folder, rootName string) ([]bundleEntry, bool) {
	var entries []bundleEntry
	files, total := 0, int64(0)
	err := filepath.WalkDir(folder, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if ctxErr := ctx.Err(); ctxErr != nil {
			return ctxErr
		}
		if !d.IsDir() && !d.Type().IsRegular() {
			return fs.ErrInvalid
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(folder, p)
		if err != nil {
			return err
		}
		if !d.IsDir() {
			files++
			total += info.Size()
			if total > bundleMaxTotal {
				return fs.SkipAll
			}
		}
		entries = append(entries, bundleEntry{path: p, name: path.Join(rootName, filepath.ToSlash(rel)), info: info})
		return nil
	})
	if err != nil || files < bundleMinFiles || total > bundleMaxTotal || total/int64(files) > bundleMaxAverage {
		return nil, false
	}
	return entries, true
}

// buildBundle writes folder's bundle into the working directory and returns its
// name. It reports false, leaving nothing behind, when the folder should be sent
// file by file instead. An existing file is never overwritten.
func buildBundle(ctx context.Context, folder string) (string, bool) {
	abs, err := filepath.Abs(folder)
	if err != nil {
		return "", false
	}
	rootName := filepath.Base(abs)
	if rootName == "." || rootName == string(filepath.Separator) {
		return "", false
	}
	// Writing the archive inside the folder would change the folder's own
	// timestamp, so a resumed send would no longer produce the same bytes.
	if cwd, err := os.Getwd(); err != nil || isWithin(abs, cwd) {
		return "", false
	}
	entries, ok := scanBundle(ctx, abs, rootName)
	if !ok {
		return "", false
	}
	dest := rootName + bundleSuffix
	file, err := os.OpenFile(dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		log.Debugf("not bundling: %v", err)
		return "", false
	}
	utils.MarkFileForRemoval(dest)
	err = writeBundle(ctx, file, entries)
	if closeErr := file.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		log.Debugf("not bundling: %v", err)
		_ = os.Remove(dest)
		return "", false
	}
	return dest, true
}

func isWithin(folder, dir string) bool {
	rel, err := filepath.Rel(folder, dir)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// writeBundle stores entries uncompressed; croc compresses the chunks in flight.
func writeBundle(ctx context.Context, out io.Writer, entries []bundleEntry) error {
	writer := zip.NewWriter(out)
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		header, err := zip.FileInfoHeader(entry.info)
		if err != nil {
			return err
		}
		header.Name = entry.name
		header.Method = zip.Store
		if entry.info.IsDir() {
			header.Name += "/"
			if _, err = writer.CreateHeader(header); err != nil {
				return err
			}
			continue
		}
		w, err := writer.CreateHeader(header)
		if err != nil {
			return err
		}
		source, err := os.Open(entry.path)
		if err != nil {
			return err
		}
		_, err = io.Copy(w, source)
		source.Close()
		if err != nil {
			return err
		}
	}
	return writer.Close()
}
