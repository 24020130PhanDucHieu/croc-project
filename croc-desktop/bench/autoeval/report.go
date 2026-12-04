package autoeval

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
)

func readRows(r io.Reader, minCols int) ([][]string, error) {
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	rows, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	rows = rows[1:] // header
	for i, row := range rows {
		if len(row) < minCols {
			return nil, fmt.Errorf("row %d has %d columns, want %d", i+2, len(row), minCols)
		}
	}
	return rows, nil
}

// ReadRuns parses the runs CSV written by TestAutoEval. A malformed number is
// an error rather than a silent zero, which would read as a very fast run.
func ReadRuns(r io.Reader) ([]Run, error) {
	rows, err := readRows(r, 7)
	if err != nil {
		return nil, err
	}
	var out []Run
	for i, row := range rows {
		rate, e1 := strconv.ParseFloat(row[1], 64)
		rep, e2 := strconv.Atoi(row[3])
		secs, e3 := strconv.ParseFloat(row[4], 64)
		wire, e4 := strconv.ParseInt(row[5], 10, 64)
		ok, e5 := strconv.ParseBool(row[6])
		for _, e := range []error{e1, e2, e3, e4, e5} {
			if e != nil {
				return nil, fmt.Errorf("row %d: %w", i+2, e)
			}
		}
		out = append(out, Run{File: row[0], RateMbps: rate, Preset: row[2], Rep: rep, Seconds: secs, WireBytes: wire, OK: ok})
	}
	return out, nil
}

// ReadChoices parses the choices CSV written by TestAutoEval.
func ReadChoices(r io.Reader) ([]Choice, error) {
	rows, err := readRows(r, 6)
	if err != nil {
		return nil, err
	}
	var out []Choice
	for i, row := range rows {
		rate, e1 := strconv.ParseFloat(row[1], 64)
		an, e2 := strconv.ParseFloat(row[4], 64)
		for _, e := range []error{e1, e2} {
			if e != nil {
				return nil, fmt.Errorf("row %d: %w", i+2, e)
			}
		}
		out = append(out, Choice{File: row[0], RateMbps: rate, Preset: row[2], Class: row[3], AnalyzeSecs: an, Reason: row[5]})
	}
	return out, nil
}

// Merge combines two evaluation parts. Where both measured the same file at the
// same rate, the later part replaces the earlier one entirely (a resumed run
// re-measures a cell from scratch), so repetitions are never mixed.
func Merge(runsA []Run, choicesA []Choice, runsB []Run, choicesB []Choice) ([]Run, []Choice) {
	redone := map[key]bool{}
	for _, c := range choicesB {
		redone[key{c.File, c.RateMbps}] = true
	}
	for _, r := range runsB {
		redone[key{r.File, r.RateMbps}] = true
	}
	var runs []Run
	for _, r := range runsA {
		if !redone[key{r.File, r.RateMbps}] {
			runs = append(runs, r)
		}
	}
	var choices []Choice
	for _, c := range choicesA {
		if !redone[key{c.File, c.RateMbps}] {
			choices = append(choices, c)
		}
	}
	return append(runs, runsB...), append(choices, choicesB...)
}

func verdict(c Cell) string {
	switch {
	case !c.Complete && c.AutoSecs == 0:
		return "thiếu dữ liệu"
	case c.Within && c.NotWorseThanOrig:
		return "đạt"
	case !c.NotWorseThanOrig:
		return "chậm hơn croc gốc"
	default:
		return "không phải tốt nhất"
	}
}

// Markdown renders the report as the tables of the evaluation document.
func Markdown(rep Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Trong %d ô (tệp × tốc độ), chế độ Tự động nằm trong %.0f%% của preset nhanh nhất ở %d/%d ô.\n\n",
		rep.Total, Tolerance*100, rep.Within, rep.Total)
	b.WriteString("| Tệp | Mbit/s | Loại | Tự động chọn | Tự động (s) | Nhanh nhất | (s) | croc gốc (s) | ×nhanh nhất | ×croc gốc | Nhiễu tối đa | Kết luận |\n")
	b.WriteString("|---|---:|---|---|---:|---|---:|---:|---:|---:|---:|---|\n")
	for _, c := range rep.Cells {
		var noise float64
		for _, s := range c.Spread {
			if s > noise {
				noise = s
			}
		}
		fmt.Fprintf(&b, "| %s | %g | %s | %s | %.2f | %s | %.2f | %.2f | %.2f | %.2f | %.0f%% | %s |\n",
			c.File, c.RateMbps, c.Class, c.Auto, c.AutoSecs, c.Best, c.BestSecs, c.Median[OrigPreset],
			c.VsBest, c.VsOrig, noise*100, verdict(c))
	}
	b.WriteString("\n### Vi phạm\n\n")
	if len(rep.Violations) == 0 {
		b.WriteString("Không có ô nào vi phạm.\n")
	}
	for _, c := range rep.Violations {
		fmt.Fprintf(&b, "- %s ở %g Mbit/s: %s; Tự động chọn %s (%.2f s), nhanh nhất là %s (%.2f s), croc gốc %.2f s. Lý do đã ghi: %s\n",
			c.File, c.RateMbps, verdict(c), c.Auto, c.AutoSecs, c.Best, c.BestSecs, c.Median[OrigPreset], c.Reason)
	}
	return b.String()
}
