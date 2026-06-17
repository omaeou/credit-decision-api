package rules

import (
	"credit-decision-api/internal/domain"
	"time"
)

type Rule interface {
	Evaluate(app *domain.LoanApplication, currentScore int) (status string, reason string, scoreModifier int)
}

type Engine struct {
	rules []Rule
}

func NewEngine(rules ...Rule) *Engine {
	return &Engine{
		rules: rules,
	}
}

func (e *Engine) Analyze(app *domain.LoanApplication) (*domain.Decision, error) {
	totalScore := 100
	
	decision := &domain.Decision{
		ApplicationID: app.ID,
		Status:        domain.StatusApproved,
		CalculatedAt:  time.Now(),
	}

	for _, rule := range e.rules {
		status, reason, scoreModifier := rule.Evaluate(app, totalScore)
		totalScore += scoreModifier

		if status == domain.StatusRejected {
			decision.Status = domain.StatusRejected
			decision.Reason = reason
			decision.ScorePoints = totalScore
			return decision, nil
		}
		if status == domain.StatusManual && decision.Status != domain.StatusRejected {
			decision.Status = domain.StatusManual
			decision.Reason = reason
		}
	}

	decision.ScorePoints = totalScore
	return decision, nil
}