package services

import "math"

type TaxService struct{}

func NewTaxService() *TaxService {
	return &TaxService{}
}

// Withheld sums Box 2, 4, 6, and 17 from the W-2.
func (s *TaxService) Withheld(w W2) TaxBreakdown {
	stateCode, stateTax := w.primaryStateTax()
	b := TaxBreakdown{
		Federal:        roundMoney(w.Box2),
		SocialSecurity: roundMoney(w.Box4),
		Medicare:       roundMoney(w.Box6),
		State:          roundMoney(stateTax),
		StateCode:      stateCode,
	}
	b.Total = roundMoney(b.Federal + b.SocialSecurity + b.Medicare + b.State)
	return b
}

// TaxableIncome returns Box 1, 3, 5, and 16 as reported on the W-2.
func (s *TaxService) TaxableIncome(w W2) TaxableIncome {
	stateCode, stateWages := w.primaryStateWages()
	return TaxableIncome{
		Federal:        roundMoney(w.Box1),
		SocialSecurity: roundMoney(w.Box3),
		Medicare:       roundMoney(w.Box5),
		State:          roundMoney(stateWages),
		StateCode:      stateCode,
	}
}

func roundMoney(v float64) float64 {
	return math.Round(v*100) / 100
}