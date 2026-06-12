package router

import (
	"database/sql"
	"net/http"
	"strconv"

	"bank-api/internal/config"
	"bank-api/internal/handler"
	"bank-api/internal/middleware"
	"bank-api/internal/repository"
	"bank-api/internal/service"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

// New создаёт и настраивает маршрутизатор со всеми зависимостями.
func New(db *sql.DB, cfg *config.Config, logger *logrus.Logger) http.Handler {
	// --- Репозитории ---
	userRepo := repository.NewUserRepository(db)
	accountRepo := repository.NewAccountRepository(db)
	cardRepo := repository.NewCardRepository(db)
	transactionRepo := repository.NewTransactionRepository(db)
	creditRepo := repository.NewCreditRepository(db)
	paymentScheduleRepo := repository.NewPaymentScheduleRepository(db)

	// --- Сервисы ---
	authService := service.NewAuthService(userRepo, cfg.JWTSecret)
	accountService := service.NewAccountService(accountRepo)
	transferService := service.NewTransferService(accountRepo, transactionRepo, accountService)
	cardService := service.NewCardService(cardRepo, accountRepo, cfg.PGPKey, cfg.HMACKey)
	creditService := service.NewCreditService(creditRepo, paymentScheduleRepo, accountRepo, transactionRepo)
	cbrService := service.NewCBRService()

	smtpPort, err := strconv.Atoi(cfg.SMTPPort)
	if err != nil {
		logger.Fatalf("invalid SMTP port: %s", cfg.SMTPPort)
	}
	emailService := service.NewEmailService(cfg.SMTPHost, smtpPort, cfg.SMTPUser, cfg.SMTPPass)
	analyticsService := service.NewAnalyticsService(accountRepo, transactionRepo, creditRepo)

	_ = cbrService   // будет использоваться при оформлении кредита
	_ = emailService // будет использоваться для уведомлений

	// --- Обработчики ---
	authHandler := handler.NewAuthHandler(authService)
	accountHandler := handler.NewAccountHandler(accountService)
	transferHandler := handler.NewTransferHandler(transferService)
	cardHandler := handler.NewCardHandler(cardService)
	creditHandler := handler.NewCreditHandler(creditService)
	analyticsHandler := handler.NewAnalyticsHandler(analyticsService)

	// --- Маршрутизатор ---
	r := mux.NewRouter()

	// Публичные маршруты.
	r.HandleFunc("/register", authHandler.Register).Methods("POST")
	r.HandleFunc("/login", authHandler.Login).Methods("POST")

	// Защищённые маршруты.
	protected := r.PathPrefix("/").Subrouter()
	protected.Use(middleware.AuthMiddleware(cfg.JWTSecret))

	// Счета.
	protected.HandleFunc("/accounts", accountHandler.CreateAccount).Methods("POST")
	protected.HandleFunc("/accounts", accountHandler.GetUserAccounts).Methods("GET")
	protected.HandleFunc("/accounts/{id}", accountHandler.GetAccount).Methods("GET")
	protected.HandleFunc("/accounts/{id}/deposit", accountHandler.Deposit).Methods("POST")

	// Переводы.
	protected.HandleFunc("/transfer", transferHandler.Transfer).Methods("POST")

	// Карты.
	protected.HandleFunc("/cards", cardHandler.IssueCard).Methods("POST")
	protected.HandleFunc("/cards", cardHandler.GetCards).Methods("GET")

	// Кредиты.
	protected.HandleFunc("/credits", creditHandler.CreateCredit).Methods("POST")
	protected.HandleFunc("/credits/{creditId}/schedule", creditHandler.GetCreditSchedule).Methods("GET")

	// Аналитика.
	protected.HandleFunc("/analytics/monthly", analyticsHandler.GetMonthlyStats).Methods("GET")
	protected.HandleFunc("/analytics/credit-load", analyticsHandler.GetCreditLoad).Methods("GET")
	protected.HandleFunc("/accounts/{accountId}/predict", analyticsHandler.PredictBalance).Methods("GET")

	logger.Info("routes configured")
	return r
}
