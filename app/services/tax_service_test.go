package services

import "testing"

func TestTaxService_Withheld(t *testing.T) {
	svc := NewTaxService()
	got := svc.Withheld(W2{
		Box2:   9800,
		Box4:   5270,
		Box6:   1232.5,
		States: []StateLine{{State: "CA", StateIncomeTax: 3900}},
	})

	if got.Federal != 9800 || got.SocialSecurity != 5270 || got.Medicare != 1232.5 || got.State != 3900 {
		t.Fatalf("unexpected breakdown: %+v", got)
	}
	if got.StateCode != "CA" {
		t.Fatalf("state code: got %q", got.StateCode)
	}
	if got.Total != 20202.5 {
		t.Fatalf("total: got %v want 20202.5", got.Total)
	}
}

func TestTaxService_TaxableIncome(t *testing.T) {
	svc := NewTaxService()
	got := svc.TaxableIncome(W2{
		Box1: 85393.68,
		Box3: 86142.22,
		Box5: 86142.22,
		States: []StateLine{{
			State:      "NJ",
			StateWages: 86142.22,
		}},
	})
	if got.Federal != 85393.68 || got.SocialSecurity != 86142.22 || got.Medicare != 86142.22 || got.State != 86142.22 {
		t.Fatalf("unexpected: %+v", got)
	}
	if got.StateCode != "NJ" {
		t.Fatalf("state code: %q", got.StateCode)
	}

	empty := svc.TaxableIncome(W2{Box1: 50000})
	if empty.State != 0 || empty.StateCode != "" {
		t.Fatalf("no state line: %+v", empty)
	}
}