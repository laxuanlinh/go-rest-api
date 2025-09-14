package account

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Service struct {

}

func NewService() *Service {
	return &Service{}
}

func (s *Service) GetAccounts() []Account{
	account := Account{
		id: uuid.New(),
		Name: "Linh",
		Age: 31,
		Balance: decimal.NewFromFloat(1000000.50),
	}
	return []Account{account}
}