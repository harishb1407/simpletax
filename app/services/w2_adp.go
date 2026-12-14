package services

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

var (
	adpBox12CodeRE = regexp.MustCompile(`^(DD|EE|FF|GG|HH|II|[A-Z])(\d{1,3}(?:,\d{3})*\.\d{2}|\d+\.\d{2})$`)
	adpBox14RE       = regexp.MustCompile(`^(\d{1,3}(?:,\d{3})*\.\d{2}|\d+\.\d{2})([A-Z][A-Za-z0-9/]+)$`)
	adpStateLineRE   = regexp.MustCompile(`([A-Z]{2})(\d+/\d{3})(\d{1,3}(?:,\d{3})*\.\d{2}|\d+\.\d{2})`)
	adpEINSSNRE      = regexp.MustCompile(`(\d{2}-\d{7})(XXX-XX-\d{4}|\d{3}-\d{2}-\d{4})`)
	adpBox17OnlyRE   = regexp.MustCompile(`^(\d{1,3}(?:,\d{3})*\.\d{2}|\d+\.\d{2}){1,4}$`)
)

var errNotADP = errors.New("not adp substitute w-2")

func compactRow(s string) string {
	return strings.ReplaceAll(strings.ReplaceAll(s, " ", ""), ",", "")
}

// parseW2FromADP reads ADP-style substitute W-2 earnings summary layout.
func parseW2FromADP(runs []textRun) (W2, error) {
	var w W2
	var foundReported bool

	for _, run := range runs {
		c := compactRow(run.text)
		lower := strings.ToLower(c)
		if idx := strings.Index(lower, "reportedw-2wages"); idx >= 0 {
			amts := extractCentsFromCompact(c[idx+len("ReportedW-2Wages"):])
			if len(amts) >= 4 {
				w.Box1 = amts[0]
				w.Box3 = amts[1]
				w.Box5 = amts[2]
				if len(w.States) == 0 {
					w.States = append(w.States, StateLine{})
				}
				w.States[0].StateWages = amts[3]
				foundReported = true
			}
		}
	}

	if !foundReported {
		return W2{}, errNotADP
	}

	for _, run := range runs {
		if amt, ok := federalWithheldAfterBox1(compactRow(run.text), w.Box1); ok {
			w.Box2 = amt
			break
		}
	}

	if w.Box3 > 0 {
		for _, run := range runs {
			amts := amountsFromRun(compactRow(run.text))
			for i := 0; i+1 < len(amts); i++ {
				if amountsEqual(amts[i], w.Box3) {
					w.Box4 = amts[i+1]
					break
				}
			}
		}
	}
	if w.Box5 > 0 {
		for _, run := range runs {
			amts := amountsFromRun(compactRow(run.text))
			for i := 0; i+1 < len(amts); i++ {
				if amountsEqual(amts[i], w.Box5) {
					w.Box6 = amts[i+1]
					break
				}
			}
		}
	}

	seen12 := map[string]bool{}
	for _, run := range runs {
		c := compactRow(run.text)
		if m := adpBox12CodeRE.FindStringSubmatch(c); m != nil {
			amt, err := parseAmount(m[2])
			if err != nil {
				continue
			}
			key := m[1] + "|" + m[2]
			if seen12[key] {
				continue
			}
			seen12[key] = true
			w.Box12 = append(w.Box12, CodedAmount{Code: m[1], Amount: amt})
		}
	}

	seen14 := map[string]bool{}
	for _, run := range runs {
		c := compactRow(run.text)
		if m := adpBox14RE.FindStringSubmatch(c); m != nil {
			amt, err := parseAmount(m[1])
			if err != nil {
				continue
			}
			key := m[1] + m[2]
			if seen14[key] {
				continue
			}
			seen14[key] = true
			w.Box14 = append(w.Box14, CodedAmount{Text: m[2], Amount: amt})
		}
	}

	for i, run := range runs {
		c := compactRow(run.text)
		if m := adpEINSSNRE.FindStringSubmatch(c); m != nil {
			w.EmployerEIN = m[1]
			w.EmployeeSSN = m[2]
		}
		if m := adpStateLineRE.FindStringSubmatch(c); m != nil {
			if len(w.States) > 0 && w.States[0].State != "" {
				// already captured state line
			} else {
				wages, _ := parseAmount(m[3])
				st := StateLine{State: m[1], EmployerStateID: m[2], StateWages: wages}
				if len(w.States) == 0 {
					w.States = append(w.States, st)
				} else {
					w.States[0] = st
				}
			}
			if len(w.States) > 0 && w.States[0].StateIncomeTax == 0 {
				rest := c[strings.Index(c, m[0])+len(m[0]):]
				if amt, ok := nextStateTaxAmount(rest); ok {
					w.States[0].StateIncomeTax = amt
				}
			}
			for j := i + 1; j < len(runs); j++ {
				n := compactRow(runs[j].text)
				if !adpBox17OnlyRE.MatchString(n) {
					continue
				}
				amts := amountsFromRun(n)
				if len(amts) > 0 {
					w.States[0].StateIncomeTax = amts[0]
					break
				}
			}
		}
	}

	return w, validateMinimalW2(w)
}

func extractCentsFromCompact(s string) []float64 {
	var out []float64
	for _, m := range centsAmountRE.FindAllStringSubmatch(s, -1) {
		if amt, err := parseAmount(m[1]); err == nil {
			out = append(out, amt)
		}
	}
	return out
}

func amountsEqual(a, b float64) bool {
	return roundMoney(a) == roundMoney(b)
}

func federalWithheldAfterBox1(compact string, box1 float64) (float64, bool) {
	lit := strings.ReplaceAll(fmt.Sprintf("%.2f", box1), ",", "")
	re := regexp.MustCompile(regexp.QuoteMeta(lit) + `(\d{1,3}(?:,\d{3})*\.\d{2}|\d+\.\d{2})`)
	for _, m := range re.FindAllStringSubmatch(compact, -1) {
		amt, err := parseAmount(m[1])
		if err != nil {
			continue
		}
		if amt >= 1000 && amt < 100000 {
			return amt, true
		}
	}
	return 0, false
}

func nextStateTaxAmount(rest string) (float64, bool) {
	for _, m := range centsAmountRE.FindAllStringSubmatch(rest, -1) {
		amt, err := parseAmount(m[1])
		if err != nil {
			continue
		}
		if amt >= 100 && amt <= 9999.99 {
			return amt, true
		}
	}
	return 0, false
}