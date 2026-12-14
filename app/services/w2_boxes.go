package services

import "strconv"

func boxLabel(box string) string {
	if lbl, ok := boxLabels[box]; ok {
		return lbl
	}
	return "Box " + box
}

var boxLabels = map[string]string{
	"a":   "Employee's social security number",
	"b":   "Employer identification number (EIN)",
	"1":   "Wages, tips, other compensation",
	"2":   "Federal income tax withheld",
	"3":   "Social security wages",
	"4":   "Social security tax withheld",
	"5":   "Medicare wages and tips",
	"6":   "Medicare tax withheld",
	"7":   "Social security tips",
	"8":   "Allocated tips",
	"10":  "Dependent care benefits",
	"11":  "Nonqualified plans",
	"12":  "Box 12",
	"14":  "Other",
	"15":  "State",
	"16":  "State wages, tips, etc.",
	"17":  "State income tax",
	"18":  "Local wages, tips, etc.",
	"19":  "Local income tax",
	"20":  "Locality name",
}

// Entries returns labeled W-2 box values for JSON responses.
func (w W2) Entries() []W2Entry {
	var out []W2Entry
	addAmt := func(box string, amt float64) {
		if box == "a" || box == "b" {
			return
		}
		out = append(out, W2Entry{Box: box, Label: boxLabel(box), Amount: amt})
	}

	if w.EmployeeSSN != "" {
		out = append(out, W2Entry{Box: "a", Label: boxLabel("a"), Text: w.EmployeeSSN})
	}
	if w.EmployerEIN != "" {
		out = append(out, W2Entry{Box: "b", Label: boxLabel("b"), Text: w.EmployerEIN})
	}

	addAmt("1", w.Box1)
	addAmt("2", w.Box2)
	addAmt("3", w.Box3)
	addAmt("4", w.Box4)
	addAmt("5", w.Box5)
	addAmt("6", w.Box6)
	addAmt("7", w.Box7)
	addAmt("8", w.Box8)
	addAmt("10", w.Box10)
	addAmt("11", w.Box11)

	for i, c := range w.Box12 {
		suffix := string(rune('a' + i))
		if i > 3 {
			suffix = strconv.Itoa(i + 1)
		}
		out = append(out, W2Entry{
			Box:    "12" + suffix,
			Label:  boxLabel("12"),
			Code:   c.Code,
			Amount: c.Amount,
		})
	}
	for i, c := range w.Box14 {
		suffix := string(rune('a' + i))
		if i > 3 {
			suffix = strconv.Itoa(i + 1)
		}
		out = append(out, W2Entry{
			Box:    "14" + suffix,
			Label:  boxLabel("14"),
			Text:   c.Text,
			Amount: c.Amount,
		})
	}

	for i, st := range w.States {
		prefix := ""
		if i > 0 {
			prefix = "(" + strconv.Itoa(i+1) + ") "
		}
		if st.State != "" || st.EmployerStateID != "" {
			out = append(out, W2Entry{
				Box:   "15",
				Label: prefix + boxLabel("15"),
				Text:  st.State,
				Code:  st.EmployerStateID,
			})
		}
		out = append(out, W2Entry{Box: "16", Label: prefix + boxLabel("16"), Amount: st.StateWages})
		out = append(out, W2Entry{Box: "17", Label: prefix + boxLabel("17"), Amount: st.StateIncomeTax})
		if st.LocalWages > 0 {
			out = append(out, W2Entry{Box: "18", Label: prefix + boxLabel("18"), Amount: st.LocalWages})
		}
		if st.LocalIncomeTax > 0 {
			out = append(out, W2Entry{Box: "19", Label: prefix + boxLabel("19"), Amount: st.LocalIncomeTax})
		}
		if st.Locality != "" {
			out = append(out, W2Entry{Box: "20", Label: prefix + boxLabel("20"), Text: st.Locality})
		}
	}
	return out
}