package main

import (
	"fmt"
	"math"

	"github.com/schollz/croc/v11/src/croc"
)

// Named thresholds of the technique chooser.
const (
	tinyBytes            = 1 << 20 // below this the choice hardly matters
	incompressibleEntrop = 7.9     // bit/byte, croc's own skip threshold
	incompressibleRatio  = 0.97    // best codec still leaves ≥ 97% of the bytes
	lightRatio           = 0.7     // between this and incompressibleRatio: little to gain
	// the adaptive controller probes codecs while it runs; strong zstd must
	// beat the cheaper set by more than this overhead to be worth enabling
	probeOverhead = 0.05
)

// speeds (MB/s) the link may have when it is not known, slow to fast
var unknownLinkGrid = []float64{1, 10, 100}

// techniqueAdvice is what the Send tab shows and applies.
type techniqueAdvice struct {
	Tech         croc.Technique `json:"tech"`
	Class        string         `json:"class"` // incompressible | light | compressible | tiny | unknown
	Reason       string         `json:"reason"`
	LinkMBps     float64        `json:"linkMBps"`   // 0 when unknown
	LinkSource   string         `json:"linkSource"` // filled in by the caller
	SampleRatio  float64        `json:"sampleRatio"`
	TotalBytes   int64          `json:"totalBytes"` // raw size of the analysed files
	Entropy      float64        `json:"entropy"`
	Repack       bool           `json:"repack"`
	RepackSaving float64        `json:"repackSaving"`
	Steps        []processStep  `json:"steps,omitempty"` // how the advice was reached, for the process log
}

// cheapSet is the controller with S2 and the entropy skip but without the
// slower strong zstd; it is also what suits data that will not compress.
func cheapSet() croc.Technique {
	t := croc.DefaultTechnique()
	t.ZstdBest = false
	return t
}

// secondsPerMB is the time to move 1 MB of raw data when compressing at
// speed cMBps down to the given ratio over a link of lMBps (compression and
// sending one after the other, as croc does).
func secondsPerMB(cMBps, ratio, lMBps float64) float64 {
	return 1/cMBps + ratio/lMBps
}

// costs of the two candidate sets at one link speed. The cheap set can always
// fall back to stored; the full set adds strong zstd but pays the probing overhead.
func setCosts(s dataSample, l float64) (cheap, full float64) {
	stored := 1 / l
	cheap = math.Min(stored, secondsPerMB(s.S2MBps, s.S2Ratio, l))
	zstd := secondsPerMB(s.ZstdMBps, s.ZstdRatio, l)
	full = (1 + probeOverhead) * math.Min(cheap, zstd)
	return cheap, full
}

// decideTechnique picks the technique set with the lowest expected time.
// linkKnown=false means the link speed is a guess: then the set whose worst
// case over the grid of plausible speeds loses least is chosen.
func decideTechnique(s dataSample, linkMBps float64, linkKnown bool) techniqueAdvice {
	if linkMBps <= 0 {
		linkKnown = false
		linkMBps = 0
	}
	a := techniqueAdvice{Entropy: s.Entropy, SampleRatio: math.Min(s.S2Ratio, s.ZstdRatio), LinkMBps: linkMBps}
	if !linkKnown {
		a.LinkMBps = 0
	}

	if s.Bytes == 0 {
		a.Tech, a.Class = croc.DefaultTechnique(), "unknown"
		a.Reason = "Không đọc được dữ liệu mẫu: dùng cấu hình mặc định."
		return a
	}
	if s.TotalBytes < tinyBytes {
		a.Tech, a.Class = croc.DefaultTechnique(), "tiny"
		a.Reason = "Dữ liệu nhỏ (dưới 1 MiB): cách nén ít ảnh hưởng, dùng cấu hình mặc định."
		return a
	}
	if s.S2MBps <= 0 || s.ZstdMBps <= 0 || s.S2Ratio <= 0 || s.ZstdRatio <= 0 {
		a.Tech, a.Class = croc.DefaultTechnique(), "unknown"
		a.Reason = "Không đo được tốc độ nén: dùng cấu hình mặc định."
		return a
	}

	best := math.Min(s.S2Ratio, s.ZstdRatio)
	switch {
	case s.Entropy >= incompressibleEntrop || best >= incompressibleRatio:
		a.Class = "incompressible"
	case best >= lightRatio:
		a.Class = "light"
	default:
		a.Class = "compressible"
	}
	if a.Class == "incompressible" {
		a.Tech = cheapSet()
		a.Reason = fmt.Sprintf("Dữ liệu gần như không nén được (entropy %.1f bit/byte, còn ~%.0f%%): bỏ nén mạnh để khỏi tốn CPU, bộ điều khiển sẽ gửi nguyên.",
			s.Entropy, best*100)
		applyRepackAdvice(&a, s, linkMBps, linkKnown)
		return a
	}

	useFull := false
	var gain float64
	if linkKnown {
		cheap, full := setCosts(s, linkMBps)
		useFull = full < cheap
		gain = 1 - full/cheap
	} else {
		var worstCheap, worstFull float64
		for _, l := range unknownLinkGrid {
			cheap, full := setCosts(s, l)
			bestHere := math.Min(cheap, full)
			worstCheap = math.Max(worstCheap, cheap/bestHere-1)
			worstFull = math.Max(worstFull, full/bestHere-1)
		}
		useFull = worstFull < worstCheap
	}
	a.Tech = cheapSet()
	if useFull {
		a.Tech = croc.DefaultTechnique()
	}

	ratios := fmt.Sprintf("S2 còn ~%.0f%%, zstd mạnh còn ~%.0f%%", s.S2Ratio*100, s.ZstdRatio*100)
	switch {
	case linkKnown && useFull:
		a.Reason = fmt.Sprintf("Dữ liệu %s (%s). Băng thông ~%.1f MB/s đủ chậm nên zstd mạnh nhanh hơn ~%.0f%%: bật đủ kỹ thuật.",
			className(a.Class), ratios, linkMBps, gain*100)
	case linkKnown:
		a.Reason = fmt.Sprintf("Dữ liệu %s (%s). Băng thông ~%.1f MB/s: zstd mạnh (%.0f MB/s) không lợi hơn S2 nên tắt để đỡ tốn CPU.",
			className(a.Class), ratios, linkMBps, s.ZstdMBps)
	case useFull:
		a.Reason = fmt.Sprintf("Dữ liệu %s (%s). Chưa biết băng thông: bật đủ kỹ thuật vì thiệt hại tối đa nhỏ nhất trên dải 1–100 MB/s.",
			className(a.Class), ratios)
	default:
		a.Reason = fmt.Sprintf("Dữ liệu %s (%s). Chưa biết băng thông: tắt zstd mạnh vì thiệt hại tối đa nhỏ nhất trên dải 1–100 MB/s.",
			className(a.Class), ratios)
	}
	applyRepackAdvice(&a, s, linkMBps, linkKnown)
	return a
}

// applyRepackAdvice enables smart repack when estimated wire saving is >= 15%
// and repacking time is smaller than the transmission time saved.
func applyRepackAdvice(a *techniqueAdvice, s dataSample, linkMBps float64, linkKnown bool) {
	if s.TotalBytes < tinyBytes || s.RepackBytes <= 0 || s.RepackRatio <= 0 || s.RepackMBps <= 0 {
		return
	}
	saving := float64(s.RepackBytes) * (1 - s.RepackRatio)
	if saving/float64(s.RepackBytes) < 0.15 {
		return
	}
	effLink := linkMBps
	if !linkKnown {
		effLink = unknownLinkGrid[0]
	}
	if float64(s.RepackBytes)/s.RepackMBps >= saving/effLink {
		return
	}
	a.Repack = true
	a.RepackSaving = saving
	savingMB := saving / (1 << 20)
	if linkKnown {
		a.Reason += fmt.Sprintf(" Giải nén rồi nén lại tiết kiệm ~%.1f MB (máy nhận cần cùng phiên bản mới; file khôi phục mở bình thường nhưng không giống hệt từng byte file gốc).", savingMB)
	} else {
		a.Reason += fmt.Sprintf(" Chưa biết băng thông (ước tính ở mức %.0f MB/s): giải nén rồi nén lại tiết kiệm ~%.1f MB (máy nhận cần cùng phiên bản mới; file khôi phục mở bình thường nhưng không giống hệt từng byte file gốc).", effLink, savingMB)
	}
}

// decideWithLimit is decideTechnique for a send with an upload limit. croc
// counts the limit on the raw bytes before compression, so while it binds every
// technique takes the same time (raw / limit) and compression cannot help: the
// CPU-light set is chosen. The limit does not bind when the measured link is
// slower than what the limited stream would put on the wire (limit x ratio).
func decideWithLimit(s dataSample, linkMBps float64, linkKnown bool, limit float64) techniqueAdvice {
	a := decideTechnique(s, linkMBps, linkKnown)
	if limit <= 0 || a.Class == "tiny" || a.Class == "unknown" || a.Class == "incompressible" {
		return a
	}
	if linkKnown && linkMBps > 0 && limit*a.SampleRatio > linkMBps {
		return a // the link is the bottleneck, not the limit
	}
	a.Tech = cheapSet()
	a.Reason = fmt.Sprintf("Giới hạn upload %.1f MB/s được tính trên dữ liệu gốc nên nén không rút ngắn thời gian: chọn cách nhẹ CPU.", limit)
	a.LinkMBps = 0
	return a
}

func className(c string) string {
	if c == "light" {
		return "nén được ít"
	}
	return "nén tốt"
}
