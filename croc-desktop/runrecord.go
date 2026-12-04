package main

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/schollz/croc/v11/src/croc"
)

// techniqueName names a technique selection: the preset it equals, else
// "tuỳ chọn". A receiver only knows the negotiated part.
func techniqueName(t croc.Technique, side string, presets []techniquePreset) string {
	if side == "receive" {
		if !t.Adaptive {
			return "croc gốc"
		}
		return "nén thích ứng"
	}
	for _, p := range presets {
		if p.Tech == t {
			return p.Name
		}
	}
	return "tuỳ chọn"
}

// parseThrottleMbps converts croc's upload limit ("500k", "2m", bytes/s) to Mbit/s; 0 when unset.
func parseThrottleMbps(s string) float64 {
	s = strings.TrimSpace(strings.ToLower(s))
	if s == "" {
		return 0
	}
	mult := 1.0
	switch s[len(s)-1] {
	case 'k':
		mult, s = 1e3, s[:len(s)-1]
	case 'm':
		mult, s = 1e6, s[:len(s)-1]
	case 'g':
		mult, s = 1e9, s[:len(s)-1]
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || v <= 0 {
		return 0
	}
	return v * mult * 8 / 1e6
}

func savedPct(raw, wire int64) float64 {
	if raw <= 0 || wire <= 0 {
		return 0
	}
	if p := (1 - float64(wire)/float64(raw)) * 100; p > 0 {
		return p
	}
	return 0
}

// recordRun saves the finished transfer as a run. rep and summary may be nil
// (cancelled before any data).
func (t *transferManager) recordRun(isSender bool, status, file string, size int64, started time.Time,
	rep *monitorReport, summary *compressionSummary, presets []techniquePreset, rateMbps float64) {
	if t.runs == nil || movedNoData(status, rep, summary) {
		return
	}
	side := "receive"
	if isSender {
		side = "send"
	}
	r := runRecord{StartedAt: started, Source: "truyền", Side: side, FileName: file, SizeBytes: size,
		RateLimitMbps: rateMbps, Relay: t.relayAddr(), Status: status}
	if rep != nil {
		r.Technique = rep.Techniques
		r.RawBytes, r.WireBytes, r.Chunks = rep.Chunks.RawBytes, rep.Chunks.WireBytes, rep.Chunks.Count
		r.CodecMix = rep.Chunks.PerCodec
		r.Series = rep.Series
		if len(rep.Decisions) > 0 {
			r.Decisions = map[string]int{}
			for _, d := range rep.Decisions {
				r.Decisions[d.Kind]++
			}
		}
		if !rep.StartedAt.IsZero() {
			r.StartedAt = rep.StartedAt
		}
	} else {
		r.Technique = croc.DefaultTechnique()
	}
	if r.RawBytes == 0 {
		r.RawBytes = size
	}
	r.TechniqueName = techniqueName(r.Technique, side, presets)
	if rep == nil {
		r.TechniqueName = "(chưa rõ)" // no monitor data: do not pass the defaults off as the choice
	}
	if summary != nil {
		r.DurationMs, r.MBps = summary.DurationMs, summary.BytesPerSec/1e6
	}
	r.SavedPct = savedPct(r.RawBytes, r.WireBytes)
	if status == "completed" { // croc verifies the file hash before reporting completion
		ok := true
		r.HashOK = &ok
	}
	t.runs.Add(r)
}

// movedNoData reports whether a transfer ended in error before any data or
// file information existed (a wrong code, a relay that was unreachable).
func movedNoData(status string, rep *monitorReport, summary *compressionSummary) bool {
	return status == "error" && summary == nil && (rep == nil || rep.Chunks.Count == 0)
}

// runFileLabel names what a transfer moved: the first file (base name only),
// with a count when there are more.
func runFileLabel(first string, total int, isText bool) string {
	if isText {
		return "văn bản"
	}
	if first == "" {
		return "(không rõ)"
	}
	n := baseName(first)
	if total > 1 {
		return fmt.Sprintf("%s và %d file khác", n, total-1)
	}
	return n
}

// saveCompareRuns stores each result of an in-app comparison as a run.
func (a *App) saveCompareRuns(res []compareResult, src compareSource, rateMbps float64) {
	if a.tm.runs == nil {
		return
	}
	name := "dữ liệu mẫu: " + src.Kind
	if src.Path != "" {
		name = baseName(src.Path)
	}
	presets := a.GetTechniquePresets()
	for _, c := range res {
		ok := c.HashOK
		tech := croc.Technique{}
		for _, p := range presets {
			if p.ID == c.Preset {
				tech = p.Tech
			}
		}
		a.tm.runs.Add(runRecord{
			StartedAt: time.Now().Add(-time.Duration(c.Seconds * float64(time.Second))), Source: "so sánh", Side: "send",
			FileName: name, SizeBytes: c.SizeBytes, Technique: tech, TechniqueName: c.Label,
			RateLimitMbps: rateMbps, DurationMs: int64(c.Seconds * 1000), MBps: c.MBps,
			RawBytes: c.SizeBytes, WireBytes: c.WireBytes, SavedPct: savedPct(c.SizeBytes, c.WireBytes),
			CodecMix: c.CodecMix, HashOK: &ok, Status: "completed"})
	}
}
