package models

// PaymentSchedule соответствует таблице payment_schedules.
type PaymentSchedule struct {
	ID        int64   `json:"id"`
	CreditID  int64   `json:"credit_id"`
	DueDate   string  `json:"due_date"`
	AmountDue float64 `json:"amount_due"`
	IsPaid    bool    `json:"is_paid"`
	PaidAt    *string `json:"paid_at,omitempty"`
}
