package domain

import "time"

const (
	StatusApproved = "APPROVED"
	StatusRejected = "REJECTED"
	StatusManual   = "MANUAL_REVIEW"
)

type LoanApplication struct {
	ID            string    `json:"id"`
	IdentityCard  string    `json:"identity_card"` 
	FullName      string    `json:"full_name"`
	Age           int       `json:"age"`
	MonthlyIncome float64   `json:"monthly_income"`
	RequestedAmount float64 `json:"requested_amount"`
	TermMonths    int       `json:"term_months"`
	CreatedAt     time.Time `json:"created_at"`
}

type Decision struct {
	ApplicationID string    `json:"application_id"`
	Status        string    `json:"status"`
	Reason        string    `json:"reason"`
	ScorePoints   int       `json:"score_points"`
	CalculatedAt  time.Time `json:"calculated_at"`
}

type Service interface {
	Analyze(app *LoanApplication) (*Decision, error)
}