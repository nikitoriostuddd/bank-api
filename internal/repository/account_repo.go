package repository

import (
	"database/sql"
	"fmt"

	"bank-api/internal/models"
)

type AccountRepository struct {
	db *sql.DB
}

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

// Create создаёт новый счёт.
func (r *AccountRepository) Create(account *models.Account) error {
	query := `INSERT INTO accounts (user_id, balance, currency) VALUES ($1, $2, $3) RETURNING id, created_at`
	err := r.db.QueryRow(query, account.UserID, account.Balance, account.Currency).Scan(&account.ID, &account.CreatedAt)
	if err != nil {
		return fmt.Errorf("create account: %w", err)
	}
	return nil
}

// GetByID возвращает счёт по ID.
func (r *AccountRepository) GetByID(id int64) (*models.Account, error) {
	query := `SELECT id, user_id, balance, currency, created_at FROM accounts WHERE id = $1`
	a := &models.Account{}
	err := r.db.QueryRow(query, id).Scan(&a.ID, &a.UserID, &a.Balance, &a.Currency, &a.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get account by id: %w", err)
	}
	return a, nil
}

// GetByUserID возвращает все счета пользователя.
func (r *AccountRepository) GetByUserID(userID int64) ([]models.Account, error) {
	query := `SELECT id, user_id, balance, currency, created_at FROM accounts WHERE user_id = $1 ORDER BY id`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("get accounts by user_id: %w", err)
	}
	defer rows.Close()

	var accounts []models.Account
	for rows.Next() {
		var a models.Account
		if err := rows.Scan(&a.ID, &a.UserID, &a.Balance, &a.Currency, &a.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan account: %w", err)
		}
		accounts = append(accounts, a)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}
	return accounts, nil
}

// UpdateBalance изменяет баланс счёта (атомарно).
// delta > 0 — пополнение, delta < 0 — списание.
func (r *AccountRepository) UpdateBalance(tx *sql.Tx, accountID int64, delta float64) error {
	query := `UPDATE accounts SET balance = balance + $1 WHERE id = $2 AND balance + $1 >= 0`
	result, err := tx.Exec(query, delta, accountID)
	if err != nil {
		return fmt.Errorf("update balance: %w", err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("insufficient funds or account not found")
	}
	return nil
}

// BeginTx начинает транзакцию.
func (r *AccountRepository) BeginTx() (*sql.Tx, error) {
	return r.db.Begin()
}
