package domain

import (
	"time"

	"github.com/google/uuid"
)

type TransactionStatus string

const (
	StatusPending    TransactionStatus = "pending"
	StatusProcessing TransactionStatus = "processing"
	StatusApproved   TransactionStatus = "approved"
	StatusFailed     TransactionStatus = "failed"
	StatusRefunded   TransactionStatus = "refunded"
)

type PaymentMethod string

const (
	MethodCard   PaymentMethod = "card"
	MethodPIX    PaymentMethod = "pix"
	MethodBoleto PaymentMethod = "boleto"
)

type Transaction struct {
	ID             uuid.UUID         `db:"id"`
	IdempotencyKey string            `db:"idempotency_key"`
	Amount         int64             `db:"amount"` // em centavos
	Currency       string            `db:"currency"`
	Method         PaymentMethod     `db:"payment_method"`
	Status         TransactionStatus `db:"status"`
	Metadata       map[string]any    `db:"metadata"`
	CreatedAt      time.Time         `db:"created_at"`
	UpdatedAt      time.Time         `db:"updated_at"`
}

// Máquina de estados — só permite transições válidas
func (t *Transaction) CanTransitionTo(next TransactionStatus) bool {
	allowed := map[TransactionStatus][]TransactionStatus{
		StatusPending:    {StatusProcessing},
		StatusProcessing: {StatusApproved, StatusFailed},
		StatusApproved:   {StatusRefunded},
	}
	for _, s := range allowed[t.Status] {
		if s == next {
			return true
		}
	}
	return false
}
