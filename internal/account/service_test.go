package account_test

import (
	"testing"

	"github.com/pranay999000/transactions-api/internal/account"
	"github.com/pranay999000/transactions-api/internal/http"
)

func newAccountService() account.Service {
	repo := account.NewInMemoryRepository()
	return account.NewService(repo)
}

func TestAccountService_CreateAccount(t *testing.T) {
	svc := newAccountService()
	acc, err := svc.CreateAccount("12345678900")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if acc.DocumentNumber != "12345678900" {
		t.Errorf("wrong document number: %s", acc.DocumentNumber)
	}
}

func TestAccountService_CreateAccount_EmptyDoc(t *testing.T) {
	svc := newAccountService()
	_, err := svc.CreateAccount("   ")
	if err != http.ErrEmptyDocumentNumber {
		t.Errorf("expected ErrEmptyDocumentNumber, got %v", err)
	}
}

func TestAccountService_CreateAccount_Duplicate(t *testing.T) {
	svc := newAccountService()
	_, _ = svc.CreateAccount("12345678900")
	_, err := svc.CreateAccount("12345678900")
	if err != http.ErrAccountAlreadyExists {
		t.Errorf("expected ErrAccountAlreadyExists, got %v", err)
	}
}

func TestAccountService_GetAccount_NotFound(t *testing.T) {
	svc := newAccountService()
	_, err := svc.GetAccount(999)
	if err != http.ErrAccountNotFound {
		t.Errorf("expected ErrAccountNotFound, got %v", err)
	}
}

func TestAccountService_GetAccount_Found(t *testing.T) {
	svc := newAccountService()
	created, _ := svc.CreateAccount("12345678900")
	fetched, err := svc.GetAccount(created.AccountID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if fetched.AccountID != created.AccountID {
		t.Errorf("account ID mismatch: %d vs %d", fetched.AccountID, created.AccountID)
	}
}
