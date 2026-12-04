// Package autoeval turns raw transfer timings into the verdict on the Send
// tab's automatic technique choice: how often it is within tolerance of the
// best fixed preset, and whether it ever loses clearly to plain croc.
package autoeval

import "sort"

// Tolerance is how much slower than the reference the automatic choice may
// be and still count as equal: run-to-run noise on a loopback link is a few
// percent, so a smaller gap proves nothing.
const Tolerance = 0.05

// OrigPreset is the preset id of plain croc, the do-no-harm reference.
const OrigPreset = "croc-goc"

// Run is one timed transfer of one file at one link rate with one preset.
type Run struct {
	File      string
	RateMbps  float64
	Preset    string
	Rep       int
	Seconds   float64
	WireBytes int64
	OK        bool // the received file hashed equal to the sent one
}

// Choice is what the automatic mode picked for one file at one link rate: the
// id of the preset whose technique set it selected.
type Choice struct {
	File        string
	RateMbps    float64
	Preset      string
	Class       string
	Reason      string
	AnalyzeSecs float64
}

// Cell compares the automatic choice with every fixed preset for one file at
// one link rate, using median times of the runs that verified.
type Cell struct {
	File     string
	RateMbps float64
	Median   map[string]float64 // preset -> median seconds
	Spread   map[string]float64 // preset -> (max-min)/median, the noise
	Best     string             // fastest fixed preset
	BestSecs float64
	Auto     string // preset the automatic mode chose
	AutoSecs float64
	Class    string
	Reason   string
	// VsBest and VsOrig are AutoSecs divided by the best preset's and by plain
	// croc's time; 1.0 means equal.
	VsBest, VsOrig   float64
	Within           bool // AutoSecs <= (1+Tolerance) * BestSecs
	NotWorseThanOrig bool // AutoSecs <= (1+Tolerance) * plain croc
	Complete         bool // every preset had at least one verified run
}

// Report is the whole evaluation.
type Report struct {
	Cells      []Cell
	Total      int
	Within     int
	Violations []Cell // cells missing either bar
}

func median(v []float64) float64 {
	s := append([]float64(nil), v...)
	sort.Float64s(s)
	n := len(s)
	if n == 0 {
		return 0
	}
	if n%2 == 1 {
		return s[n/2]
	}
	return (s[n/2-1] + s[n/2]) / 2
}

type key struct {
	file string
	rate float64
}

// Summarize builds one Cell per Choice. Runs whose hash did not verify are
// ignored: a fast wrong answer must not win. A choice whose preset has no
// verified run counts as a violation, never as a pass.
func Summarize(runs []Run, choices []Choice) Report {
	times := map[key]map[string][]float64{}
	for _, r := range runs {
		if !r.OK {
			continue
		}
		k := key{r.File, r.RateMbps}
		if times[k] == nil {
			times[k] = map[string][]float64{}
		}
		times[k][r.Preset] = append(times[k][r.Preset], r.Seconds)
	}
	seenPreset := map[string]bool{}
	for _, r := range runs {
		seenPreset[r.Preset] = true
	}

	var rep Report
	for _, ch := range choices {
		per := times[key{ch.File, ch.RateMbps}]
		c := Cell{File: ch.File, RateMbps: ch.RateMbps, Auto: ch.Preset, Class: ch.Class, Reason: ch.Reason,
			Median: map[string]float64{}, Spread: map[string]float64{}, Complete: true}
		for p := range seenPreset {
			ts := per[p]
			if len(ts) == 0 {
				c.Complete = false
				continue
			}
			m := median(ts)
			c.Median[p] = m
			lo, hi := ts[0], ts[0]
			for _, t := range ts {
				if t < lo {
					lo = t
				}
				if t > hi {
					hi = t
				}
			}
			c.Spread[p] = (hi - lo) / m
			if c.Best == "" || m < c.BestSecs || (m == c.BestSecs && p < c.Best) {
				c.Best, c.BestSecs = p, m
			}
		}
		if auto, ok := c.Median[ch.Preset]; ok && c.BestSecs > 0 {
			c.AutoSecs = auto
			c.VsBest = auto / c.BestSecs
			c.Within = auto <= (1+Tolerance)*c.BestSecs
			c.NotWorseThanOrig = true
			if orig, ok := c.Median[OrigPreset]; ok && orig > 0 {
				c.VsOrig = auto / orig
				c.NotWorseThanOrig = auto <= (1+Tolerance)*orig
			}
		}
		rep.Total++
		if c.Within {
			rep.Within++
		}
		if !c.Within || !c.NotWorseThanOrig {
			rep.Violations = append(rep.Violations, c)
		}
		rep.Cells = append(rep.Cells, c)
	}
	return rep
}
