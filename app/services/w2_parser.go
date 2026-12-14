package services

import (
	"context"
	"errors"
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"

	"github.com/ledongthuc/pdf"
	"github.com/pdfcpu/pdfcpu/pkg/api"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
)

var (
	copyPreference = []string{"CopyB[0]", "Copy1[0]", "Copy2[0]", "CopyC[0]"}

	acroSuffixBox = map[string]func(*W2, float64){
		"_09": func(w *W2, v float64) { w.Box1 = v },
		"_10": func(w *W2, v float64) { w.Box2 = v },
		"_11": func(w *W2, v float64) { w.Box3 = v },
		"_12": func(w *W2, v float64) { w.Box4 = v },
		"_13": func(w *W2, v float64) { w.Box5 = v },
		"_14": func(w *W2, v float64) { w.Box6 = v },
		"_15": func(w *W2, v float64) { w.Box7 = v },
		"_16": func(w *W2, v float64) { w.Box8 = v },
		"_18": func(w *W2, v float64) { w.Box10 = v },
		"_19": func(w *W2, v float64) { w.Box11 = v },
		"_36": func(w *W2, v float64) { ensureState(w).StateWages = v },
		"_37": func(w *W2, v float64) { ensureState(w).StateWages = v },
		"_38": func(w *W2, v float64) { ensureState(w).StateIncomeTax = v },
		"_39": func(w *W2, v float64) { ensureState(w).StateIncomeTax = v },
		"_40": func(w *W2, v float64) { ensureState(w).LocalWages = v },
		"_41": func(w *W2, v float64) { ensureState(w).LocalWages = v },
		"_42": func(w *W2, v float64) { ensureState(w).LocalIncomeTax = v },
		"_43": func(w *W2, v float64) { ensureState(w).LocalIncomeTax = v },
	}

	acroColRightAmount = regexp.MustCompile(`Col_Right\[0\]\.f\d+(_\d{2})\[0\]$`)
	acroBox17Field     = regexp.MustCompile(`Box17_ReadOrder\[0\]\.f\d+_38\[0\]$`)
	acroBox16Field     = regexp.MustCompile(`Box16_ReadOrder\[0\]\.f\d+_36\[0\]$`)
	acroBox15State     = regexp.MustCompile(`Box15_ReadOrder\[0\]\.f\d+_32\[0\]$`)
	acroBox15EIN       = regexp.MustCompile(`Boxes15_ReadOrder\[0\]\.Box15_ReadOrder\[0\]\.f\d+_32\[0\]$`)
	acroBox15ID        = regexp.MustCompile(`Box15_ReadOrder\[0\]\.f\d+_33\[0\]$`)

	statePattern = regexp.MustCompile(`\b([A-Z]{2})\b`)
)

var textLabelPatterns = []struct {
	set func(*W2, float64)
	re  *regexp.Regexp
}{
	{func(w *W2, v float64) { w.Box1 = v }, regexp.MustCompile(`(?i)wages,?\s*tips,?\s*other\s+comp`)},
	{func(w *W2, v float64) { w.Box2 = v }, regexp.MustCompile(`(?i)federal\s+income\s+tax\s+withheld`)},
	{func(w *W2, v float64) { w.Box3 = v }, regexp.MustCompile(`(?i)social\s+security\s+wages`)},
	{func(w *W2, v float64) { w.Box4 = v }, regexp.MustCompile(`(?i)social\s+security\s+tax\s+withheld`)},
	{func(w *W2, v float64) { w.Box5 = v }, regexp.MustCompile(`(?i)medicare\s+wages`)},
	{func(w *W2, v float64) { w.Box6 = v }, regexp.MustCompile(`(?i)medicare\s+tax\s+withheld`)},
	{func(w *W2, v float64) {
		if len(w.States) == 0 {
			w.States = append(w.States, StateLine{})
		}
		w.States[0].StateIncomeTax = v
	}, regexp.MustCompile(`(?i)state\s+income\s+tax`)},
}

func ensureState(w *W2) *StateLine {
	if len(w.States) == 0 {
		w.States = append(w.States, StateLine{})
	}
	return &w.States[0]
}

func validateMinimalW2(w W2) error {
	if w.Box1 == 0 && w.Box2 == 0 {
		return errors.New("could not find Box 1 (wages) or Box 2 (federal income tax withheld) in W-2 PDF")
	}
	return nil
}

// ParseW2PDF reads a W-2 PDF from disk and extracts box values.
func ParseW2PDF(path string) (W2, error) {
	if w, err := parseW2AcroForm(path); err == nil {
		return w, nil
	}

	readPath, cleanup, _ := preparePDFForTextExtract(path)
	defer cleanup()

	if runs, err := extractTextRuns(readPath); err == nil && len(runs) > 0 {
		if w, err := parseW2FromADP(runs); err == nil {
			return w, nil
		}
		if w, err := parseW2FromLayout(runs); err == nil {
			return w, nil
		}
	}

	text, err := extractPDFText(readPath)
	if err != nil {
		return W2{}, fmt.Errorf("could not read PDF text (scanned/image PDFs are not supported): %w", err)
	}
	if strings.TrimSpace(text) == "" {
		return W2{}, errors.New("could not read PDF text (scanned/image PDFs are not supported)")
	}

	w, err := parseW2FromText(text)
	if err != nil {
		return W2{}, err
	}
	return w, nil
}

func parseW2AcroForm(path string) (W2, error) {
	f, err := os.Open(path)
	if err != nil {
		return W2{}, err
	}
	defer f.Close()

	fields, err := api.FormFields(context.Background(), f, model.NewDefaultConfiguration())
	if err != nil || len(fields) == 0 {
		return W2{}, errors.New("no acroform fields")
	}

	var w W2
	bySuffix := map[string][]fieldValue{}
	var stateVals []fieldValue

	for _, field := range fields {
		name := field.Name
		val := strings.TrimSpace(field.V)
		if val == "" {
			continue
		}
		if m := acroColRightAmount.FindStringSubmatch(name); m != nil {
			bySuffix[m[1]] = append(bySuffix[m[1]], fieldValue{name, val})
			continue
		}
		if acroBox17Field.MatchString(name) {
			bySuffix["_38"] = append(bySuffix["_38"], fieldValue{name, val})
			continue
		}
		if acroBox16Field.MatchString(name) {
			bySuffix["_36"] = append(bySuffix["_36"], fieldValue{name, val})
			continue
		}
		if acroBox15State.MatchString(name) || acroBox15EIN.MatchString(name) {
			stateVals = append(stateVals, fieldValue{name, val})
		}
		if acroBox15ID.MatchString(name) {
			if len(w.States) == 0 {
				w.States = append(w.States, StateLine{EmployerStateID: val})
			} else {
				w.States[0].EmployerStateID = val
			}
		}
	}

	for suffix, fn := range acroSuffixBox {
		if amts, ok := bySuffix[suffix]; ok {
			if v, err := pickAmount(amts); err == nil {
				fn(&w, v)
			}
		}
	}

	if len(stateVals) > 0 {
		st := pickStateField(stateVals)
		if len(w.States) == 0 {
			w.States = append(w.States, StateLine{State: st})
		} else {
			w.States[0].State = st
		}
	}

	if err := validateMinimalW2(w); err != nil {
		return W2{}, err
	}
	return w, nil
}

type fieldValue struct {
	name  string
	value string
}

func pickAmount(candidates []fieldValue) (float64, error) {
	if len(candidates) == 0 {
		return 0, errors.New("missing amount")
	}
	sortByCopyPreference(candidates)
	for _, c := range candidates {
		if amt, err := parseAmount(c.value); err == nil {
			return amt, nil
		}
	}
	return 0, fmt.Errorf("invalid amount in form field %q", candidates[0].value)
}

func pickStateField(candidates []fieldValue) string {
	sortByCopyPreference(candidates)
	for _, c := range candidates {
		s := strings.TrimSpace(strings.ToUpper(c.value))
		if statePattern.MatchString(s) {
			return statePattern.FindString(s)
		}
		if len(s) == 2 {
			return s
		}
	}
	return strings.TrimSpace(strings.ToUpper(candidates[0].value))
}

func sortByCopyPreference(candidates []fieldValue) {
	pref := func(name string) int {
		for i, p := range copyPreference {
			if strings.Contains(name, p) {
				return i
			}
		}
		return len(copyPreference)
	}
	for i := 0; i < len(candidates); i++ {
		for j := i + 1; j < len(candidates); j++ {
			if pref(candidates[j].name) < pref(candidates[i].name) {
				candidates[i], candidates[j] = candidates[j], candidates[i]
			}
		}
	}
}

func parseW2FromText(text string) (W2, error) {
	flat := strings.Join(strings.Fields(text), " ")
	var w W2

	for _, lp := range textLabelPatterns {
		if amt, ok := amountAfterLabel(flat, lp.re); ok {
			lp.set(&w, amt)
		}
	}

	return w, validateMinimalW2(w)
}

func amountAfterLabel(text string, label *regexp.Regexp) (float64, bool) {
	return centsAfterLabelInRun(text, label)
}

func parseAmount(raw string) (float64, error) {
	s := strings.TrimSpace(raw)
	s = strings.ReplaceAll(s, "$", "")
	s = strings.ReplaceAll(s, ",", "")
	if s == "" {
		return 0, errors.New("empty amount")
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, err
	}
	return v, nil
}

func extractPDFText(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return "", err
	}

	reader, err := pdf.NewReader(f, info.Size())
	if err != nil {
		return "", err
	}

	var b strings.Builder
	for i := 1; i <= reader.NumPage(); i++ {
		page := reader.Page(i)
		if page.V.IsNull() {
			continue
		}
		text, err := page.GetPlainText(nil)
		if err != nil {
			continue
		}
		b.WriteString(text)
		b.WriteByte('\n')
	}
	return b.String(), nil
}