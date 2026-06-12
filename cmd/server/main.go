package main

import (
	"database/sql"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/lib/pq"
	"github.com/sirupsen/logrus"

	"bank-api/internal/config"
	"bank-api/internal/repository"
	"bank-api/internal/router"
	"bank-api/internal/scheduler"
	"bank-api/internal/service"
)

func main() {
	logger := logrus.New()
	logger.SetLevel(logrus.InfoLevel)

	cfg := config.Load()

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		cfg.DBHost, cfg.DBPort, cfg.DBUser, cfg.DBPassword, cfg.DBName, cfg.DBSSLMode,
	)

	db, err := sql.Open("postgres", dsn)
	if err != nil {
		logger.Fatalf("failed to open db connection: %v", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		logger.Fatalf("failed to ping db: %v", err)
	}
	logger.Info("connected to database")

	// Шедулер требует creditService, поэтому инициализируем его здесь.
	accountRepo := repository.NewAccountRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	creditRepo := repository.NewCreditRepository(db)
	paymentScheduleRepo := repository.NewPaymentScheduleRepository(db)
	creditService := service.NewCreditService(creditRepo, paymentScheduleRepo, accountRepo, transactionRepo)

	paymentScheduler := scheduler.NewPaymentScheduler(creditService, logger)
	paymentScheduler.Start()
	defer paymentScheduler.Stop()

	r := router.New(db, cfg, logger)

	// Graceful shutdown.
	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		logger.Info("shutting down...")
		paymentScheduler.Stop()
		db.Close()
		os.Exit(0)
	}()

	addr := ":" + cfg.ServerPort
	logger.Infof("starting server on %s", addr)
	if err := http.ListenAndServe(addr, r); err != nil {
		logger.Fatalf("server error: %v", err)
	}
}
