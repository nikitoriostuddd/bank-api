package models

// Card соответствует таблице cards.
// NumberEnc и ExpiryEnc хранят PGP-зашифрованные данные, CVVHash — bcrypt-хеш CVV,
// HMAC — контрольная сумма для проверки целостности.
type Card struct {
	ID        int64  `json:"id"`
	AccountID int64  `json:"account_id"`
	NumberEnc []byte `json:"-"`
	ExpiryEnc []byte `json:"-"`
	CVVHash   string `json:"-"`
	HMAC      string `json:"-"`
	CreatedAt string `json:"created_at"`
}

// CardResponse — представление карты для владельца (после расшифровки).
type CardResponse struct {
	ID        int64  `json:"id"`
	AccountID int64  `json:"account_id"`
	Number    string `json:"number"`
	Expiry    string `json:"expiry"`
	CreatedAt string `json:"created_at"`
}

// IssueCardInput используется при выпуске новой карты.
type IssueCardInput struct {
	AccountID int64 `json:"account_id"`
}
