package main

import (
	"fmt"
	"time"

	"github.com/schollz/croc/v11/src/croc"
)

const analyzeDeadline = 2 * time.Second

// fallbackAdvice is what the Send tab gets when nothing could be analysed:
// the defaults plus the reason, so a send is never blocked.
func fallbackAdvice(reason string) techniqueAdvice {
	return techniqueAdvice{Tech: croc.DefaultTechnique(), Class: "unknown", Reason: reason, LinkSource: "chưa biết"}
}

// AnalyzeForTechnique looks at the files about to be sent and recommends the
// technique set expected to move them fastest: it samples the data, estimates
// the link, applies the cost model, then lets earlier real transfers of the
// same kind of file through the same relay overrule it when they clearly
// disagree. It never returns an error: a failed analysis yields the defaults.
func (a *App) AnalyzeForTechnique(paths []string) techniqueAdvice {
	if len(paths) == 0 {
		return fallbackAdvice("Chưa chọn file: dùng cấu hình mặc định.")
	}
	sample, err := sampleData(paths, analyzeDeadline)
	if err != nil {
		return fallbackAdvice("Không phân tích được dữ liệu (" + err.Error() + "): dùng cấu hình mặc định.")
	}

	a.settingsMu.Lock()
	settings := a.settings
	a.settingsMu.Unlock()
	var runs []runRecord
	if a.tm.runs != nil {
		runs = a.tm.runs.List()
	}

	link, source, known := estimateLink(settings, runs)
	advice := decideTechnique(sample, link, known)
	advice.LinkSource = source
	if known {
		advice.Reason += fmt.Sprintf(" (băng thông lấy từ: %s)", source)
	}

	if name, gain, ok := historyPrefers(runs, baseName(paths[0]), sample.TotalBytes, relayKey(settings)); ok {
		for _, p := range techniquePresetList() {
			if p.Name == name && p.Tech != advice.Tech {
				advice.Tech = p.Tech
				advice.Reason += fmt.Sprintf(" Các lần gửi trước cùng loại file qua relay này cho thấy \"%s\" nhanh hơn ~%.0f%%: dùng theo kết quả thực tế.", name, gain*100)
				break
			}
		}
	}
	return advice
}
