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

//----------------------------------------------------------------------------------------------

func (r *inMemoryRepository) Create(
	accountID int,
	opTypeID operation_type.OperationTypeID,
	amount float64,
) (*Transaction, error) {

	r.mu.Lock()
	defer r.mu.Unlock()

	amount = r.transformAmount(amount, opTypeID)

	tx := r.addNewTransaction(accountID, amount, opTypeID)

	r.incrementNextID()
	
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

//----------------------------------------------------------------------------------------------

func (r *inMemoryRepository) transformAmount(amount float64, opTypeID operation_type.OperationTypeID) float64 {

	strategy := operation_type.GetStrategy(opTypeID)

	if strategy == nil {
		panic("No strategy assigned")
	}

	return strategy.Transform(amount)

}

func (r *inMemoryRepository) addNewTransaction(
	accountID int,
	amount float64,
	opTypeID operation_type.OperationTypeID,
) *Transaction {

	tx := &Transaction{
		TransactionID: r.nextID,
		AccountID: accountID,
		OperationTypeID: opTypeID,
		Amount: amount,
		EventDate: time.Now().UTC(),
	}

	r.transactions[tx.TransactionID] = tx
	r.byAccount[tx.AccountID] = append(r.byAccount[tx.AccountID], tx)

	return tx

}

func (r *inMemoryRepository) incrementNextID() {
	r.nextID += 1
}