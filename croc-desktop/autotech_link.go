package main

import (
	"math/bits"
	"path/filepath"
	"sort"
	"strings"
)

const (
	linkRunsConsidered = 5       // newest comparable runs the estimate looks at
	linkMinDurationMs  = 1000    // shorter runs are dominated by start-up
	linkMinWireBytes   = 1 << 20 // and so are runs that moved very little
	historyMinGain     = 0.10    // a gap inside the noise proves nothing
)

// relayKey names the relay the next transfer will use, as run records do.
func relayKey(s Settings) string {
	r := strings.ToLower(strings.TrimSpace(s.RelayAddress))
	if r == "" {
		r = strings.ToLower(strings.TrimSpace(s.RelayAddress6))
	}
	return r
}

// estimateLink guesses the link speed in MB/s for the next transfer:
//  1. the upload limit set in Settings, which is a ceiling the user chose;
//  2. else the fastest of the last few unthrottled transfers through the same
//     relay, because a measured speed can only be at or below the real link;
//  3. else unknown.
func estimateLink(s Settings, runs []runRecord) (mbps float64, source string, known bool) {
	if limit := parseThrottleMbps(s.ThrottleUpload); limit > 0 {
		return limit / 8, "giới hạn upload", true // parseThrottleMbps is in Mbit/s
	}
	relay := relayKey(s)
	if relay == "" {
		return 0, "chưa biết", false
	}
	var usable []runRecord
	for _, r := range runs {
		if r.Status != "completed" || r.Source != "truyền" || strings.ToLower(r.Relay) != relay ||
			r.RateLimitMbps != 0 || r.DurationMs < linkMinDurationMs || r.WireBytes < linkMinWireBytes {
			continue
		}
		usable = append(usable, r)
	}
	if len(usable) == 0 {
		return 0, "chưa biết", false
	}
	sort.SliceStable(usable, func(i, j int) bool { return usable[i].StartedAt.After(usable[j].StartedAt) })
	if len(usable) > linkRunsConsidered {
		usable = usable[:linkRunsConsidered]
	}
	for _, r := range usable {
		if v := float64(r.WireBytes) / (float64(r.DurationMs) / 1000) / 1e6; v > mbps {
			mbps = v
		}
	}
	return mbps, "lần gửi trước", true
}

// sizeBucket groups sizes by their order of magnitude (powers of two of MiB).
func sizeBucket(size int64) int { return bits.Len64(uint64(size >> 20)) }

func fileExt(name string) string { return strings.ToLower(filepath.Ext(name)) }

// historyPrefers looks for earlier real transfers of the same kind of file
// (same extension and size bucket) through the same relay that were sent with
// different technique presets. It returns the preset that was clearly fastest
// (by more than historyMinGain over the runner-up) when at least two presets
// have been tried.
func historyPrefers(runs []runRecord, fileName string, size int64, relay string) (name string, gain float64, ok bool) {
	ext, bucket := fileExt(fileName), sizeBucket(size)
	relay = strings.ToLower(strings.TrimSpace(relay))
	sum, n := map[string]float64{}, map[string]int{}
	for _, r := range runs {
		if r.Status != "completed" || r.Source != "truyền" || r.MBps <= 0 || relay == "" ||
			strings.ToLower(r.Relay) != relay || fileExt(r.FileName) != ext || sizeBucket(r.SizeBytes) != bucket {
			continue
		}
		switch r.TechniqueName {
		case "(chưa rõ)", "tuỳ chọn", "nén thích ứng", "":
			continue // not a preset the Send tab can select again
		}
		sum[r.TechniqueName] += r.MBps
		n[r.TechniqueName]++
	}
	if len(sum) < 2 {
		return "", 0, false
	}
	type avg struct {
		name string
		v    float64
	}
	var all []avg
	for k, v := range sum {
		all = append(all, avg{k, v / float64(n[k])})
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].v != all[j].v {
			return all[i].v > all[j].v
		}
		return all[i].name < all[j].name
	})
	gain = all[0].v/all[1].v - 1
	if gain <= historyMinGain {
		return "", 0, false
	}
	return all[0].name, gain, true
}
