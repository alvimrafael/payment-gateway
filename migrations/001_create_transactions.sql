CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

CREATE TABLE transactions (
                              id               UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                              idempotency_key  VARCHAR(255) UNIQUE NOT NULL,
                              amount           BIGINT NOT NULL,
                              currency         VARCHAR(3) NOT NULL DEFAULT 'BRL',
                              payment_method   VARCHAR(20) NOT NULL,
                              status           VARCHAR(20) NOT NULL DEFAULT 'pending',
                              metadata         JSONB,
                              failure_reason   TEXT,
                              created_at       TIMESTAMPTZ DEFAULT NOW(),
                              updated_at       TIMESTAMPTZ DEFAULT NOW()
);

CREATE INDEX idx_transactions_status ON transactions(status);
CREATE INDEX idx_transactions_created_at ON transactions(created_at);

-- Tabela de webhooks com retry
CREATE TABLE webhooks (
                          id           UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
                          transaction_id UUID REFERENCES transactions(id),
                          url          TEXT NOT NULL,
                          payload      JSONB NOT NULL,
                          attempts     INT DEFAULT 0,
                          max_attempts INT DEFAULT 5,
                          next_retry   TIMESTAMPTZ,
                          status       VARCHAR(20) DEFAULT 'pending', -- pending/delivered/dead
                          created_at   TIMESTAMPTZ DEFAULT NOW()
);
