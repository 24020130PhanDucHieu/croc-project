package main

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"html"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// ---- bound methods ----

// ListRuns returns the saved runs, newest first (without their series).
func (a *App) ListRuns() []runRecord { return a.tm.runs.List() }

// GetRun returns one run with its speed series.
func (a *App) GetRun(id string) (*runRecord, error) {
	r, ok := a.tm.runs.Get(id)
	if !ok {
		return nil, fmt.Errorf("run %q not found", id)
	}
	return &r, nil
}

func (a *App) DeleteRun(id string) error        { return a.tm.runs.Delete(id) }
func (a *App) ClearRuns()                       { a.tm.runs.Clear() }
func (a *App) SetRunNote(id, note string) error { return a.tm.runs.SetNote(id, note) }
func (a *App) ExportRunsCSV(ids []string) (string, error) {
	return a.exportRuns(ids, "csv", func(rs []runRecord) ([]byte, error) { return runsCSV(rs), nil })
}
func (a *App) ExportRunsJSON(ids []string) (string, error) {
	return a.exportRuns(ids, "json", func(rs []runRecord) ([]byte, error) { return json.MarshalIndent(rs, "", "  ") })
}
func (a *App) ExportRunsReport(ids []string) (string, error) {
	return a.exportRuns(ids, "html", func(rs []runRecord) ([]byte, error) {
		return runsReport(rs, reportMeta{GeneratedAt: time.Now(), OS: runtime.GOOS + "/" + runtime.GOARCH,
			AppVersion: AppVersion, CrocVersion: crocModuleVersion()}), nil
	})
}

// OpenExportFolder opens the folder exports are written to.
func (a *App) OpenExportFolder() error {
	dir, err := a.exportDir()
	if err != nil {
		return err
	}
	return openDir(dir)
}

// OpenFolder opens an existing folder (the download folder after a receive)
// in the system file manager.
func (a *App) OpenFolder(path string) error {
	st, err := os.Stat(path)
	if err != nil {
		return err
	}
	if !st.IsDir() {
		return fmt.Errorf("%s is not a folder", path)
	}
	return openDir(path)
}

func openDir(dir string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("explorer", dir).Start()
	case "darwin":
		return exec.Command("open", dir).Start()
	default:
		return exec.Command("xdg-open", dir).Start()
	}
}

// exportRuns writes the chosen runs (all when ids is empty) in the given format.
func (a *App) exportRuns(ids []string, ext string, render func([]runRecord) ([]byte, error)) (string, error) {
	var runs []runRecord
	if len(ids) == 0 {
		for _, s := range a.tm.runs.List() {
			if r, ok := a.tm.runs.Get(s.ID); ok {
				runs = append(runs, r)
			}
		}
	} else {
		for _, id := range ids {
			if r, ok := a.tm.runs.Get(id); ok {
				runs = append(runs, r)
			}
		}
	}
	if len(runs) == 0 {
		return "", fmt.Errorf("no saved runs to export")
	}
	sort.SliceStable(runs, func(i, j int) bool { return runs[i].StartedAt.Before(runs[j].StartedAt) })
	b, err := render(runs)
	if err != nil {
		return "", err
	}
	dir, err := a.exportDir()
	if err != nil {
		return "", err
	}
	stem := "croc-runs-" + time.Now().Format("20060102-150405")
	path := filepath.Join(dir, stem+"."+ext)
	for n := 2; ; n++ { // two exports in one second must not overwrite each other
		if _, err := os.Stat(path); err != nil {
			break
		}
		path = filepath.Join(dir, fmt.Sprintf("%s-%d.%s", stem, n, ext))
	}
	return path, os.WriteFile(path, b, 0o644)
}

// ---- speedup against the "croc gốc" runs of the same file ----

// groupKey groups runs that may be compared: same file, size, bandwidth
// (rounded half up, like the screen) and side.
func groupKey(r runRecord) string {
	return fmt.Sprintf("%s|%d|%d|%s", r.FileName, r.SizeBytes, int64(math.Floor(r.RateLimitMbps+0.5)), r.Side)
}

// speedups maps run id → (mean duration of the croc-gốc runs of the same
// file and bandwidth) ÷ (the run's duration). Runs without such a baseline
// are absent.
func speedups(runs []runRecord) map[string]float64 {
	sum := map[string]float64{}
	n := map[string]int{}
	for _, r := range runs {
		if r.TechniqueName == "croc gốc" && r.DurationMs > 0 && r.Status == "completed" {
			sum[groupKey(r)] += float64(r.DurationMs)
			n[groupKey(r)]++
		}
	}
	out := map[string]float64{}
	for _, r := range runs {
		k := groupKey(r)
		if n[k] > 0 && r.DurationMs > 0 && r.Status == "completed" {
			out[r.ID] = sum[k] / float64(n[k]) / float64(r.DurationMs)
		}
	}
	return out
}

// ---- CSV ----

// csvSafe neutralises a cell a spreadsheet would run as a formula.
func csvSafe(s string) string {
	if s != "" && strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}

func onOff(b bool) string {
	if b {
		return "bật"
	}
	return "tắt"
}

func runsCSV(runs []runRecord) []byte {
	var buf bytes.Buffer
	buf.Write([]byte{0xEF, 0xBB, 0xBF}) // BOM: Excel reads the file as UTF-8
	w := csv.NewWriter(&buf)
	_ = w.Write([]string{"Thời gian", "Nguồn", "Bên", "File", "Kích thước (byte)", "Bộ kỹ thuật",
		"Nén thích ứng", "Kiểm tra entropy", "Nén thưa dần", "zstd mạnh", "Pipeline",
		"Băng thông giới hạn (Mbps)", "Thời gian (s)", "Tốc độ (MB/s)", "Byte gốc", "Byte truyền",
		"Tiết kiệm (%)", "Nhanh hơn croc gốc (×)", "Hash khớp", "Trạng thái", "Ghi chú"})
	sp := speedups(runs)
	for _, r := range runs {
		x := ""
		if v, ok := sp[r.ID]; ok {
			x = fmt.Sprintf("%.2f", v)
		}
		hash := ""
		if r.HashOK != nil {
			hash = map[bool]string{true: "có", false: "KHÔNG"}[*r.HashOK]
		}
		_ = w.Write([]string{r.StartedAt.Local().Format("2006-01-02 15:04:05"), csvSafe(r.Source), r.Side,
			csvSafe(r.FileName), fmt.Sprint(r.SizeBytes), csvSafe(r.TechniqueName),
			onOff(r.Technique.Adaptive), onOff(r.Technique.EntropySkip), onOff(r.Technique.Backoff),
			onOff(r.Technique.ZstdBest), onOff(r.Technique.Pipeline),
			fmt.Sprintf("%.0f", r.RateLimitMbps), fmt.Sprintf("%.2f", float64(r.DurationMs)/1000),
			fmt.Sprintf("%.2f", r.MBps), fmt.Sprint(r.RawBytes), fmt.Sprint(r.WireBytes),
			fmt.Sprintf("%.1f", r.SavedPct), x, hash, r.Status, csvSafe(r.Note)})
	}
	w.Flush()
	return buf.Bytes()
}

// ---- HTML report ----

type reportMeta struct {
	GeneratedAt time.Time
	OS          string
	AppVersion  string
	CrocVersion string
}

var palette = []string{"#00b8d4", "#7c4dff", "#ff9100", "#00c853", "#ff4081", "#2979ff", "#ffd600", "#8d6e63"}

func esc(s string) string { return html.EscapeString(s) }

func vi2(v float64) string { return strings.Replace(fmt.Sprintf("%.2f", v), ".", ",", 1) }

func runLabel(r runRecord) string { return r.TechniqueName }

// barChart draws grouped bars: one group per file, one bar per run.
func barChart(title, unit string, runs []runRecord, val func(runRecord) float64) string {
	const w, h, padL, padB, padT = 640, 240, 52, 44, 18
	maxV := 0.0
	for _, r := range runs {
		maxV = max(maxV, val(r))
	}
	if maxV <= 0 {
		maxV = 1
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, `<figure><svg viewBox="0 0 %d %d" role="img" aria-label="%s">`, w, h, esc(title))
	fmt.Fprintf(&sb, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#999"/>`, padL, h-padB, w-8, h-padB)
	bw := float64(w-padL-16) / float64(len(runs))
	for i, r := range runs {
		v := val(r)
		bh := v / maxV * float64(h-padB-padT)
		x := float64(padL) + float64(i)*bw
		fmt.Fprintf(&sb, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="%s"><title>%s</title></rect>`,
			x+bw*0.15, float64(h-padB)-bh, bw*0.7, bh, palette[i%len(palette)], esc(runLabel(r)+": "+vi2(v)+" "+unit))
		fmt.Fprintf(&sb, `<text x="%.1f" y="%.1f" font-size="9" text-anchor="middle">%s</text>`, x+bw/2, float64(h-padB)-bh-3, vi2(v))
		fmt.Fprintf(&sb, `<text x="%.1f" y="%d" font-size="8" text-anchor="middle">%s</text>`, x+bw/2, h-padB+13, esc(truncate(runLabel(r), 14)))
		fmt.Fprintf(&sb, `<text x="%.1f" y="%d" font-size="8" text-anchor="middle" fill="#666">%s</text>`, x+bw/2, h-padB+25, esc(truncate(r.FileName, 16)))
	}
	fmt.Fprintf(&sb, `<text x="4" y="12" font-size="10" fill="#444">%s (%s)</text></svg><figcaption>%s</figcaption></figure>`, esc(title), esc(unit), esc(title))
	return sb.String()
}

func truncate(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

// speedChart overlays the speed-over-time lines of up to 8 runs.
func speedChart(runs []runRecord) string {
	const w, h, padL, padB, padT = 640, 240, 52, 30, 18
	var maxT, maxV float64
	n := 0
	for _, r := range runs {
		for _, p := range r.Series {
			maxT, maxV = max(maxT, float64(p.T)), max(maxV, p.Eff/1e6)
		}
		if len(r.Series) > 1 {
			n++
		}
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, `<figure><svg viewBox="0 0 %d %d" role="img" aria-label="Tốc độ theo thời gian">`, w, h)
	fmt.Fprintf(&sb, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#999"/>`, padL, h-padB, w-8, h-padB)
	if n == 0 || maxT <= 0 || maxV <= 0 {
		fmt.Fprintf(&sb, `<text x="%d" y="%d" font-size="11" fill="#666">Các lần chạy được chọn chưa có đường cong tốc độ (ví dụ lần so sánh trong app).</text>`, padL+8, h/2)
	}
	k := 0
	var legend strings.Builder
	for _, r := range runs {
		if len(r.Series) < 2 || maxT <= 0 || maxV <= 0 || k >= 8 {
			continue
		}
		var pts []string
		for _, p := range r.Series {
			pts = append(pts, fmt.Sprintf("%.1f,%.1f", float64(padL)+float64(p.T)/maxT*float64(w-padL-12),
				float64(h-padB)-p.Eff/1e6/maxV*float64(h-padB-padT)))
		}
		fmt.Fprintf(&sb, `<polyline fill="none" stroke="%s" stroke-width="1.8" points="%s"/>`, palette[k%len(palette)], strings.Join(pts, " "))
		fmt.Fprintf(&legend, `<span><i style="background:%s"></i>%s · %s</span>`, palette[k%len(palette)], esc(runLabel(r)), esc(truncate(r.FileName, 22)))
		k++
	}
	fmt.Fprintf(&sb, `<text x="4" y="12" font-size="10" fill="#444">Tốc độ hiệu dụng theo thời gian (MB/s, tối đa %s)</text>`, vi2(maxV))
	fmt.Fprintf(&sb, `<text x="%d" y="%d" font-size="9" fill="#666">0</text><text x="%d" y="%d" font-size="9" text-anchor="end" fill="#666">%s s</text>`,
		padL, h-padB+13, w-10, h-padB+13, vi2(maxT/1000))
	fmt.Fprintf(&sb, `</svg><figcaption class="legend">%s</figcaption></figure>`, legend.String())
	return sb.String()
}

// mixChart draws the codec mix of each run as a stacked 100% bar.
func mixChart(runs []runRecord) string {
	const w, rowH, padL = 640, 22, 190
	h := 28 + rowH*len(runs)
	var sb strings.Builder
	fmt.Fprintf(&sb, `<figure><svg viewBox="0 0 %d %d" role="img" aria-label="Tỉ lệ codec">`, w, h)
	codecColor := map[string]string{"stored": "#9e9e9e", "s2": "#26a69a", "huffman": "#ffb300", "zstd": "#1e88e5", "zstd-best": "#8e24aa", "legacy": "#a1887f", "none": "#bdbdbd"}
	for i, r := range runs {
		y := 20 + i*rowH
		fmt.Fprintf(&sb, `<text x="4" y="%d" font-size="9">%s</text>`, y+11, esc(truncate(runLabel(r)+" · "+r.FileName, 36)))
		var total int64
		keys := make([]string, 0, len(r.CodecMix))
		for k, v := range r.CodecMix {
			total += v
			keys = append(keys, k)
		}
		sort.Strings(keys)
		if total <= 0 {
			fmt.Fprintf(&sb, `<text x="%d" y="%d" font-size="9" fill="#888">không có dữ liệu codec</text>`, padL, y+11)
			continue
		}
		x := float64(padL)
		for _, k := range keys {
			wd := float64(r.CodecMix[k]) / float64(total) * float64(w-padL-8)
			c := codecColor[k]
			if c == "" {
				c = "#795548"
			}
			fmt.Fprintf(&sb, `<rect x="%.1f" y="%d" width="%.1f" height="14" fill="%s"><title>%s %s%%</title></rect>`, x, y, wd, c, esc(k), vi2(float64(r.CodecMix[k])/float64(total)*100))
			x += wd
		}
	}
	fmt.Fprintf(&sb, `<text x="4" y="12" font-size="10" fill="#444">Tỉ lệ codec theo byte của file</text></svg><figcaption class="legend">`)
	for _, k := range []string{"stored", "s2", "huffman", "zstd", "zstd-best", "legacy"} {
		fmt.Fprintf(&sb, `<span><i style="background:%s"></i>%s</span>`, codecColor[k], k)
	}
	sb.WriteString(`</figcaption></figure>`)
	return sb.String()
}

func runsReport(runs []runRecord, m reportMeta) []byte {
	sp := speedups(runs)
	var tot, wire, raw int64
	for _, r := range runs {
		tot += r.SizeBytes
		wire += r.WireBytes
		raw += r.RawBytes
	}
	var sb strings.Builder
	sb.WriteString(`<!doctype html><html lang="vi"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">`)
	sb.WriteString(`<title>Báo cáo benchmark croc-desktop</title><style>
body{font:14px/1.5 "Segoe UI",Arial,sans-serif;color:#1a1a1a;max-width:900px;margin:24px auto;padding:0 16px}
h1{font-size:22px;margin:0 0 4px}h2{font-size:16px;margin:28px 0 8px;border-bottom:1px solid #ccc;padding-bottom:4px}
table{border-collapse:collapse;width:100%;font-size:12px}th,td{border:1px solid #ccc;padding:4px 6px;text-align:right}
th:first-child,td:first-child,td.l,th.l{text-align:left}th{background:#f1f5f9}
figure{margin:10px 0;break-inside:avoid}svg{width:100%;height:auto;background:#fff}figcaption{font-size:11px;color:#555}
.legend span{margin-right:12px;white-space:nowrap}.legend i{display:inline-block;width:10px;height:10px;margin-right:4px;border-radius:2px}
.meta{color:#555;font-size:12px}.note{background:#f8fafc;border-left:3px solid #00b8d4;padding:8px 12px;font-size:12px}
@media print{body{margin:0;max-width:none}h2{break-after:avoid}}
</style></head><body>`)
	fmt.Fprintf(&sb, `<h1>Báo cáo benchmark croc-desktop</h1><p class="meta">Tạo lúc %s · hệ điều hành %s · app %s · croc %s · %d lần chạy</p>`,
		m.GeneratedAt.Format("02/01/2006 15:04"), esc(m.OS), esc(m.AppVersion), esc(m.CrocVersion), len(runs))
	fmt.Fprintf(&sb, `<p>Tổng dữ liệu các lần chạy: %s MB · byte thực truyền %s MB.</p>`, vi2(float64(tot)/1e6), vi2(float64(wire)/1e6))
	sb.WriteString(`<h2>1. Bảng các lần chạy</h2><table><tr><th class="l">Thời gian</th><th class="l">Nguồn</th><th class="l">File</th><th class="l">Bộ kỹ thuật</th><th>BW (Mbps)</th><th>Thời gian (s)</th><th>MB/s</th><th>Byte truyền (MB)</th><th>Tiết kiệm</th><th>Nhanh hơn croc gốc</th><th>Hash</th></tr>`)
	for _, r := range runs {
		x := "—"
		if v, ok := sp[r.ID]; ok {
			x = vi2(v) + "×"
		}
		h := "—"
		if r.HashOK != nil {
			h = map[bool]string{true: "✓", false: "✗"}[*r.HashOK]
		}
		bw := "không giới hạn"
		if r.RateLimitMbps > 0 {
			bw = fmt.Sprintf("%.0f", r.RateLimitMbps)
		}
		fmt.Fprintf(&sb, `<tr><td class="l">%s</td><td class="l">%s</td><td class="l">%s</td><td class="l">%s</td><td>%s</td><td>%s</td><td>%s</td><td>%s</td><td>%s%%</td><td>%s</td><td>%s</td></tr>`,
			r.StartedAt.Local().Format("02/01 15:04"), esc(r.Source), esc(r.FileName), esc(r.TechniqueName), bw,
			vi2(float64(r.DurationMs)/1000), vi2(r.MBps), vi2(float64(r.WireBytes)/1e6), vi2(r.SavedPct), x, h)
		if r.Note != "" {
			fmt.Fprintf(&sb, `<tr><td class="l" colspan="11"><em>Ghi chú:</em> %s</td></tr>`, esc(r.Note))
		}
	}
	sb.WriteString(`</table><h2>2. Biểu đồ</h2>`)
	sb.WriteString(barChart("Thời gian gửi", "giây", runs, func(r runRecord) float64 { return float64(r.DurationMs) / 1000 }))
	sb.WriteString(barChart("Byte thực truyền", "MB", runs, func(r runRecord) float64 { return float64(r.WireBytes) / 1e6 }))
	sb.WriteString(speedChart(runs))
	sb.WriteString(mixChart(runs))
	sb.WriteString(`<h2>3. Phương pháp đo</h2><div class="note"><p><strong>Cách đo.</strong> Thời gian tính từ lúc dữ liệu bắt đầu chạy đến lúc kết thúc (gồm bước kiểm tra hash). Byte truyền là tổng byte đã mã hóa của các chunk dữ liệu, chưa tính các tin nhắn điều khiển. "Nhanh hơn croc gốc" là thời gian trung bình của các lần chạy "croc gốc" cùng file và cùng băng thông chia cho thời gian của lần chạy đó.</p><p><strong>Lưu ý.</strong> Mỗi lần đo có nhiễu khoảng ±5–10%, nên cần nhiều lần chạy cho mỗi bộ kỹ thuật trước khi kết luận. Lần "so sánh" chạy trong tiến trình của app qua đường truyền giả lập giới hạn băng thông; byte truyền của lần này đếm cả hai chiều. Chỉ các lần chạy có cùng file, kích thước và băng thông mới được so sánh với nhau.</p></div></body></html>`)
	return []byte(sb.String())
}
