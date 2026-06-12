package service

import (
	"fmt"

	"bank-api/internal/models"
	"bank-api/internal/repository"
)

type TransferService struct {
	accountRepo     *repository.AccountRepository
	transactionRepo *repository.TransactionRepository
	accountService  *AccountService
}

func NewTransferService(
	accountRepo *repository.AccountRepository,
	transactionRepo *repository.TransactionRepository,
	accountService *AccountService,
) *TransferService {
	return &TransferService{
		accountRepo:     accountRepo,
		transactionRepo: transactionRepo,
		accountService:  accountService,
	}
}

// Transfer выполняет перевод между счетами.
func (s *TransferService) Transfer(fromAccountID, toAccountID, userID int64, amount float64) error {
	if fromAccountID == toAccountID {
		return fmt.Errorf("cannot transfer to the same account")
	}

	// Проверяем, что отправитель — владелец счёта.
	_, err := s.accountService.GetByID(fromAccountID, userID)
	if err != nil {
		return err
	}

	// Проверяем существование счёта получателя.
	_, err = s.accountService.GetAccountByIDForTransfer(toAccountID)
	if err != nil {
		return err
	}

	tx, err := s.accountRepo.BeginTx()
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	// Списываем с отправителя.
	if err := s.accountService.Withdraw(tx, fromAccountID, amount); err != nil {
		return fmt.Errorf("withdraw: %w", err)
	}

	// Зачисляем получателю.
	if err := s.accountRepo.UpdateBalance(tx, toAccountID, amount); err != nil {
		return fmt.Errorf("deposit to recipient: %w", err)
	}

	// Пишем транзакцию.
	t := &models.Transaction{
		FromAccountID: &fromAccountID,
		ToAccountID:   &toAccountID,
		Amount:        amount,
		Type:          models.TxTypeTransfer,
	}
	if err := s.transactionRepo.Create(tx, t); err != nil {
		return fmt.Errorf("create transaction: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit tx: %w", err)
	}

	return nil
}
