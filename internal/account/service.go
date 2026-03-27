package account

import (
	"strings"

	"github.com/pranay999000/transactions-api/internal/http"
)

type Service interface {
	CreateAccount(documentNumber string) (*Account, error)
	GetAccount(accountID int) (*Account, error)
}

type service struct {
	repo Repository
}

func NewService(repo Repository) Service {
	return &service{repo: repo}
}

func (s *service) CreateAccount(documentNumber string) (*Account, error) {
	documentNumber = strings.TrimSpace(documentNumber)
	if documentNumber == "" {
		return nil, http.ErrEmptyDocumentNumber
	}
	return s.repo.Create(documentNumber)
}

func (s *service) GetAccount(accountID int) (*Account, error) {
	return s.repo.FindByID(accountID)
}
