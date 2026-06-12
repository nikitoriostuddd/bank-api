-- Расширение для работы с шифрованием (HMAC может использоваться и на уровне приложения,
-- но pgcrypto доступен для дополнительных нужд)
CREATE EXTENSION IF NOT EXISTS pgcrypto;

-- Пользователи
CREATE TABLE users (
                       id            BIGSERIAL PRIMARY KEY,
                       username      VARCHAR(50)  NOT NULL UNIQUE,
                       email         VARCHAR(255) NOT NULL UNIQUE,
                       password_hash VARCHAR(255) NOT NULL,
                       created_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);

-- Банковские счета
CREATE TABLE accounts (
                          id         BIGSERIAL PRIMARY KEY,
                          user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
                          balance    NUMERIC(18,2) NOT NULL DEFAULT 0 CHECK (balance >= 0),
                          currency   VARCHAR(3) NOT NULL DEFAULT 'RUB',
                          created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_accounts_user_id ON accounts(user_id);

-- Карты (номер и срок — зашифрованы PGP, cvv_hash — bcrypt-хеш, hmac — для проверки целостности)
CREATE TABLE cards (
                       id            BIGSERIAL PRIMARY KEY,
                       account_id    BIGINT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
                       number_enc    BYTEA  NOT NULL,  -- номер карты, зашифрованный PGP
                       expiry_enc    BYTEA  NOT NULL,  -- срок действия, зашифрованный PGP
                       cvv_hash      VARCHAR(255) NOT NULL, -- bcrypt-хеш CVV
                       hmac          VARCHAR(255) NOT NULL, -- HMAC-SHA256 для проверки целостности
                       created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_cards_account_id ON cards(account_id);

-- История операций
CREATE TABLE transactions (
                              id              BIGSERIAL PRIMARY KEY,
                              from_account_id BIGINT REFERENCES accounts(id) ON DELETE SET NULL,
                              to_account_id   BIGINT REFERENCES accounts(id) ON DELETE SET NULL,
                              amount          NUMERIC(18,2) NOT NULL CHECK (amount > 0),
                              type            VARCHAR(20) NOT NULL, -- deposit, withdraw, transfer, credit_payment
                              created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_transactions_from ON transactions(from_account_id);
CREATE INDEX idx_transactions_to   ON transactions(to_account_id);

-- Кредиты
CREATE TABLE credits (
                         id              BIGSERIAL PRIMARY KEY,
                         account_id      BIGINT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
                         principal       NUMERIC(18,2) NOT NULL CHECK (principal > 0),
                         interest_rate   NUMERIC(5,2)  NOT NULL, -- годовая ставка, %
                         term_months     INT NOT NULL CHECK (term_months > 0),
                         monthly_payment NUMERIC(18,2) NOT NULL,
                         status          VARCHAR(20) NOT NULL DEFAULT 'active', -- active, closed, defaulted
                         created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_credits_account_id ON credits(account_id);

-- График платежей по кредиту
CREATE TABLE payment_schedules (
                                   id          BIGSERIAL PRIMARY KEY,
                                   credit_id   BIGINT NOT NULL REFERENCES credits(id) ON DELETE CASCADE,
                                   due_date    DATE NOT NULL,
                                   amount_due  NUMERIC(18,2) NOT NULL CHECK (amount_due > 0),
                                   is_paid     BOOLEAN NOT NULL DEFAULT FALSE,
                                   paid_at     TIMESTAMPTZ
);

CREATE INDEX idx_payment_schedules_credit_id ON payment_schedules(credit_id);
CREATE INDEX idx_payment_schedules_due_date  ON payment_schedules(due_date);