package models

import "errors"

// Статусы кредита.
const (
	CreditStatusActive    = "active"
	CreditStatusClosed    = "closed"
	CreditStatusDefaulted = "defaulted"
)

// Credit соответствует таблице credits.
type Credit struct {
	ID             int64   `json:"id"`
	AccountID      int64   `json:"account_id"`
	Principal      float64 `json:"principal"`
	InterestRate   float64 `json:"interest_rate"`
	TermMonths     int     `json:"term_months"`
	MonthlyPayment float64 `json:"monthly_payment"`
	Status         string  `json:"status"`
	CreatedAt      string  `json:"created_at"`
}

// CreateCreditInput используется при оформлении кредита.
type CreateCreditInput struct {
	AccountID    int64   `json:"account_id"`
	Principal    float64 `json:"principal"`
	InterestRate float64 `json:"interest_rate"`
	TermMonths   int     `json:"term_months"`
}

// Validate проверяет входные данные кредита.
func (in *CreateCreditInput) Validate() error {
	if in.Principal <= 0 {
		return errors.New("principal must be greater than zero")
	}
	if in.InterestRate <= 0 {
		return errors.New("interest rate must be greater than zero")
	}
	if in.TermMonths <= 0 {
		return errors.New("term months must be greater than zero")
	}
	return nil
}
