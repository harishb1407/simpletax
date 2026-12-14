package services

import (
	"errors"
	"math"
	"os"
	"regexp"
	"strings"

	"github.com/ledongthuc/pdf"
)

type textRun struct {
	page int
	x    float64
	y    float64
	w    float64
	text string
}

type layoutLabel struct {
	name string
	re   *regexp.Regexp
	set  func(*W2, float64)
}

var layoutLabels = []layoutLabel{
	{"1", regexp.MustCompile(`(?i)wages,?\s*tips,?\s*other`), func(w *W2, v float64) { w.Box1 = v }},
	{"2", regexp.MustCompile(`(?i)federal\s+income\s+tax\s+withheld`), func(w *W2, v float64) { w.Box2 = v }},
	{"3", regexp.MustCompile(`(?i)social\s+security\s+wages`), func(w *W2, v float64) { w.Box3 = v }},
	{"4", regexp.MustCompile(`(?i)social\s+security\s+tax\s+withheld`), func(w *W2, v float64) { w.Box4 = v }},
	{"5", regexp.MustCompile(`(?i)medicare\s+wages`), func(w *W2, v float64) { w.Box5 = v }},
	{"6", regexp.MustCompile(`(?i)medicare\s+tax\s+withheld`), func(w *W2, v float64) { w.Box6 = v }},
	{"17", regexp.MustCompile(`(?i)state\s+income\s+tax`), func(w *W2, v float64) {
		if len(w.States) == 0 {
			w.States = append(w.States, StateLine{})
		}
		w.States[0].StateIncomeTax = v
	}},
}

var (
	centsAmountRE      = regexp.MustCompile(`\$?\s*((?:\d{1,3},)*\d+\.\d{2})`)
	stopAfterNextLabel = regexp.MustCompile(`(?i)(social\s+security|medicare|state\s+income|federal\s+income|wages,?\s*tips)`)
)

var errNoLayoutLabels = errors.New("no layout labels")

func extractTextRuns(path string) ([]textRun, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return nil, err
	}

	reader, err := pdf.NewReader(f, info.Size())
	if err != nil {
		return nil, err
	}

	var runs []textRun
	for p := 1; p <= reader.NumPage(); p++ {
		page := reader.Page(p)
		if page.V.IsNull() {
			continue
		}
		rows, err := page.GetTextByRow()
		if err != nil {
			continue
		}
		for _, row := range rows {
			if len(row.Content) == 0 {
				continue
			}
			var b strings.Builder
			minX := row.Content[0].X
			maxX := row.Content[0].X
			for _, t := range row.Content {
				b.WriteString(t.S)
				if t.X < minX {
					minX = t.X
				}
				if t.X > maxX {
					maxX = t.X
				}
			}
			txt := strings.TrimSpace(b.String())
			if txt == "" {
				continue
			}
			runs = append(runs, textRun{
				page: p,
				x:    minX,
				y:    float64(row.Position),
				w:    maxX - minX,
				text: txt,
			})
		}
	}
	return runs, nil
}

func parseW2FromLayout(runs []textRun) (W2, error) {
	type hit struct {
		label layoutLabel
		run   textRun
	}
	var hits []hit

	for _, run := range runs {
		for _, lab := range layoutLabels {
			if lab.re.MatchString(run.text) {
				hits = append(hits, hit{lab, run})
			}
		}
	}
	if len(hits) == 0 {
		return W2{}, errNoLayoutLabels
	}

	candidates := map[string][]float64{}
	for _, h := range hits {
		if amt, ok := centsAfterLabelInRun(h.run.text, h.label.re); ok {
			candidates[h.label.name] = append(candidates[h.label.name], amt)
		}
		if amt, ok := amountBelowLabel(h.run, runs); ok {
			candidates[h.label.name] = append(candidates[h.label.name], amt)
		}
	}

	var w W2
	for _, lab := range layoutLabels {
		vals := candidates[lab.name]
		if len(vals) == 0 {
			continue
		}
		lab.set(&w, majorityAmount(vals))
	}
	return w, validateMinimalW2(w)
}

func amountBelowLabel(labelRun textRun, runs []textRun) (float64, bool) {
	const yWindow = 45.0
	const xPad = 40.0
	labelLeft := labelRun.x - xPad
	labelRight := labelRun.x + math.Max(labelRun.w, 80) + xPad

	var amounts []float64
	for _, run := range runs {
		if run.page != labelRun.page {
			continue
		}
		if run.y >= labelRun.y || run.y < labelRun.y-yWindow {
			continue
		}
		runRight := run.x + math.Max(run.w, 10)
		if runRight < labelLeft || run.x > labelRight {
			continue
		}
		for _, m := range centsAmountRE.FindAllStringSubmatch(run.text, -1) {
			if amt, err := parseAmount(m[1]); err == nil {
				amounts = append(amounts, amt)
			}
		}
	}
	if len(amounts) == 0 {
		return 0, false
	}
	return majorityAmount(amounts), true
}

func centsAfterLabelInRun(runText string, label *regexp.Regexp) (float64, bool) {
	flat := strings.Join(strings.Fields(runText), " ")
	loc := label.FindStringIndex(flat)
	if loc == nil {
		return 0, false
	}
	rest := flat[loc[1]:]
	if cut := stopAfterNextLabel.FindStringIndex(rest); cut != nil {
		rest = rest[:cut[0]]
	}
	if len(rest) > 120 {
		rest = rest[:120]
	}
	m := centsAmountRE.FindStringSubmatch(rest)
	if m == nil {
		return 0, false
	}
	amt, err := parseAmount(m[1])
	if err != nil {
		return 0, false
	}
	return amt, true
}

func amountsFromRun(text string) []float64 {
	var out []float64
	for _, m := range centsAmountRE.FindAllStringSubmatch(text, -1) {
		amt, err := parseAmount(m[1])
		if err != nil {
			continue
		}
		out = append(out, amt)
	}
	return out
}

func majorityAmount(vals []float64) float64 {
	if len(vals) == 0 {
		return 0
	}
	counts := map[float64]int{}
	for _, v := range vals {
		r := roundMoney(v)
		counts[r]++
	}
	var best float64
	var bestN int
	for v, n := range counts {
		if n > bestN || (n == bestN && v > best) {
			best = v
			bestN = n
		}
	}
	return best
}