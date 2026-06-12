package scheduler

import (
	"time"

	"bank-api/internal/service"

	"github.com/sirupsen/logrus"
)

// PaymentScheduler запускает обработку просроченных платежей каждые 12 часов.
type PaymentScheduler struct {
	creditService *service.CreditService
	logger        *logrus.Logger
	stopCh        chan struct{}
}

// NewPaymentScheduler создаёт шедулер.
func NewPaymentScheduler(creditService *service.CreditService, logger *logrus.Logger) *PaymentScheduler {
	return &PaymentScheduler{
		creditService: creditService,
		logger:        logger,
		stopCh:        make(chan struct{}),
	}
}

// Start запускает периодическую обработку просрочек.
func (s *PaymentScheduler) Start() {
	s.logger.Info("payment scheduler started (interval: 12 hours)")
	go func() {
		ticker := time.NewTicker(12 * time.Hour)
		defer ticker.Stop()

		// Первый запуск через 10 секунд после старта (для тестирования).
		time.Sleep(10 * time.Second)
		s.processPayments()

		for {
			select {
			case <-ticker.C:
				s.processPayments()
			case <-s.stopCh:
				s.logger.Info("payment scheduler stopped")
				return
			}
		}
	}()
}

// Stop останавливает шедулер.
func (s *PaymentScheduler) Stop() {
	close(s.stopCh)
}

func (s *PaymentScheduler) processPayments() {
	s.logger.Info("processing overdue payments...")
	if err := s.creditService.ProcessOverduePayments(); err != nil {
		s.logger.Errorf("error processing overdue payments: %v", err)
	}
}
