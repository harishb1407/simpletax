//go:build ignore

package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	out := filepath.Join("app", "services", "testdata", "adp_style_w2_sample.pdf")

	body := `BT /F1 9 Tf
72 700 Td (Reported W-2 Wages 85393.68 0.00 0.00 86142.22) Tj
72 680 Td (85393.68 10400.72) Tj
72 660 Td (C 93.60) Tj
72 650 Td (D 6020.35) Tj
72 640 Td (DD 9914.64) Tj
72 630 Td (184.02 UI/WF/SWF) Tj
72 620 Td (303.83 FLI) Tj
72 610 Td (22-2344464 XXX-XX-9496) Tj
72 600 Td (NJ 222344464/000 86142.22) Tj
72 590 Td (3710.12) Tj
ET`

	content := fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(body), body)
	var pdf stringsBuilder
	w := &pdf
	w.Write("%PDF-1.4\n")
	offsets := []int{0}
	writeObj := func(n int, s string) {
		offsets = append(offsets, w.Len())
		w.Write(fmt.Sprintf("%d 0 obj\n%s\nendobj\n", n, s))
	}
	writeObj(1, "<< /Type /Catalog /Pages 2 0 R >>")
	writeObj(2, "<< /Type /Pages /Kids [3 0 R] /Count 1 >>")
	writeObj(3, "<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>")
	writeObj(4, content)
	writeObj(5, "<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>")
	xref := w.Len()
	w.Write("xref\n")
	w.Write(fmt.Sprintf("0 %d\n", len(offsets)))
	w.Write("0000000000 65535 f \n")
	for i := 1; i < len(offsets); i++ {
		w.Write(fmt.Sprintf("%010d 00000 n \n", offsets[i]))
	}
	w.Write(fmt.Sprintf("trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(offsets), xref))
	if err := os.WriteFile(out, []byte(w.String()), 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Println("wrote", out)
}

type stringsBuilder struct{ b []byte }

func (s *stringsBuilder) Write(str string) { s.b = append(s.b, str...) }
func (s *stringsBuilder) Len() int         { return len(s.b) }
func (s *stringsBuilder) String() string   { return string(s.b) }