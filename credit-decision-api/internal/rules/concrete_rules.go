package rules

import "credit-decision-api/internal/domain"

type AgeRule struct{}

func (r *AgeRule) Evaluate(app *domain.LoanApplication, currentScore int) (string, string, int) {
	if app.Age < 18 {
		return domain.StatusRejected, "Client is underage", 0
	}
	if app.Age > 65 {
		return domain.StatusRejected, "Client is over the maximum age limit", 0
	}
	return domain.StatusApproved, "", 10
}

type DTIRule struct{}

func (r *DTIRule) Evaluate(app *domain.LoanApplication, currentScore int) (string, string, int) {

	monthlyPayment := app.RequestedAmount / float64(app.TermMonths)
	
	dtiRatio := monthlyPayment / app.MonthlyIncome

	if dtiRatio > 0.6 {
		return domain.StatusRejected, "Debt-to-income ratio exceeds 60%", -50
	} else if dtiRatio > 0.4 {
		return domain.StatusManual, "High debt burden, requires manual underwriting", -20
	}

	return domain.StatusApproved, "", 20
}