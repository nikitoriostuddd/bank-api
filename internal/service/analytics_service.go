package service

import (
	"bank-api/internal/models"
	"fmt"
	"time"

	"bank-api/internal/repository"
)

type AnalyticsService struct {
	accountRepo     *repository.AccountRepository
	transactionRepo *repository.TransactionRepository
	creditRepo      *repository.CreditRepository
}

func NewAnalyticsService(
	accountRepo *repository.AccountRepository,
	transactionRepo *repository.TransactionRepository,
	creditRepo *repository.CreditRepository,
) *AnalyticsService {
	return &AnalyticsService{
		accountRepo:     accountRepo,
		transactionRepo: transactionRepo,
		creditRepo:      creditRepo,
	}
}

// MonthlyStats — статистика доходов/расходов за месяц.
type MonthlyStats struct {
	Income  float64 `json:"income"`
	Expense float64 `json:"expense"`
	Net     float64 `json:"net"`
}

// GetMonthlyStats возвращает статистику по счёту за последние 30 дней.
func (s *AnalyticsService) GetMonthlyStats(accountID, userID int64) (*MonthlyStats, error) {
	account, err := s.accountRepo.GetByID(accountID)
	if err != nil {
		return nil, err
	}
	if account.UserID != userID {
		return nil, ErrNotOwner
	}

	transactions, err := s.transactionRepo.GetByAccountID(accountID, 1000, 0)
	if err != nil {
		return nil, fmt.Errorf("get transactions: %w", err)
	}

	cutoff := time.Now().AddDate(0, 0, -30)
	stats := &MonthlyStats{}

	for _, t := range transactions {
		txTime, err := time.Parse("2006-01-02T15:04:05Z", t.CreatedAt)
		if err != nil {
			continue
		}
		if txTime.Before(cutoff) {
			continue
		}

		if t.ToAccountID != nil && *t.ToAccountID == accountID {
			// Поступление на счёт.
			stats.Income += t.Amount
		}
		if t.FromAccountID != nil && *t.FromAccountID == accountID {
			// Списание со счёта.
			stats.Expense += t.Amount
		}
	}

	stats.Net = stats.Income - stats.Expense
	return stats, nil
}

// CreditLoad — информация о кредитной нагрузке.
type CreditLoad struct {
	TotalCredits      int     `json:"total_credits"`
	TotalDebt         float64 `json:"total_debt"`
	MonthlyPaymentSum float64 `json:"monthly_payment_sum"`
}

// GetCreditLoad возвращает кредитную нагрузку пользователя.
func (s *AnalyticsService) GetCreditLoad(userID int64) (*CreditLoad, error) {
	accounts, err := s.accountRepo.GetByUserID(userID)
	if err != nil {
		return nil, err
	}

	load := &CreditLoad{}
	for _, acc := range accounts {
		credits, err := s.creditRepo.GetByAccountID(acc.ID)
		if err != nil {
			return nil, err
		}
		for _, c := range credits {
			if c.Status == "active" {
				load.TotalCredits++
				load.TotalDebt += c.Principal
				load.MonthlyPaymentSum += c.MonthlyPayment
			}
		}
	}

	return load, nil
}

// BalancePrediction — прогноз баланса на N дней.
type BalancePrediction struct {
	Days     int       `json:"days"`
	Balance  float64   `json:"current_balance"`
	Forecast []float64 `json:"forecast"`
}

// PredictBalance прогнозирует баланс с учётом запланированных платежей по кредитам.
func (s *AnalyticsService) PredictBalance(accountID, userID int64, days int) (*BalancePrediction, error) {
	if days > 365 {
		return nil, fmt.Errorf("prediction period must not exceed 365 days")
	}

	account, err := s.accountRepo.GetByID(accountID)
	if err != nil {
		return nil, err
	}
	if account.UserID != userID {
		return nil, ErrNotOwner
	}

	credits, err := s.creditRepo.GetByAccountID(accountID)
	if err != nil {
		return nil, err
	}

	prediction := &BalancePrediction{
		Days:    days,
		Balance: account.Balance,
	}

	currentBalance := account.Balance
	today := time.Now()

	for i := 1; i <= days; i++ {
		date := today.AddDate(0, 0, i)
		// Вычитаем платежи по кредитам, приходящиеся на этот день.
		for _, c := range credits {
			if c.Status != models.CreditStatusActive {
				continue
			}
			// Упрощённо: платёж списывается раз в месяц в дату оформления.
			// В реальности нужно сверяться с payment_schedules.
			createdTime, _ := time.Parse("2006-01-02T15:04:05Z", c.CreatedAt)
			if date.Day() == createdTime.Day() {
				currentBalance -= c.MonthlyPayment
			}
		}
		prediction.Forecast = append(prediction.Forecast, currentBalance)
	}

	return prediction, nil
}
