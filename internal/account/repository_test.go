package account_test

import (
	"testing"

	"github.com/pranay999000/transactions-api/internal/account"
	"github.com/pranay999000/transactions-api/internal/http"
)

func TestAccountRepository_CreateAndFind(t *testing.T) {
	repo := account.NewInMemoryRepository()

	acc, err := repo.Create("12345678900")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if acc.AccountID != 1 {
		t.Errorf("expected account id 1, got %d", acc.AccountID)
	}
	if acc.DocumentNumber != "12345678900" {
		t.Errorf("expected document number 12345678900, got %s", acc.DocumentNumber)
	}
}

func TestAccountRepository_FindByID_NotFound(t *testing.T) {
	repo := account.NewInMemoryRepository()
	_, err := repo.FindByID(999)
	if err != http.ErrAccountNotFound {
		t.Errorf("expected ErrAccountNotFound, got %v", err)
	}
}

func TestAccountRepository_DuplicateDocument(t *testing.T) {
	repo := account.NewInMemoryRepository()
	_, _ = repo.Create("12345678900")
	_, err := repo.Create("12345678900")
	if err != http.ErrAccountAlreadyExists {
		t.Errorf("expected ErrAccountAlreadyExists, got %v", err)
	}
}

func TestAccountRepository_MultipleAccounts(t *testing.T) {
	repo := account.NewInMemoryRepository()
	a1, _ := repo.Create("11111111111")
	a2, _ := repo.Create("22222222222")
	if a1.AccountID == a2.AccountID {
		t.Error("expected distinct account IDs")
	}
}
