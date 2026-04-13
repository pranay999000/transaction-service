package account_test

import (
	"sync"
	"sync/atomic"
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

func TestAccountRepository_FindByDocumentNumber(t *testing.T) {
	repo := account.NewInMemoryRepository()
	documentNumber := "12345678900"

	_, _ = repo.Create(documentNumber)

	acc, err := repo.FindByDocumentNumber(documentNumber)

	if err != nil {
		t.Fatalf("unexpected error occured %v", err)
	}

	if acc.DocumentNumber != documentNumber {
		t.Errorf("expected document number %s, found %s", documentNumber, acc.DocumentNumber)
	}
}

func TestAccountRepository_CheckInvalidDocumentNumber(t *testing.T) {
	repo := account.NewInMemoryRepository()
	invalidDocumentNumber := "999999999900"

	acc, err := repo.FindByDocumentNumber(invalidDocumentNumber)

	if acc != nil {
		t.Fatalf("unexpected account found %v", acc)
	}

	if err != http.ErrAccountNotFound {
		t.Errorf("expected %v error", http.ErrAccountNotFound)
	}
}

func TestAccountRepository_Create_Concurrent_SameDocument(t *testing.T) {
	repo := account.NewInMemoryRepository()

	var wg sync.WaitGroup
	numGoroutine := 100
	documentNumber := "12345678900"

	successCount := int32(0)
	errorCount := int32(0)

	for i := 0; i < numGoroutine; i += 1 {
		wg.Add(1)

		go func() {
			defer wg.Done()

			_, err := repo.Create(documentNumber)

			if err == nil {
				atomic.AddInt32(&successCount, 1)
			} else {
				atomic.AddInt32(&errorCount, 1)
			}
		}()

	}

	wg.Wait()

	if successCount != 1 {
		t.Errorf("expected exactly 1 success, got %d", successCount)
	}
	if errorCount != int32(numGoroutine - 1) {
		t.Errorf("expected %d errors, got %d", numGoroutine - 1, errorCount)
	}

	acc, err := repo.FindByDocumentNumber(documentNumber)
	if err != nil {
		t.Fatalf("account should exist: %v", err)
	}

	if acc.AccountID != 1 {
		t.Errorf("expected account ID 1, got %d", acc.AccountID)
	} 

}