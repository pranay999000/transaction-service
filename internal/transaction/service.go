package transaction

import (
	"github.com/pranay999000/transactions-api/internal/account"
	"github.com/pranay999000/transactions-api/internal/operation_type"
	"github.com/pranay999000/transactions-api/internal/http"
)

type Service interface {
	CreateTransaction(accountID int, opTypeID operation_type.OperationTypeID, amount float64) (*Transaction, error)
	GetTransactionsByAccount(accountID int) ([]Transaction, error)
}

type service struct {
	txRepo      Repository
	accountRepo account.Repository
	opTypeRepo  operation_type.Repository
}

func NewService(
	txRepo Repository,
	accountRepo account.Repository,
	opTypeRepo operation_type.Repository,
) Service {
	return &service{
		txRepo:      txRepo,
		accountRepo: accountRepo,
		opTypeRepo:  opTypeRepo,
	}
}

func (s *service) CreateTransaction(accountID int, opTypeID operation_type.OperationTypeID, amount float64) (*Transaction, error) {
	if amount <= 0 {
		return nil, http.ErrInvalidAmount
	}

	// Verify account exists
	if _, err := s.accountRepo.FindByID(accountID); err != nil {
		return nil, err
	}

	// Verify operation type exists
	if _, err := s.opTypeRepo.FindByID(opTypeID); err != nil {
		return nil, err
	}

	return s.txRepo.Create(accountID, opTypeID, amount)
}

func (s *service) GetTransactionsByAccount(accountID int) ([]Transaction, error) {
	if _, err := s.accountRepo.FindByID(accountID); err != nil {
		return nil, err
	}
	return s.txRepo.FindByAccountID(accountID)
}
