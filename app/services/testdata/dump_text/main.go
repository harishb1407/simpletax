//go:build ignore

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/ledongthuc/pdf"
)

func main() {
	path := filepath.Join("app", "services", "testdata", "2025 W2.pdf")
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	f, err := os.Open(path)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	reader, err := pdf.NewReader(f, info.Size())
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	amountLike := regexpAmount{}
	for p := 1; p <= reader.NumPage(); p++ {
		page := reader.Page(p)
		if page.V.IsNull() {
			continue
		}
		byRow, err := page.GetTextByRow()
		if err != nil {
			fmt.Fprintf(os.Stderr, "page %d GetTextByRow: %v\n", p, err)
			continue
		}
		type row struct {
			y   float64
			txt string
			x   float64
		}
		var rows []row
		for _, r := range byRow {
			for _, t := range r.Content {
				rows = append(rows, row{float64(r.Position), strings.TrimSpace(t.S), t.X})
			}
		}
		sort.Slice(rows, func(i, j int) bool {
			if abs(rows[i].y-rows[j].y) > 1 {
				return rows[i].y > rows[j].y
			}
			return rows[i].x < rows[j].x
		})
		fmt.Printf("=== page %d (%d spans) ===\n", p, len(rows))
		for _, r := range rows {
			if r.txt == "" {
				continue
			}
			flag := ""
			if amountLike.Match(r.txt) {
				flag = " $"
			}
			fmt.Printf("p%d x=%.1f y=%.1f %q%s\n", p, r.x, r.y, r.txt, flag)
		}
	}
}

type regexpAmount struct{}

func (regexpAmount) Match(s string) bool {
	if strings.Count(s, ".") != 1 {
		return false
	}
	parts := strings.Split(s, ".")
	if len(parts[1]) != 2 {
		return false
	}
	for _, c := range strings.ReplaceAll(parts[0], ",", "") {
		if c < '0' || c > '9' {
			return false
		}
	}
	for _, c := range parts[1] {
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func abs(x float64) float64 {
	if x < 0 {
		return -x
	}
	return x
}