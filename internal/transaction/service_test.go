package transaction_test

import (
	"testing"

	"github.com/pranay999000/transactions-api/internal/account"
	"github.com/pranay999000/transactions-api/internal/operation_type"
	"github.com/pranay999000/transactions-api/internal/http"
	"github.com/pranay999000/transactions-api/internal/transaction"
)

func newServices() (account.Service, transaction.Service) {
	accountRepo := account.NewInMemoryRepository()
	txRepo := transaction.NewInMemoryRepository()
	opTypeRepo := operation_type.NewInMemoryRepository()

	accountSvc := account.NewService(accountRepo)
	txSvc := transaction.NewService(txRepo, accountRepo, opTypeRepo)
	return accountSvc, txSvc
}

func TestTransactionService_CreateTransaction(t *testing.T) {
	accountSvc, txSvc := newServices()
	acc, _ := accountSvc.CreateAccount("12345678900")

	tx, err := txSvc.CreateTransaction(acc.AccountID, operation_type.NormalPurchase, 50.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tx.Amount >= 0 {
		t.Errorf("expected negative amount, got %f", tx.Amount)
	}
	if tx.AccountID != acc.AccountID {
		t.Errorf("account ID mismatch")
	}
}

func TestTransactionService_CreateTransaction_CreditVoucher(t *testing.T) {
	accountSvc, txSvc := newServices()
	acc, _ := accountSvc.CreateAccount("12345678900")

	tx, err := txSvc.CreateTransaction(acc.AccountID, operation_type.CreditVoucher, 100.0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if tx.Amount != 100.0 {
		t.Errorf("expected amount 100.0, got %f", tx.Amount)
	}
}

func TestTransactionService_CreateTransaction_InvalidAmount(t *testing.T) {
	accountSvc, txSvc := newServices()
	acc, _ := accountSvc.CreateAccount("12345678900")

	_, err := txSvc.CreateTransaction(acc.AccountID, operation_type.NormalPurchase, 0)
	if err != http.ErrInvalidAmount {
		t.Errorf("expected ErrInvalidAmount, got %v", err)
	}

	_, err = txSvc.CreateTransaction(acc.AccountID, operation_type.NormalPurchase, -10)
	if err != http.ErrInvalidAmount {
		t.Errorf("expected ErrInvalidAmount for negative amount, got %v", err)
	}
}

func TestTransactionService_CreateTransaction_AccountNotFound(t *testing.T) {
	_, txSvc := newServices()
	_, err := txSvc.CreateTransaction(999, operation_type.NormalPurchase, 50.0)
	if err != http.ErrAccountNotFound {
		t.Errorf("expected ErrAccountNotFound, got %v", err)
	}
}

func TestTransactionService_CreateTransaction_InvalidOpType(t *testing.T) {
	accountSvc, txSvc := newServices()
	acc, _ := accountSvc.CreateAccount("12345678900")

	_, err := txSvc.CreateTransaction(acc.AccountID, operation_type.OperationTypeID(99), 50.0)
	if err != http.ErrInvalidOperationType {
		t.Errorf("expected ErrInvalidOperationType, got %v", err)
	}
}

func TestTransactionService_GetTransactionsByAccount(t *testing.T) {
	accountSvc, txSvc := newServices()
	acc, _ := accountSvc.CreateAccount("12345678900")

	_, _ = txSvc.CreateTransaction(acc.AccountID, operation_type.NormalPurchase, 20.0)
	_, _ = txSvc.CreateTransaction(acc.AccountID, operation_type.CreditVoucher, 60.0)

	txs, err := txSvc.GetTransactionsByAccount(acc.AccountID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(txs) != 2 {
		t.Errorf("expected 2 transactions, got %d", len(txs))
	}
}

func TestTransactionService_AllOperationTypes(t *testing.T) {
	accountSvc, txSvc := newServices()
	acc, _ := accountSvc.CreateAccount("12345678900")

	cases := []struct {
		opType  operation_type.OperationTypeID
		wantNeg bool
	}{
		{operation_type.NormalPurchase, true},
		{operation_type.PurchaseInstallments, true},
		{operation_type.Withdrawal, true},
		{operation_type.CreditVoucher, false},
	}

	for _, tc := range cases {
		tx, err := txSvc.CreateTransaction(acc.AccountID, tc.opType, 10.0)
		if err != nil {
			t.Errorf("op %d: unexpected error: %v", tc.opType, err)
			continue
		}
		if tc.wantNeg && tx.Amount >= 0 {
			t.Errorf("op %d: expected negative amount, got %f", tc.opType, tx.Amount)
		}
		if !tc.wantNeg && tx.Amount <= 0 {
			t.Errorf("op %d: expected positive amount, got %f", tc.opType, tx.Amount)
		}
	}
}
