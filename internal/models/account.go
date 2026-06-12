package models

import "errors"

// Account соответствует таблице accounts.
type Account struct {
	ID        int64   `json:"id"`
	UserID    int64   `json:"user_id"`
	Balance   float64 `json:"balance"`
	Currency  string  `json:"currency"`
	CreatedAt string  `json:"created_at"`
}

// DepositInput используется для пополнения/списания средств.
type DepositInput struct {
	Amount float64 `json:"amount"`
}

// Validate проверяет сумму операции.
func (in *DepositInput) Validate() error {
	if in.Amount <= 0 {
		return errors.New("amount must be greater than zero")
	}
	return nil
}

// TransferInput используется для перевода между счетами.
type TransferInput struct {
	FromAccountID int64   `json:"from_account_id"`
	ToAccountID   int64   `json:"to_account_id"`
	Amount        float64 `json:"amount"`
}

// Validate проверяет корректность данных перевода.
func (in *TransferInput) Validate() error {
	if in.Amount <= 0 {
		return errors.New("amount must be greater than zero")
	}
	if in.FromAccountID == in.ToAccountID {
		return errors.New("from and to accounts must differ")
	}
	return nil
}
