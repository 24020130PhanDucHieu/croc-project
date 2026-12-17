package main

import (
	"fmt"
	"math"
	"time"
)

// eventProcessStep carries one step of the send/receive pipeline (analysis,
// repack, restore) to the process log on the Send and Receive tabs. Steps only
// describe what already happened; they never change a decision.
const eventProcessStep = "process:step"

type stepRow struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Best  bool   `json:"best,omitempty"`
}

type processStep struct {
	Phase  string    `json:"phase"` // analyze | repack | restore
	Title  string    `json:"title"`
	Detail string    `json:"detail,omitempty"`
	Level  string    `json:"level,omitempty"` // ok | warn | info (default info)
	Rows   []stepRow `json:"rows,omitempty"`
	At     int64     `json:"at"` // unix ms; 0 for steps carried inside advice
}

// stepSink receives steps as they happen; nil means nobody is listening.
type stepSink func(processStep)

func (s stepSink) send(phase, level, title, detail string, rows ...stepRow) {
	if s == nil {
		return
	}
	s(processStep{Phase: phase, Level: level, Title: title, Detail: detail, Rows: rows, At: time.Now().UnixMilli()})
}

func mbStr(bytes int64) string { return fmt.Sprintf("%.2f MB", float64(bytes)/1e6) }

// msPerMB renders a cost (seconds per raw MB) as milliseconds per MB.
func msPerMB(sec float64) string { return fmt.Sprintf("%.0f ms/MB", sec*1000) }

// explainAnalysis narrates how an advice was reached, from the same inputs the
// decision used. It is a pure description: nothing here feeds back into it.
func explainAnalysis(s dataSample, link float64, known bool, limit float64, a techniqueAdvice) []processStep {
	var out []processStep
	add := func(level, title, detail string, rows ...stepRow) {
		out = append(out, processStep{Phase: "analyze", Level: level, Title: title, Detail: detail, Rows: rows})
	}

	add("info", "Lấy mẫu dữ liệu",
		fmt.Sprintf("Đọc %.0f KiB rải ở đầu/giữa/cuối của %d file (tổng %s).", float64(s.Bytes)/1024, s.Files, mbStr(s.TotalBytes)),
		stepRow{Label: "Entropy", Value: fmt.Sprintf("%.2f bit/byte", s.Entropy)},
		stepRow{Label: "S2", Value: fmt.Sprintf("tỉ lệ %.0f%% · %.0f MB/s", s.S2Ratio*100, s.S2MBps)},
		stepRow{Label: "zstd mạnh", Value: fmt.Sprintf("tỉ lệ %.0f%% · %.0f MB/s", s.ZstdRatio*100, s.ZstdMBps)},
	)

	if known && link > 0 {
		add("ok", "Tốc độ link", fmt.Sprintf("Ước lượng %.1f MB/s (%s).", link, a.LinkSource))
	} else {
		add("warn", "Tốc độ link", "Chưa biết (chưa có lần truyền trước qua relay này): so sánh ở các mức 1, 10, 100 MB/s và chọn bộ ít thiệt nhất.")
	}

	switch a.Class {
	case "tiny":
		add("info", "Phân loại dữ liệu", "Dưới 1 MiB: cách nén ít ảnh hưởng, dùng cấu hình mặc định.")
	case "unknown":
		add("warn", "Phân loại dữ liệu", "Không đo được: dùng cấu hình mặc định.")
	case "incompressible":
		add("warn", "Phân loại dữ liệu",
			fmt.Sprintf("Không nén được: entropy %.2f hoặc tỉ lệ nén tốt nhất %.0f%% vượt ngưỡng (7,9 bit/byte hoặc 97%%).", s.Entropy, math.Min(s.S2Ratio, s.ZstdRatio)*100))
	default:
		add("ok", "Phân loại dữ liệu", fmt.Sprintf("%s: tỉ lệ nén tốt nhất đo được %.0f%%.", className(a.Class), math.Min(s.S2Ratio, s.ZstdRatio)*100))
	}

	if a.Class != "tiny" && a.Class != "unknown" && s.S2MBps > 0 && s.ZstdMBps > 0 {
		if limit > 0 {
			add("info", "Giới hạn upload", fmt.Sprintf("%.1f MB/s tính trên dữ liệu gốc nên nén không rút ngắn thời gian: chọn bộ nhẹ CPU.", limit))
		} else if known && link > 0 {
			cheap, full := setCosts(s, link)
			stored := 1 / link
			add("info", "Bảng chi phí (thời gian gửi 1 MB)", "Nén + gửi phần đã nén, tại link đã ước lượng.",
				stepRow{Label: "Gửi thô", Value: msPerMB(stored), Best: stored <= cheap && stored <= full},
				stepRow{Label: "Bộ nhẹ (S2)", Value: msPerMB(cheap), Best: cheap < stored && cheap <= full},
				stepRow{Label: "Bộ đầy đủ (+zstd mạnh)", Value: msPerMB(full), Best: full < cheap && full < stored},
			)
		} else {
			rows := make([]stepRow, 0, len(unknownLinkGrid))
			for _, l := range unknownLinkGrid {
				cheap, full := setCosts(s, l)
				rows = append(rows, stepRow{
					Label: fmt.Sprintf("Link %g MB/s", l),
					Value: fmt.Sprintf("nhẹ %s · đầy đủ %s", msPerMB(cheap), msPerMB(full)),
					Best:  full < cheap,
				})
			}
			add("info", "Bảng chi phí ở các mức link giả định", "Chọn bộ có mức thiệt tối đa nhỏ hơn.", rows...)
		}
	}

	var on []stepRow
	for _, n := range []struct {
		name string
		on   bool
	}{{"Nén thích ứng", a.Tech.Adaptive}, {"Kiểm tra entropy", a.Tech.EntropySkip}, {"Thử nén thưa dần", a.Tech.Backoff}, {"zstd mạnh hơn", a.Tech.ZstdBest}, {"Pipeline", a.Tech.Pipeline}} {
		v := "tắt"
		if n.on {
			v = "bật"
		}
		on = append(on, stepRow{Label: n.name, Value: v, Best: n.on})
	}
	add("ok", "Kết quả: bộ kỹ thuật được chọn", a.Reason, on...)

	if s.RepackBytes > 0 {
		rows := []stepRow{
			{Label: "File zip/Office", Value: mbStr(s.RepackBytes)},
		}
		if s.RepackRatio > 0 {
			rows = append(rows,
				stepRow{Label: "Dung lượng sau giải nén + nén", Value: fmt.Sprintf("%.0f%% bản gốc", s.RepackRatio*100)},
				stepRow{Label: "Tốc độ xử lý", Value: fmt.Sprintf("%.0f MB/s", s.RepackMBps)},
			)
		}
		if a.Repack {
			add("ok", "Giải nén rồi nén lại: bật", fmt.Sprintf("Tiết kiệm ước tính %s trên đường truyền (từ 15%% trở lên và nhanh hơn).", mbStr(int64(a.RepackSaving))), rows...)
		} else {
			add("info", "Giải nén rồi nén lại: tắt", "Tiết kiệm dưới 15% hoặc thời gian giải nén lớn hơn thời gian tiết kiệm được.", rows...)
		}
	}
	return out
}
