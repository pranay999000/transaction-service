package transaction

import (
	"sync"
	"time"

	"github.com/pranay999000/transactions-api/internal/operation_type"
)

type Repository interface {
	Create(accountID int, opTypeID operation_type.OperationTypeID, amount float64) (*Transaction, error)
	FindByAccountID(accountID int) ([]Transaction, error)
}

type inMemoryRepository struct {
	mu           sync.RWMutex
	transactions map[int]*Transaction
	byAccount    map[int][]*Transaction
	nextID       int
}

func NewInMemoryRepository() Repository {
	return &inMemoryRepository{
		transactions: make(map[int]*Transaction),
		byAccount:    make(map[int][]*Transaction),
		nextID:       1,
	}
}

func (r *inMemoryRepository) Create(
	accountID int,
	opTypeID operation_type.OperationTypeID,
	amount float64,
) (*Transaction, error) {

	r.mu.Lock()
	defer r.mu.Unlock()

	strategy := operation_type.GetStrategy(opTypeID)

	if strategy == nil {
		panic("No strategy assigned")
	}

	amount = strategy.Transform(amount)

	tx := &Transaction{
		TransactionID:   r.nextID,
		AccountID:       accountID,
		OperationTypeID: opTypeID,
		Amount:          amount,
		EventDate:       time.Now().UTC(),
	}
	r.transactions[r.nextID] = tx
	r.byAccount[accountID] = append(r.byAccount[accountID], tx)
	r.nextID++
	return tx, nil
}

func (r *inMemoryRepository) FindByAccountID(accountID int) ([]Transaction, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	ptrs := r.byAccount[accountID]
	result := make([]Transaction, 0, len(ptrs))
	for _, tx := range ptrs {
		result = append(result, *tx)
	}
	return result, nil
}
