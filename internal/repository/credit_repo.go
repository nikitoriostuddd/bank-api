package repository

import (
	"database/sql"
	"fmt"

	"bank-api/internal/models"
)

type CreditRepository struct {
	db *sql.DB
}

func NewCreditRepository(db *sql.DB) *CreditRepository {
	return &CreditRepository{db: db}
}

// Create создаёт кредит.
func (r *CreditRepository) Create(credit *models.Credit) error {
	query := `INSERT INTO credits (account_id, principal, interest_rate, term_months, monthly_payment, status) 
	          VALUES ($1, $2, $3, $4, $5, $6) RETURNING id, created_at`
	err := r.db.QueryRow(query, credit.AccountID, credit.Principal, credit.InterestRate, credit.TermMonths, credit.MonthlyPayment, credit.Status).Scan(&credit.ID, &credit.CreatedAt)
	if err != nil {
		return fmt.Errorf("create credit: %w", err)
	}
	return nil
}

// GetByID возвращает кредит по ID.
func (r *CreditRepository) GetByID(id int64) (*models.Credit, error) {
	query := `SELECT id, account_id, principal, interest_rate, term_months, monthly_payment, status, created_at FROM credits WHERE id = $1`
	c := &models.Credit{}
	err := r.db.QueryRow(query, id).Scan(&c.ID, &c.AccountID, &c.Principal, &c.InterestRate, &c.TermMonths, &c.MonthlyPayment, &c.Status, &c.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get credit by id: %w", err)
	}
	return c, nil
}

// GetByAccountID возвращает кредиты по счёту.
func (r *CreditRepository) GetByAccountID(accountID int64) ([]models.Credit, error) {
	query := `SELECT id, account_id, principal, interest_rate, term_months, monthly_payment, status, created_at FROM credits WHERE account_id = $1 ORDER BY id`
	rows, err := r.db.Query(query, accountID)
	if err != nil {
		return nil, fmt.Errorf("get credits by account_id: %w", err)
	}
	defer rows.Close()

	var credits []models.Credit
	for rows.Next() {
		var c models.Credit
		if err := rows.Scan(&c.ID, &c.AccountID, &c.Principal, &c.InterestRate, &c.TermMonths, &c.MonthlyPayment, &c.Status, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan credit: %w", err)
		}
		credits = append(credits, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}
	return credits, nil
}

// GetActiveCredits возвращает все активные кредиты (для шедулера).
func (r *CreditRepository) GetActiveCredits() ([]models.Credit, error) {
	query := `SELECT id, account_id, principal, interest_rate, term_months, monthly_payment, status, created_at FROM credits WHERE status = $1`
	rows, err := r.db.Query(query, models.CreditStatusActive)
	if err != nil {
		return nil, fmt.Errorf("get active credits: %w", err)
	}
	defer rows.Close()

	var credits []models.Credit
	for rows.Next() {
		var c models.Credit
		if err := rows.Scan(&c.ID, &c.AccountID, &c.Principal, &c.InterestRate, &c.TermMonths, &c.MonthlyPayment, &c.Status, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan credit: %w", err)
		}
		credits = append(credits, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}
	return credits, nil
}
