package operation_type

import "github.com/pranay999000/transactions-api/internal/http"

type Repository interface {
	FindByID(id OperationTypeID) (*OperationType, error)
	FindAll() []OperationType
}

type inMemoryRepository struct{}

func NewInMemoryRepository() Repository {
	return &inMemoryRepository{}
}

func (r *inMemoryRepository) FindByID(id OperationTypeID) (*OperationType, error) {
	opType := GetOperationType(id)
	if opType == nil {
		return nil, http.ErrInvalidOperationType
	}
	return opType, nil
}

func (r *inMemoryRepository) FindAll() []OperationType {
	return GetAllOperationTypes()
}
