package account

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Account struct {
	id uuid.UUID
	Name string
	Age int
	Balance decimal.Decimal
}