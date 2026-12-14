package services

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func testdataPath(name string) string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "testdata", name)
}

func TestParseW2FromText(t *testing.T) {
	sample := `Form W-2 Wage and Tax Statement
1 Wages, tips, other compensation 85000.00
2 Federal income tax withheld 9800.00
3 Social security wages 85000.00
4 Social security tax withheld 5270.00
5 Medicare wages and tips 85000.00
6 Medicare tax withheld 1232.50
17 State income tax 3900.00`

	w, err := parseW2FromText(sample)
	if err != nil {
		t.Fatal(err)
	}
	if w.Box2 != 9800 || w.Box4 != 5270 || w.Box6 != 1232.5 {
		t.Fatalf("unexpected w2: %+v", w)
	}
	if len(w.States) == 0 || w.States[0].StateIncomeTax != 3900 {
		t.Fatalf("state tax: %+v", w.States)
	}
}

func TestParseW2PDF_IRSFilled(t *testing.T) {
	path := testdataPath("irs_fw2_filled.pdf")
	if _, err := os.Stat(path); err != nil {
		t.Skip("irs_fw2_filled.pdf not present")
	}

	w, err := ParseW2PDF(path)
	if err != nil {
		t.Fatal(err)
	}
	if w.Box2 != 9800 || w.Box4 != 5270 || w.Box6 != 1232.5 {
		t.Fatalf("withholding: %+v", w)
	}
	if len(w.States) == 0 || w.States[0].StateIncomeTax != 3900 {
		t.Fatalf("state: %+v", w.States)
	}
	if len(w.States) > 0 && w.States[0].State != "CA" {
		t.Fatalf("state code: %q", w.States[0].State)
	}
}

func TestParseW2FromText_RejectsBareBoxNumbers(t *testing.T) {
	misleading := `Federal income tax withheld 3 4 Social security tax withheld 6
Social security tax withheld 5270.00 Medicare tax withheld 1232.50 State income tax 3900.00`
	_, err := parseW2FromText(misleading)
	if err == nil {
		t.Fatal("expected error when Box 2 not found")
	}
}

func TestParseW2PDF_ADPStyleSample(t *testing.T) {
	path := testdataPath("adp_style_w2_sample.pdf")
	if _, err := os.Stat(path); err != nil {
		t.Skip("run go run ./app/services/testdata/build_adp_style")
	}
	w, err := ParseW2PDF(path)
	if err != nil {
		t.Fatal(err)
	}
	if w.Box1 != 85393.68 || w.Box2 != 10400.72 {
		t.Fatalf("federal: %+v", w)
	}
	if w.Box3 != 0 || w.Box4 != 0 || w.Box5 != 0 || w.Box6 != 0 {
		t.Fatalf("FICA boxes should be 0: %+v", w)
	}
	if len(w.States) == 0 || w.States[0].StateWages != 86142.22 || w.States[0].StateIncomeTax != 3710.12 {
		t.Fatalf("state: %+v", w.States)
	}
}

func TestParseW2PDF_2025W2Local(t *testing.T) {
	path := testdataPath("2025 W2.pdf")
	if _, err := os.Stat(path); err != nil {
		t.Skip("local ADP W-2 not present")
	}
	w, err := ParseW2PDF(path)
	if err != nil {
		t.Fatal(err)
	}
	if w.Box1 != 85393.68 || w.Box2 != 10400.72 {
		t.Fatalf("federal: %+v", w)
	}
	if w.Box3 != 0 || w.Box4 != 0 || w.Box5 != 0 || w.Box6 != 0 {
		t.Fatalf("FICA boxes should be 0: %+v", w)
	}
	if len(w.States) == 0 || w.States[0].StateWages != 86142.22 || w.States[0].StateIncomeTax != 3710.12 {
		t.Fatalf("state: %+v", w.States)
	}
	if w.States[0].State != "NJ" {
		t.Fatalf("state code: %q", w.States[0].State)
	}

	ti := NewTaxService().TaxableIncome(w)
	if ti.Federal != 85393.68 || ti.SocialSecurity != 0 || ti.Medicare != 0 || ti.State != 86142.22 || ti.StateCode != "NJ" {
		t.Fatalf("taxable income: %+v", ti)
	}
}

func TestParseW2PDF_FlatSample(t *testing.T) {
	path := testdataPath("flat_w2_sample.pdf")
	w, err := ParseW2PDF(path)
	if err != nil {
		t.Fatal(err)
	}
	if w.Box2 != 9800 || w.Box4 != 5270 || w.Box6 != 1232.5 {
		t.Fatalf("unexpected w2: %+v", w)
	}
	if len(w.States) == 0 || w.States[0].StateIncomeTax != 3900 {
		t.Fatalf("state: %+v", w.States)
	}
}