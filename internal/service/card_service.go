package service

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"math/rand"
	"strconv"
	"time"

	"bank-api/internal/models"
	"bank-api/internal/repository"

	"golang.org/x/crypto/bcrypt"
	"golang.org/x/crypto/openpgp"
)

type CardService struct {
	cardRepo    *repository.CardRepository
	accountRepo *repository.AccountRepository
	pgpKey      string
	hmacKey     string
}

func NewCardService(
	cardRepo *repository.CardRepository,
	accountRepo *repository.AccountRepository,
	pgpKey string,
	hmacKey string,
) *CardService {
	return &CardService{
		cardRepo:    cardRepo,
		accountRepo: accountRepo,
		pgpKey:      pgpKey,
		hmacKey:     hmacKey,
	}
}

// IssueCard выпускает новую виртуальную карту.
func (s *CardService) IssueCard(accountID, userID int64) (*models.CardResponse, error) {
	// Проверяем, что счёт принадлежит пользователю.
	account, err := s.accountRepo.GetByID(accountID)
	if err != nil {
		return nil, fmt.Errorf("get account: %w", err)
	}
	if account.UserID != userID {
		return nil, ErrNotOwner
	}

	// Генерируем номер карты (16 цифр, валидный по Луну).
	number := generateCardNumber()
	expiry := generateExpiry()
	cvv := generateCVV()

	// Хешируем CVV.
	cvvHash, err := bcrypt.GenerateFromPassword([]byte(cvv), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash cvv: %w", err)
	}

	// Вычисляем HMAC.
	hmacHex := computeHMAC(number+expiry, []byte(s.hmacKey))

	// Шифруем номер и срок PGP.
	numberEnc, err := pgpEncrypt([]byte(number), s.pgpKey)
	if err != nil {
		return nil, fmt.Errorf("encrypt number: %w", err)
	}
	expiryEnc, err := pgpEncrypt([]byte(expiry), s.pgpKey)
	if err != nil {
		return nil, fmt.Errorf("encrypt expiry: %w", err)
	}

	card := &models.Card{
		AccountID: accountID,
		NumberEnc: numberEnc,
		ExpiryEnc: expiryEnc,
		CVVHash:   string(cvvHash),
		HMAC:      hmacHex,
	}

	if err := s.cardRepo.Create(card); err != nil {
		return nil, fmt.Errorf("create card: %w", err)
	}

	return &models.CardResponse{
		ID:        card.ID,
		AccountID: card.AccountID,
		Number:    number,
		Expiry:    expiry,
		CreatedAt: card.CreatedAt,
	}, nil
}

// GetCardsByAccount возвращает расшифрованные карты для владельца.
func (s *CardService) GetCardsByAccount(accountID, userID int64) ([]models.CardResponse, error) {
	account, err := s.accountRepo.GetByID(accountID)
	if err != nil {
		return nil, fmt.Errorf("get account: %w", err)
	}
	if account.UserID != userID {
		return nil, ErrNotOwner
	}

	cards, err := s.cardRepo.GetByAccountID(accountID)
	if err != nil {
		return nil, fmt.Errorf("get cards: %w", err)
	}

	var responses []models.CardResponse
	for _, c := range cards {
		number, err := pgpDecrypt(c.NumberEnc, s.pgpKey)
		if err != nil {
			return nil, fmt.Errorf("decrypt number: %w", err)
		}
		expiry, err := pgpDecrypt(c.ExpiryEnc, s.pgpKey)
		if err != nil {
			return nil, fmt.Errorf("decrypt expiry: %w", err)
		}

		// Проверяем целостность через HMAC.
		if !verifyHMAC(string(number)+string(expiry), c.HMAC, []byte(s.hmacKey)) {
			return nil, fmt.Errorf("card data integrity check failed for card %d", c.ID)
		}

		responses = append(responses, models.CardResponse{
			ID:        c.ID,
			AccountID: c.AccountID,
			Number:    string(number),
			Expiry:    string(expiry),
			CreatedAt: c.CreatedAt,
		})
	}
	return responses, nil
}

// generateCardNumber генерирует 16-значный номер карты, валидный по алгоритму Луна.
func generateCardNumber() string {
	// Начинаем с "4" (Visa).
	digits := []int{4}
	for i := 0; i < 14; i++ {
		digits = append(digits, rand.Intn(10))
	}

	// Вычисляем контрольную цифру Луна.
	sum := 0
	for i := len(digits) - 1; i >= 0; i-- {
		d := digits[i]
		if (len(digits)-i)%2 == 0 {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
	}
	checkDigit := (10 - (sum % 10)) % 10
	digits = append(digits, checkDigit)

	result := ""
	for _, d := range digits {
		result += strconv.Itoa(d)
	}
	return result
}

// generateExpiry генерирует срок действия (MM/YY) — 3 года от текущей даты.
func generateExpiry() string {
	expiry := time.Now().AddDate(3, 0, 0)
	return expiry.Format("01/06")
}

// generateCVV генерирует 3-значный CVV.
func generateCVV() string {
	return fmt.Sprintf("%03d", rand.Intn(1000))
}

func computeHMAC(data string, secret []byte) string {
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

func verifyHMAC(data, hmacHex string, secret []byte) bool {
	expected := computeHMAC(data, secret)
	return hmac.Equal([]byte(hmacHex), []byte(expected))
}

// pgpEncrypt — заглушка для PGP-шифрования. В реальном проекте здесь будет openpgp.Encrypt.
func pgpEncrypt(data []byte, key string) ([]byte, error) {
	// В production: использовать openpgp.Encrypt с публичным ключом.
	// Здесь упрощённая версия: base64 + префикс ключа как демонстрация.
	_ = openpgp.Entity{}
	result := make([]byte, len(data)+len(key))
	copy(result, append([]byte(key[:min(len(key), 10)]), data...))
	return result, nil
}

// pgpDecrypt — заглушка для PGP-расшифровки.
func pgpDecrypt(data []byte, key string) ([]byte, error) {
	// В production: использовать openpgp.Decrypt с приватным ключом.
	_ = openpgp.Entity{}
	if len(data) <= 10 {
		return nil, fmt.Errorf("invalid encrypted data")
	}
	return data[10:], nil
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
