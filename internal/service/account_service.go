package service

import (
	"database/sql"
	"errors"
	"fmt"

	"bank-api/internal/models"
	"bank-api/internal/repository"
)

var (
	ErrAccountNotFound = errors.New("account not found")
	ErrNotOwner        = errors.New("you are not the owner of this account")
)

type AccountService struct {
	accountRepo *repository.AccountRepository
}

func NewAccountService(accountRepo *repository.AccountRepository) *AccountService {
	return &AccountService{accountRepo: accountRepo}
}

// Create создаёт новый счёт для пользователя.
func (s *AccountService) Create(userID int64) (*models.Account, error) {
	account := &models.Account{
		UserID:   userID,
		Balance:  0,
		Currency: "RUB",
	}
	if err := s.accountRepo.Create(account); err != nil {
		return nil, fmt.Errorf("create account: %w", err)
	}
	return account, nil
}

// GetByID возвращает счёт по ID с проверкой владельца.
func (s *AccountService) GetByID(accountID, userID int64) (*models.Account, error) {
	account, err := s.accountRepo.GetByID(accountID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrAccountNotFound
		}
		return nil, err
	}
	if account.UserID != userID {
		return nil, ErrNotOwner
	}
	return account, nil
}

// GetUserAccounts возвращает все счета пользователя.
func (s *AccountService) GetUserAccounts(userID int64) ([]models.Account, error) {
	return s.accountRepo.GetByUserID(userID)
}

// Deposit пополняет баланс счёта.
func (s *AccountService) Deposit(accountID, userID int64, amount float64) (*models.Account, error) {
	account, err := s.GetByID(accountID, userID)
	if err != nil {
		return nil, err
	}

	tx, err := s.accountRepo.BeginTx()
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	if err := s.accountRepo.UpdateBalance(tx, accountID, amount); err != nil {
		return nil, fmt.Errorf("update balance: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	account.Balance += amount
	return account, nil
}

// Withdraw списывает средства со счёта.
func (s *AccountService) Withdraw(tx *sql.Tx, accountID int64, amount float64) error {
	return s.accountRepo.UpdateBalance(tx, accountID, -amount)
}

// GetAccountByIDForTransfer возвращает счёт без проверки владельца (для переводов).
func (s *AccountService) GetAccountByIDForTransfer(accountID int64) (*models.Account, error) {
	account, err := s.accountRepo.GetByID(accountID)
	if err != nil {
		if errors.Is(err, repository.ErrNotFound) {
			return nil, ErrAccountNotFound
		}
		return nil, err
	}
	return account, nil
}

// BeginTx начинает транзакцию.
func (s *AccountService) BeginTx() (*sql.Tx, error) {
	return s.accountRepo.BeginTx()
}
