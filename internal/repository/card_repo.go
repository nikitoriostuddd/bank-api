package repository

import (
	"database/sql"
	"fmt"

	"bank-api/internal/models"
)

type CardRepository struct {
	db *sql.DB
}

func NewCardRepository(db *sql.DB) *CardRepository {
	return &CardRepository{db: db}
}

// Create сохраняет карту в БД.
func (r *CardRepository) Create(card *models.Card) error {
	query := `INSERT INTO cards (account_id, number_enc, expiry_enc, cvv_hash, hmac) VALUES ($1, $2, $3, $4, $5) RETURNING id, created_at`
	err := r.db.QueryRow(query, card.AccountID, card.NumberEnc, card.ExpiryEnc, card.CVVHash, card.HMAC).Scan(&card.ID, &card.CreatedAt)
	if err != nil {
		return fmt.Errorf("create card: %w", err)
	}
	return nil
}

// GetByID возвращает карту по ID.
func (r *CardRepository) GetByID(id int64) (*models.Card, error) {
	query := `SELECT id, account_id, number_enc, expiry_enc, cvv_hash, hmac, created_at FROM cards WHERE id = $1`
	c := &models.Card{}
	err := r.db.QueryRow(query, id).Scan(&c.ID, &c.AccountID, &c.NumberEnc, &c.ExpiryEnc, &c.CVVHash, &c.HMAC, &c.CreatedAt)
	if err == sql.ErrNoRows {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("get card by id: %w", err)
	}
	return c, nil
}

// GetByAccountID возвращает все карты, привязанные к счёту.
func (r *CardRepository) GetByAccountID(accountID int64) ([]models.Card, error) {
	query := `SELECT id, account_id, number_enc, expiry_enc, cvv_hash, hmac, created_at FROM cards WHERE account_id = $1 ORDER BY id`
	rows, err := r.db.Query(query, accountID)
	if err != nil {
		return nil, fmt.Errorf("get cards by account_id: %w", err)
	}
	defer rows.Close()

	var cards []models.Card
	for rows.Next() {
		var c models.Card
		if err := rows.Scan(&c.ID, &c.AccountID, &c.NumberEnc, &c.ExpiryEnc, &c.CVVHash, &c.HMAC, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan card: %w", err)
		}
		cards = append(cards, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}
	return cards, nil
}
