package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"croc-desktop/bench/datasets"
)

// Compare events: the same shapes as the bench:* events, kept separate so the
// Benchmark tab and the Send tab's comparison do not mix their results.
const (
	eventCompareProgress = "compare:progress" // benchProgress (Variant = preset id)
	eventCompareResult   = "compare:result"   // compareResult
	eventCompareDone     = "compare:done"     // []compareResult
	eventCompareError    = "compare:error"    // string
)

// maxCompareBytes caps how much of a chosen file a comparison sends: each
// preset sends it through a throttled link, so a big file would take hours.
const maxCompareBytes = 64 << 20

type compareResult struct {
	benchResult
	Preset    string `json:"preset"`
	Label     string `json:"label"`
	Truncated bool   `json:"truncated,omitempty"` // only the first 64 MB of the file was sent
}

// compareSource is the data to send: a file the user chose, or a generated
// dataset of the given kind and size.
type compareSource struct {
	Path   string
	Kind   string
	SizeMB int
}

func (a *App) presetsByID(ids []string) ([]techniquePreset, error) {
	all := map[string]techniquePreset{}
	for _, p := range a.GetTechniquePresets() {
		all[p.ID] = p
	}
	var out []techniquePreset
	for _, id := range ids {
		p, ok := all[id]
		if !ok {
			return nil, fmt.Errorf("unknown technique preset %q", id)
		}
		out = append(out, p)
	}
	return out, nil
}

// prepareCompareSource returns the file to send. A file larger than maxBytes
// is replaced by a copy of its first maxBytes bytes.
func prepareCompareSource(work string, src compareSource, maxBytes int64) (path string, truncated bool, err error) {
	if src.Path == "" {
		k, ok := benchKinds[src.Kind]
		if !ok {
			return "", false, fmt.Errorf("unknown dataset %q", src.Kind)
		}
		p, err := datasets.Generate(work, k, int64(src.SizeMB)<<20)
		return p, false, err
	}
	st, err := os.Stat(src.Path)
	if err != nil {
		return "", false, err
	}
	if st.IsDir() {
		return "", false, fmt.Errorf("choose a single file to compare, not a folder")
	}
	if st.Size() <= maxBytes {
		return src.Path, false, nil
	}
	in, err := os.Open(src.Path)
	if err != nil {
		return "", false, err
	}
	defer in.Close()
	out := filepath.Join(work, filepath.Base(src.Path))
	f, err := os.Create(out)
	if err != nil {
		return "", false, err
	}
	defer f.Close()
	if _, err := io.CopyN(f, in, maxBytes); err != nil {
		return "", false, err
	}
	return out, true, nil
}

// runCompare sends the source once per preset through its own relay and
// throttled link and returns one result per preset, in order.
func runCompare(ctx context.Context, src compareSource, presets []techniquePreset, rateMbps float64,
	emit func(string, interface{})) ([]compareResult, error) {
	work, err := os.MkdirTemp("", "croc-desktop-compare-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(work)
	path, truncated, err := prepareCompareSource(work, src, maxCompareBytes)
	if err != nil {
		return nil, err
	}
	want, err := sha256File(path)
	if err != nil {
		return nil, err
	}
	var out []compareResult
	for _, p := range presets {
		r, err := runBenchVariant(ctx, p.ID, p.Tech, path, want, rateMbps, work, emit, eventCompareProgress)
		if err != nil {
			return out, fmt.Errorf("%s: %w", p.Name, err)
		}
		cr := compareResult{benchResult: r, Preset: p.ID, Label: p.Name, Truncated: truncated}
		cr.Kind, cr.RateMbps = src.Kind, rateMbps
		emit(eventCompareResult, cr)
		out = append(out, cr)
	}
	return out, nil
}

// RunCompare sends the same data once per technique preset and reports the
// results via compare:* events. path is a file chosen in the Send tab (first
// file only; at most 64 MB are sent); with an empty path a generated dataset
// of the given kind is used. It holds the transfer slot like RunQuickBenchmark.
func (a *App) RunCompare(paths []string, kind string, rateMbps float64, sizeMB int, presetIDs []string) error {
	if len(presetIDs) < 2 {
		return fmt.Errorf("choose at least two technique presets to compare")
	}
	presets, err := a.presetsByID(presetIDs)
	if err != nil {
		return err
	}
	src := compareSource{Kind: kind, SizeMB: sizeMB}
	if len(paths) > 0 {
		src = compareSource{Path: paths[0]}
	} else if _, ok := benchKinds[kind]; !ok {
		return fmt.Errorf("unknown dataset %q", kind)
	}
	if rateMbps < 1 || rateMbps > 1000 {
		return fmt.Errorf("bandwidth must be between 1 and 1000 Mbps")
	}
	if len(paths) == 0 && (sizeMB < 1 || sizeMB > 64) {
		return fmt.Errorf("size must be between 1 and 64 MB")
	}
	tctx, err := a.tm.tryStart(true)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(tctx)
	a.bench.mu.Lock()
	a.bench.cancel = cancel
	a.bench.mu.Unlock()
	a.logInfo("bench", "compare: %d preset(s), %.0f Mbps", len(presets), rateMbps)
	go func() {
		res, err := runCompare(ctx, src, presets, rateMbps, a.tm.emitEvent)
		a.saveCompareRuns(res, src, rateMbps) // partial results are kept too
		cancelled := ctx.Err() != nil
		cancel()
		a.bench.mu.Lock()
		a.bench.cancel = nil
		a.bench.mu.Unlock()
		a.tm.reset()
		if err != nil {
			if cancelled {
				err = fmt.Errorf("comparison cancelled")
			}
			a.logError("bench", "compare failed: %s", err)
			a.tm.emitEvent(eventCompareError, err.Error())
			return
		}
		for _, r := range res {
			a.logInfo("bench", "%s: %.2f s, %.2f MB/s, wire %d B, hash ok %v", r.Label, r.Seconds, r.MBps, r.WireBytes, r.HashOK)
		}
		a.tm.emitEvent(eventCompareDone, res)
	}()
	return nil
}
