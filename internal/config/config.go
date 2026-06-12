package config

import (
	"os"
)

// Config содержит все настройки приложения, читаемые из переменных окружения.
type Config struct {
	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string

	JWTSecret string

	SMTPHost string
	SMTPPort string
	SMTPUser string
	SMTPPass string

	PGPKey  string // ключ для шифрования данных карт
	HMACKey string // ключ для HMAC

	ServerPort string
}

// Load читает конфигурацию из переменных окружения, подставляя значения по умолчанию.
func Load() *Config {
	return &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5432"),
		DBUser:     getEnv("DB_USER", "postgres"),
		DBPassword: getEnv("DB_PASSWORD", "postgres"),
		DBName:     getEnv("DB_NAME", "bankdb"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		JWTSecret: getEnv("JWT_SECRET", "change_me"),

		SMTPHost: getEnv("SMTP_HOST", "smtp.example.com"),
		SMTPPort: getEnv("SMTP_PORT", "587"),
		SMTPUser: getEnv("SMTP_USER", ""),
		SMTPPass: getEnv("SMTP_PASS", ""),

		PGPKey:  getEnv("PGP_KEY", "change_me_pgp"),
		HMACKey: getEnv("HMAC_KEY", "change_me_hmac"),

		ServerPort: getEnv("SERVER_PORT", "8080"),
	}
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
