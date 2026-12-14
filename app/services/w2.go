package services

// CodedAmount is a Box 12 code/amount or Box 14 description/amount line.
type CodedAmount struct {
	Code   string  `json:"code,omitempty"`
	Text   string  `json:"text,omitempty"`
	Amount float64 `json:"amount"`
}

// StateLine is one state/local block (boxes 15–20).
type StateLine struct {
	State           string  `json:"state"`
	EmployerStateID string  `json:"employer_state_id"`
	StateWages      float64 `json:"state_wages"`
	StateIncomeTax  float64 `json:"state_income_tax"`
	LocalWages      float64 `json:"local_wages"`
	LocalIncomeTax  float64 `json:"local_income_tax"`
	Locality        string  `json:"locality"`
}

// W2 holds Form W-2 values read from the PDF. Blank numeric boxes are 0.
type W2 struct {
	EmployeeSSN string        `json:"employee_ssn"`
	EmployerEIN string        `json:"employer_ein"`
	Box1        float64       `json:"box1"`
	Box2        float64       `json:"box2"`
	Box3        float64       `json:"box3"`
	Box4        float64       `json:"box4"`
	Box5        float64       `json:"box5"`
	Box6        float64       `json:"box6"`
	Box7        float64       `json:"box7"`
	Box8        float64       `json:"box8"`
	Box10       float64       `json:"box10"`
	Box11       float64       `json:"box11"`
	Box12       []CodedAmount `json:"box12"`
	Box14       []CodedAmount `json:"box14"`
	States      []StateLine   `json:"states"`
}

// W2Entry is one labeled box for API output.
type W2Entry struct {
	Box    string  `json:"box"`
	Label  string  `json:"label"`
	Amount float64 `json:"amount,omitempty"`
	Code   string  `json:"code,omitempty"`
	Text   string  `json:"text,omitempty"`
}

// TaxableIncome is the API response for taxable wages (boxes 1, 3, 5, 16).
type TaxableIncome struct {
	Federal        float64 `json:"federal"`
	SocialSecurity float64 `json:"social_security"`
	Medicare       float64 `json:"medicare"`
	State          float64 `json:"state"`
	StateCode      string  `json:"state_code"`
}

// TaxBreakdown is the API response for withheld tax totals (boxes 2, 4, 6, 17).
type TaxBreakdown struct {
	Federal        float64 `json:"federal"`
	SocialSecurity float64 `json:"social_security"`
	Medicare       float64 `json:"medicare"`
	State          float64 `json:"state"`
	StateCode      string  `json:"state_code"`
	Total          float64 `json:"total"`
}

func (w W2) primaryStateTax() (code string, tax float64) {
	if len(w.States) == 0 {
		return "", 0
	}
	return w.States[0].State, w.States[0].StateIncomeTax
}

func (w W2) primaryStateWages() (code string, wages float64) {
	if len(w.States) == 0 {
		return "", 0
	}
	return w.States[0].State, w.States[0].StateWages
}