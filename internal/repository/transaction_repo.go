package repository

import (
	"database/sql"
	"fmt"

	"bank-api/internal/models"
)

type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

// Create записывает транзакцию. Принимает *sql.Tx — если nil, выполняется без транзакции.
func (r *TransactionRepository) Create(tx *sql.Tx, t *models.Transaction) error {
	query := `INSERT INTO transactions (from_account_id, to_account_id, amount, type) VALUES ($1, $2, $3, $4) RETURNING id, created_at`
	var row *sql.Row
	if tx != nil {
		row = tx.QueryRow(query, t.FromAccountID, t.ToAccountID, t.Amount, t.Type)
	} else {
		row = r.db.QueryRow(query, t.FromAccountID, t.ToAccountID, t.Amount, t.Type)
	}
	return row.Scan(&t.ID, &t.CreatedAt)
}

// GetByAccountID возвращает транзакции по счёту (входящие и исходящие).
func (r *TransactionRepository) GetByAccountID(accountID int64, limit, offset int) ([]models.Transaction, error) {
	query := `SELECT id, from_account_id, to_account_id, amount, type, created_at 
	          FROM transactions 
	          WHERE from_account_id = $1 OR to_account_id = $1 
	          ORDER BY created_at DESC 
	          LIMIT $2 OFFSET $3`
	rows, err := r.db.Query(query, accountID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("get transactions: %w", err)
	}
	defer rows.Close()

	var transactions []models.Transaction
	for rows.Next() {
		var t models.Transaction
		if err := rows.Scan(&t.ID, &t.FromAccountID, &t.ToAccountID, &t.Amount, &t.Type, &t.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan transaction: %w", err)
		}
		transactions = append(transactions, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}
	return transactions, nil
}
