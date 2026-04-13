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

//----------------------------------------------------------------------------------------------

func (r *inMemoryRepository) Create(documentNumber string) (*Account, error) {

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.checkDocumentNumberExist(documentNumber) {
		return nil, http.ErrAccountAlreadyExists
	}

	acc := r.addNewAccount(documentNumber)

	r.incrementNextID()

	return acc, nil

}


func (r *inMemoryRepository) FindByID(accountID int) (*Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if !r.checkAccountIDExists(accountID) {
		return nil, http.ErrAccountNotFound
	}

	acc := r.findAccountByID(accountID)

	return acc, nil
}


func (r *inMemoryRepository) FindByDocumentNumber(documentNumber string) (*Account, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if !r.checkDocumentNumberExist(documentNumber) {
		return nil, http.ErrAccountNotFound
	}

	acc := r.findAccountByDocumentNumber(documentNumber)
	return acc, nil
}


//----------------------------------------------------------------------------------------------


func (r *inMemoryRepository) checkDocumentNumberExist(documentNumber string) bool {
	if _, exist := r.byDoc[documentNumber]; exist {
		return true
	}
	return false
}

func (r *inMemoryRepository) addNewAccount(documentNumber string) *Account {
	acc := &Account{
		AccountID: r.nextID,
		DocumentNumber: documentNumber,
	}

	r.accounts[acc.AccountID] = acc
	r.byDoc[acc.DocumentNumber] = acc

	return acc
}

func (r *inMemoryRepository) incrementNextID() {
	r.nextID += 1
}

func (r *inMemoryRepository) checkAccountIDExists(accountID int) bool {
	if _, exist := r.accounts[accountID]; exist {
		return true
	}
	return false
}

func (r *inMemoryRepository) findAccountByID(accountID int) *Account {
	return r.accounts[accountID]
}

func (r *inMemoryRepository) findAccountByDocumentNumber(documentNumber string) *Account {
	return r.byDoc[documentNumber]
}