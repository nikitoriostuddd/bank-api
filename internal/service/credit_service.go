package service

import (
	"fmt"
	"math"
	"time"

	"bank-api/internal/models"
	"bank-api/internal/repository"
)

type CreditService struct {
	creditRepo          *repository.CreditRepository
	paymentScheduleRepo *repository.PaymentScheduleRepository
	accountRepo         *repository.AccountRepository
	transactionRepo     *repository.TransactionRepository
}

func NewCreditService(
	creditRepo *repository.CreditRepository,
	paymentScheduleRepo *repository.PaymentScheduleRepository,
	accountRepo *repository.AccountRepository,
	transactionRepo *repository.TransactionRepository,
) *CreditService {
	return &CreditService{
		creditRepo:          creditRepo,
		paymentScheduleRepo: paymentScheduleRepo,
		accountRepo:         accountRepo,
		transactionRepo:     transactionRepo,
	}
}

// CreateCredit оформляет кредит и генерирует график платежей.
func (s *CreditService) CreateCredit(input models.CreateCreditInput, userID int64) (*models.Credit, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}

	account, err := s.accountRepo.GetByID(input.AccountID)
	if err != nil {
		return nil, fmt.Errorf("get account: %w", err)
	}
	if account.UserID != userID {
		return nil, ErrNotOwner
	}

	// Аннуитетный платёж: P * (r * (1+r)^n) / ((1+r)^n - 1)
	r := input.InterestRate / 100 / 12 // месячная ставка
	n := float64(input.TermMonths)
	monthlyPayment := input.Principal * (r * math.Pow(1+r, n)) / (math.Pow(1+r, n) - 1)
	monthlyPayment = math.Round(monthlyPayment*100) / 100

	credit := &models.Credit{
		AccountID:      input.AccountID,
		Principal:      input.Principal,
		InterestRate:   input.InterestRate,
		TermMonths:     input.TermMonths,
		MonthlyPayment: monthlyPayment,
		Status:         models.CreditStatusActive,
	}

	tx, err := s.accountRepo.BeginTx()
	if err != nil {
		return nil, fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	if err := s.creditRepo.Create(credit); err != nil {
		return nil, fmt.Errorf("create credit: %w", err)
	}

	// Генерируем график платежей.
	var schedules []models.PaymentSchedule
	for i := 0; i < input.TermMonths; i++ {
		dueDate := time.Now().AddDate(0, i+1, 0).Format("2006-01-02")
		schedules = append(schedules, models.PaymentSchedule{
			CreditID:  credit.ID,
			DueDate:   dueDate,
			AmountDue: monthlyPayment,
		})
	}

	if err := s.paymentScheduleRepo.BulkCreate(tx, schedules); err != nil {
		return nil, fmt.Errorf("create schedules: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("commit tx: %w", err)
	}

	return credit, nil
}

// GetSchedule возвращает график платежей по кредиту с проверкой владельца.
func (s *CreditService) GetSchedule(creditID, userID int64) ([]models.PaymentSchedule, error) {
	credit, err := s.creditRepo.GetByID(creditID)
	if err != nil {
		return nil, fmt.Errorf("get credit: %w", err)
	}

	account, err := s.accountRepo.GetByID(credit.AccountID)
	if err != nil {
		return nil, err
	}
	if account.UserID != userID {
		return nil, ErrNotOwner
	}

	return s.paymentScheduleRepo.GetByCreditID(creditID)
}

// ProcessOverduePayments обрабатывает просроченные платежи (для шедулера).
func (s *CreditService) ProcessOverduePayments() error {
	overdue, err := s.paymentScheduleRepo.GetOverdue()
	if err != nil {
		return fmt.Errorf("get overdue: %w", err)
	}

	for _, schedule := range overdue {
		credit, err := s.creditRepo.GetByID(schedule.CreditID)
		if err != nil {
			return fmt.Errorf("get credit %d: %w", schedule.CreditID, err)
		}

		account, err := s.accountRepo.GetByID(credit.AccountID)
		if err != nil {
			return fmt.Errorf("get account %d: %w", credit.AccountID, err)
		}

		tx, err := s.accountRepo.BeginTx()
		if err != nil {
			return fmt.Errorf("begin tx: %w", err)
		}

		penalty := schedule.AmountDue * 0.10 // +10% штрафа
		totalDue := schedule.AmountDue + penalty

		// Пробуем списать.
		if account.Balance >= totalDue {
			if err := s.accountRepo.UpdateBalance(tx, credit.AccountID, -totalDue); err != nil {
				tx.Rollback()
				continue
			}
			if err := s.paymentScheduleRepo.MarkPaid(tx, schedule.ID); err != nil {
				tx.Rollback()
				continue
			}

			t := &models.Transaction{
				FromAccountID: &credit.AccountID,
				Amount:        totalDue,
				Type:          models.TxTypeCreditPayment,
			}
			s.transactionRepo.Create(tx, t)

			tx.Commit()
		}
		// Если средств недостаточно — кредит уходит в дефолт (в реальности сложнее).
	}

	return nil
}
