package transaction_test

import (
	"testing"

	"github.com/pranay999000/transactions-api/internal/operation_type"
	"github.com/pranay999000/transactions-api/internal/transaction"
)

func TestTransactionRepository_CreateDebitSignConvention(t *testing.T) {
	repo := transaction.NewInMemoryRepository()

	tx, err := repo.Create(1, operation_type.NormalPurchase, 50.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tx.Amount >= 0 {
		t.Errorf("expected negative amount for debit, got %f", tx.Amount)
	}
}

func TestTransactionRepository_CreateCreditSignConvention(t *testing.T) {
	repo := transaction.NewInMemoryRepository()

	tx, err := repo.Create(1, operation_type.CreditVoucher, 100.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tx.Amount <= 0 {
		t.Errorf("expected positive amount for credit, got %f", tx.Amount)
	}
}

func TestTransactionRepository_FindByAccountID(t *testing.T) {
	repo := transaction.NewInMemoryRepository()
	_, _ = repo.Create(1, operation_type.NormalPurchase, 20.0)
	_, _ = repo.Create(1, operation_type.Withdrawal, 10.0)
	_, _ = repo.Create(2, operation_type.CreditVoucher, 50.0)

	txs, err := repo.FindByAccountID(1)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(txs) != 2 {
		t.Errorf("expected 2 transactions for account 1, got %d", len(txs))
	}
}
