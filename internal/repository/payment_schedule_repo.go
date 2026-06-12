package repository

import (
	"database/sql"
	"fmt"
	"time"

	"bank-api/internal/models"
)

type PaymentScheduleRepository struct {
	db *sql.DB
}

func NewPaymentScheduleRepository(db *sql.DB) *PaymentScheduleRepository {
	return &PaymentScheduleRepository{db: db}
}

// BulkCreate массово создаёт записи графика платежей.
func (r *PaymentScheduleRepository) BulkCreate(tx *sql.Tx, schedules []models.PaymentSchedule) error {
	stmt, err := tx.Prepare(`INSERT INTO payment_schedules (credit_id, due_date, amount_due) VALUES ($1, $2, $3)`)
	if err != nil {
		return fmt.Errorf("prepare bulk insert: %w", err)
	}
	defer stmt.Close()

	for _, s := range schedules {
		if _, err := stmt.Exec(s.CreditID, s.DueDate, s.AmountDue); err != nil {
			return fmt.Errorf("insert schedule: %w", err)
		}
	}
	return nil
}

// GetByCreditID возвращает график платежей по кредиту.
func (r *PaymentScheduleRepository) GetByCreditID(creditID int64) ([]models.PaymentSchedule, error) {
	query := `SELECT id, credit_id, due_date, amount_due, is_paid, paid_at FROM payment_schedules WHERE credit_id = $1 ORDER BY due_date`
	rows, err := r.db.Query(query, creditID)
	if err != nil {
		return nil, fmt.Errorf("get schedules by credit_id: %w", err)
	}
	defer rows.Close()

	var schedules []models.PaymentSchedule
	for rows.Next() {
		var s models.PaymentSchedule
		if err := rows.Scan(&s.ID, &s.CreditID, &s.DueDate, &s.AmountDue, &s.IsPaid, &s.PaidAt); err != nil {
			return nil, fmt.Errorf("scan schedule: %w", err)
		}
		schedules = append(schedules, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}
	return schedules, nil
}

// GetOverdue возвращает просроченные неоплаченные платежи.
func (r *PaymentScheduleRepository) GetOverdue() ([]models.PaymentSchedule, error) {
	query := `SELECT ps.id, ps.credit_id, ps.due_date, ps.amount_due, ps.is_paid, ps.paid_at 
	          FROM payment_schedules ps 
	          JOIN credits c ON ps.credit_id = c.id 
	          WHERE ps.is_paid = FALSE AND ps.due_date < $1 AND c.status = $2`
	rows, err := r.db.Query(query, time.Now().Format("2006-01-02"), models.CreditStatusActive)
	if err != nil {
		return nil, fmt.Errorf("get overdue schedules: %w", err)
	}
	defer rows.Close()

	var schedules []models.PaymentSchedule
	for rows.Next() {
		var s models.PaymentSchedule
		if err := rows.Scan(&s.ID, &s.CreditID, &s.DueDate, &s.AmountDue, &s.IsPaid, &s.PaidAt); err != nil {
			return nil, fmt.Errorf("scan overdue schedule: %w", err)
		}
		schedules = append(schedules, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}
	return schedules, nil
}

// MarkPaid отмечает платёж как оплаченный.
func (r *PaymentScheduleRepository) MarkPaid(tx *sql.Tx, scheduleID int64) error {
	query := `UPDATE payment_schedules SET is_paid = TRUE, paid_at = NOW() WHERE id = $1`
	_, err := tx.Exec(query, scheduleID)
	if err != nil {
		return fmt.Errorf("mark paid: %w", err)
	}
	return nil
}
