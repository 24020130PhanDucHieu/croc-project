package repack

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/klauspost/compress/zstd"
)

const (
	packMagic         = "CRPK1"  // body compressed with zstd (legacy, still readable)
	packMagicRaw      = "CRPK2"  // body stored raw; transport picks the compression
	minDetectSize     = 64 << 10 // 64 KiB
	maxTotalSize      = 2 << 30  // 2 GiB
	maxZip64Size      = 4 << 30  // 4 GiB
	maxExpansionRatio = 200
	maxHeaderSize     = 64 << 20 // 64 MiB
)

var (
	// ErrUnsupported is returned when an archive or pack uses unsupported features
	// (e.g. encryption, unsafe member paths, or invalid pack format).
	ErrUnsupported = errors.New("repack: unsupported archive")
	// ErrTooLarge is returned when an archive exceeds the expansion ratio or size limits.
	ErrTooLarge = errors.New("repack: archive exceeds size or expansion limit")
)

var supportedExts = map[string]struct{}{
	".docx": {},
	".xlsx": {},
	".pptx": {},
	".zip":  {},
	".jar":  {},
	".odt":  {},
}

var zipLocalHeaderMagic = []byte{0x50, 0x4b, 0x03, 0x04}

type packHeader struct {
	OriginalName string       `json:"originalName,omitempty"`
	Members      []packMember `json:"members"`
}

type packMember struct {
	Name    string  `json:"name"`
	Size    int64   `json:"size"`
	ModTime int64   `json:"modTime"`
	Flags   uint16  `json:"flags,omitempty"`
	Method  *uint16 `json:"method,omitempty"`
	Mode    uint32  `json:"mode,omitempty"`
	IsDir   bool    `json:"isDir,omitempty"`
}

// Detect reports whether path looks like a zip-based file eligible for repacking
// (supported extension, size >= 64 KiB, and zip local file header magic).
func Detect(path string) (bool, error) {
	info, err := os.Stat(path)
	if err != nil {
		return false, err
	}
	if info.IsDir() || info.Size() < minDetectSize {
		return false, nil
	}
	ext := strings.ToLower(filepath.Ext(path))
	if _, ok := supportedExts[ext]; !ok {
		return false, nil
	}

	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()

	var magic [4]byte
	if _, err := io.ReadFull(f, magic[:]); err != nil {
		if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
			return false, nil
		}
		return false, err
	}
	return bytes.Equal(magic[:], zipLocalHeaderMagic), nil
}

// Pack unpacks a zip-based file at src and writes a raw (uncompressed body) CRPK2 pack to dst.
// It never modifies src and removes dst on any error.
func Pack(src, dst string) (inflated int64, err error) {
	info, err := os.Stat(src)
	if err != nil {
		return 0, err
	}
	srcSize := info.Size()
	if srcSize > maxZip64Size {
		return 0, fmt.Errorf("%w: source file exceeds 4 GiB", ErrTooLarge)
	}

	zr, err := zip.OpenReader(src)
	if err != nil {
		return 0, err
	}
	defer zr.Close()

	maxAllowed := int64(maxTotalSize)
	if srcSize > 0 && srcSize <= maxTotalSize/maxExpansionRatio {
		ratioLimit := srcSize * maxExpansionRatio
		if ratioLimit < maxAllowed {
			maxAllowed = ratioLimit
		}
	}

	hdr := packHeader{
		OriginalName: filepath.Base(src),
		Members:      make([]packMember, 0, len(zr.File)),
	}

	var declaredTotal int64
	for _, f := range zr.File {
		if !isSafeMemberName(f.Name) {
			return 0, fmt.Errorf("%w: unsafe member path %q", ErrUnsupported, f.Name)
		}
		if isEncrypted(f) {
			return 0, fmt.Errorf("%w: encrypted member %q", ErrUnsupported, f.Name)
		}
		if f.UncompressedSize64 > uint64(maxZip64Size) || f.UncompressedSize64 > uint64(maxTotalSize) {
			return 0, fmt.Errorf("%w: member %q exceeds size limit", ErrTooLarge, f.Name)
		}
		memberSize := int64(f.UncompressedSize64)
		if memberSize > maxAllowed-declaredTotal {
			return 0, fmt.Errorf("%w: total inflated size exceeds limit", ErrTooLarge)
		}
		declaredTotal += memberSize

		isDir := f.FileInfo().IsDir() && memberSize == 0
		method := f.Method
		hdr.Members = append(hdr.Members, packMember{
			Name:    f.Name,
			Size:    memberSize,
			ModTime: f.Modified.UTC().Unix(),
			Flags:   f.Flags,
			Method:  &method,
			Mode:    uint32(f.Mode()),
			IsDir:   isDir,
		})
	}

	hdrBytes, err := json.Marshal(&hdr)
	if err != nil {
		return 0, err
	}
	if len(hdrBytes) > maxHeaderSize {
		return 0, fmt.Errorf("%w: pack header too large", ErrTooLarge)
	}

	out, err := os.Create(dst)
	if err != nil {
		return 0, err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = out.Close()
			_ = os.Remove(dst)
		}
	}()

	if _, err := out.WriteString(packMagicRaw); err != nil {
		return 0, err
	}
	var lenBuf [4]byte
	binary.BigEndian.PutUint32(lenBuf[:], uint32(len(hdrBytes)))
	if _, err := out.Write(lenBuf[:]); err != nil {
		return 0, err
	}
	if _, err := out.Write(hdrBytes); err != nil {
		return 0, err
	}

	zw := rawWriter{out}

	var totalWritten int64
	for i, f := range zr.File {
		if hdr.Members[i].IsDir {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return 0, err
		}
		remaining := maxAllowed - totalWritten
		n, copyErr := io.Copy(zw, io.LimitReader(rc, remaining+1))
		closeErr := rc.Close()
		if copyErr != nil {
			return 0, copyErr
		}
		if closeErr != nil {
			return 0, closeErr
		}
		if n > remaining {
			return 0, fmt.Errorf("%w: actual inflated size exceeds limit", ErrTooLarge)
		}
		if n != hdr.Members[i].Size {
			return 0, fmt.Errorf("%w: member %q size mismatch (%d != %d)", ErrUnsupported, f.Name, n, hdr.Members[i].Size)
		}
		totalWritten += n
	}

	if err := out.Close(); err != nil {
		return 0, err
	}
	cleanup = false
	return totalWritten, nil
}

// rawWriter adapts a file to the writer used for member data (no compression).
type rawWriter struct{ io.Writer }

// Unpack reads a CRPK1/CRPK2 pack at src and re-zips its members with zip.Deflate into dstFile.
// It removes dstFile on any error.
func Unpack(src, dstFile string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	var magic [len(packMagic)]byte
	if _, err := io.ReadFull(in, magic[:]); err != nil {
		return fmt.Errorf("%w: read magic: %v", ErrUnsupported, err)
	}
	if m := string(magic[:]); m != packMagic && m != packMagicRaw {
		return fmt.Errorf("%w: invalid pack magic", ErrUnsupported)
	}
	isRaw := string(magic[:]) == packMagicRaw

	var lenBuf [4]byte
	if _, err := io.ReadFull(in, lenBuf[:]); err != nil {
		return fmt.Errorf("%w: read header length: %v", ErrUnsupported, err)
	}
	hdrLen := binary.BigEndian.Uint32(lenBuf[:])
	if hdrLen == 0 || hdrLen > maxHeaderSize {
		return fmt.Errorf("%w: invalid header length %d", ErrUnsupported, hdrLen)
	}

	hdrBytes := make([]byte, hdrLen)
	if _, err := io.ReadFull(in, hdrBytes); err != nil {
		return fmt.Errorf("%w: read header: %v", ErrUnsupported, err)
	}

	var hdr packHeader
	if err := json.Unmarshal(hdrBytes, &hdr); err != nil {
		return fmt.Errorf("%w: parse header: %v", ErrUnsupported, err)
	}

	var totalExpected int64
	for _, m := range hdr.Members {
		if !isSafeMemberName(m.Name) {
			return fmt.Errorf("%w: unsafe member path %q", ErrUnsupported, m.Name)
		}
		if m.Size < 0 {
			return fmt.Errorf("%w: negative member size for %q", ErrUnsupported, m.Name)
		}
		if m.Size > maxTotalSize-totalExpected {
			return fmt.Errorf("%w: unpacked total size exceeds 2 GiB", ErrTooLarge)
		}
		totalExpected += m.Size
	}

	var body io.Reader = in
	if !isRaw {
		zd, err := zstd.NewReader(in)
		if err != nil {
			return err
		}
		defer zd.Close()
		body = zd
	}

	out, err := os.Create(dstFile)
	if err != nil {
		return err
	}
	cleanup := true
	defer func() {
		if cleanup {
			_ = out.Close()
			_ = os.Remove(dstFile)
		}
	}()

	zw := zip.NewWriter(out)
	for _, m := range hdr.Members {
		fh := &zip.FileHeader{
			Name:     m.Name,
			Modified: time.Unix(m.ModTime, 0).UTC(),
		}
		if m.IsDir && m.Size == 0 {
			fh.Method = zip.Store
			if m.Mode != 0 {
				fh.SetMode(fs.FileMode(m.Mode))
			} else {
				fh.SetMode(os.ModeDir | 0o755)
			}
		} else {
			if m.Method != nil && *m.Method == zip.Store {
				fh.Method = zip.Store
			} else {
				fh.Method = zip.Deflate
			}
			if m.Mode != 0 {
				fh.SetMode(fs.FileMode(m.Mode))
			} else {
				fh.SetMode(0o644)
			}
		}

		w, err := zw.CreateHeader(fh)
		if err != nil {
			return err
		}
		if m.Size > 0 {
			if _, err := io.CopyN(w, body, m.Size); err != nil {
				return err
			}
		}
	}

	var extra [1]byte
	if n, err := body.Read(extra[:]); n > 0 || (err != nil && !errors.Is(err, io.EOF)) {
		_ = zw.Close()
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		return fmt.Errorf("%w: trailing data in pack stream", ErrUnsupported)
	}

	if err := zw.Close(); err != nil {
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func isEncrypted(f *zip.File) bool {
	// Bit 0: standard ZIP encryption; Bit 6: strong encryption; Method 99: WinZip AES.
	return (f.Flags&0x1) != 0 || (f.Flags&0x40) != 0 || f.Method == 99
}

func isSafeMemberName(name string) bool {
	if name == "" || strings.ContainsRune(name, 0) || strings.ContainsRune(name, '\\') {
		return false
	}
	if strings.HasPrefix(name, "/") || filepath.IsAbs(name) {
		return false
	}
	if len(name) >= 2 && name[1] == ':' {
		return false
	}
	trimmed := strings.TrimSuffix(name, "/")
	if trimmed == "" {
		return false
	}
	for _, part := range strings.Split(trimmed, "/") {
		if part == "" || part == ".." {
			return false
		}
	}
	return true
}

// ReadOriginalName reads the CRPK1 header of packPath and returns the validated
// original base filename stored when the pack was created.
func ReadOriginalName(packPath string) (string, error) {
	in, err := os.Open(packPath)
	if err != nil {
		return "", err
	}
	defer in.Close()

	var magic [len(packMagic)]byte
	if _, err := io.ReadFull(in, magic[:]); err != nil {
		return "", fmt.Errorf("%w: read magic: %v", ErrUnsupported, err)
	}
	if m := string(magic[:]); m != packMagic && m != packMagicRaw {
		return "", fmt.Errorf("%w: invalid pack magic", ErrUnsupported)
	}

	var lenBuf [4]byte
	if _, err := io.ReadFull(in, lenBuf[:]); err != nil {
		return "", fmt.Errorf("%w: read header length: %v", ErrUnsupported, err)
	}
	hdrLen := binary.BigEndian.Uint32(lenBuf[:])
	if hdrLen == 0 || hdrLen > maxHeaderSize {
		return "", fmt.Errorf("%w: invalid header length %d", ErrUnsupported, hdrLen)
	}

	hdrBytes := make([]byte, hdrLen)
	if _, err := io.ReadFull(in, hdrBytes); err != nil {
		return "", fmt.Errorf("%w: read header: %v", ErrUnsupported, err)
	}

	var hdr packHeader
	if err := json.Unmarshal(hdrBytes, &hdr); err != nil {
		return "", fmt.Errorf("%w: parse header: %v", ErrUnsupported, err)
	}

	name := strings.TrimSpace(hdr.OriginalName)
	if name == "" || strings.ContainsAny(name, `/\`) || strings.ContainsRune(name, 0) ||
		strings.Contains(name, "..") || filepath.IsAbs(name) || (len(name) >= 2 && name[1] == ':') {
		return "", fmt.Errorf("%w: unsafe original name %q", ErrUnsupported, hdr.OriginalName)
	}
	base := filepath.Base(name)
	if base != name || base == "." || base == ".." {
		return "", fmt.Errorf("%w: unsafe original name %q", ErrUnsupported, hdr.OriginalName)
	}
	return base, nil
}
