package operation_type_test

import (
	"testing"

	"github.com/pranay999000/transactions-api/internal/operation_type"
	"github.com/pranay999000/transactions-api/internal/http"
)

func TestOperationTypeRepository_FindByID(t *testing.T) {
	repo := operation_type.NewInMemoryRepository()

	ot, err := repo.FindByID(operation_type.CreditVoucher)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ot.Description != "Credit Voucher" {
		t.Errorf("unexpected description: %s", ot.Description)
	}
}

func TestOperationTypeRepository_FindByID_Invalid(t *testing.T) {
	repo := operation_type.NewInMemoryRepository()
	_, err := repo.FindByID(operation_type.OperationTypeID(99))
	if err != http.ErrInvalidOperationType {
		t.Errorf("expected ErrInvalidOperationType, got %v", err)
	}
}

func TestOperationTypeRepository_FindAll(t *testing.T) {
	repo := operation_type.NewInMemoryRepository()
	all := repo.FindAll()
	if len(all) != 4 {
		t.Errorf("expected 4 operation types, got %d", len(all))
	}
}
