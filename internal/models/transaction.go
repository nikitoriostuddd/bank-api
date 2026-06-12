package models

// Типы транзакций.
const (
	TxTypeDeposit       = "deposit"
	TxTypeWithdraw      = "withdraw"
	TxTypeTransfer      = "transfer"
	TxTypeCreditPayment = "credit_payment"
)

// Transaction соответствует таблице transactions.
type Transaction struct {
	ID            int64   `json:"id"`
	FromAccountID *int64  `json:"from_account_id,omitempty"`
	ToAccountID   *int64  `json:"to_account_id,omitempty"`
	Amount        float64 `json:"amount"`
	Type          string  `json:"type"`
	CreatedAt     string  `json:"created_at"`
}
