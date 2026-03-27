package account

import (
	"sync"

	"github.com/pranay999000/transactions-api/internal/http"
)

type Repository interface {
	Create(documentNumber string) (*Account, error)
	FindByID(accountID int) (*Account, error)
	FindByDocumentNumber(documentNumber string) (*Account, error)
}

type inMemoryRepository struct {
	mu       sync.RWMutex
	accounts map[int]*Account
	byDoc    map[string]*Account
	nextID   int
}

func NewInMemoryRepository() Repository {
	return &inMemoryRepository{
		accounts: make(map[int]*Account),
		byDoc:    make(map[string]*Account),
		nextID:   1,
	}
}

func (r *inMemoryRepository) Create(documentNumber string) (*Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.byDoc[documentNumber]; exists {
		return nil, http.ErrAccountAlreadyExists
	}

	acc := &Account{
		AccountID:      r.nextID,
		DocumentNumber: documentNumber,
	}
	r.accounts[r.nextID] = acc
	r.byDoc[documentNumber] = acc
	r.nextID++
	return acc, nil
}

func (r *inMemoryRepository) FindByID(accountID int) (*Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	acc, exists := r.accounts[accountID]
	if !exists {
		return nil, http.ErrAccountNotFound
	}
	return acc, nil
}

func (r *inMemoryRepository) FindByDocumentNumber(documentNumber string) (*Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	acc, exists := r.byDoc[documentNumber]
	if !exists {
		return nil, http.ErrAccountNotFound
	}
	return acc, nil
}
