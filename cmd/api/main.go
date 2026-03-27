package main

import (
	"log"
	"net/http"

	"github.com/pranay999000/transactions-api/internal/account"
	httputil "github.com/pranay999000/transactions-api/internal/http"
	"github.com/pranay999000/transactions-api/internal/operation_type"
	"github.com/pranay999000/transactions-api/internal/transaction"
)

func main() {

	// Repositories (in-memory)
	accountRepo := account.NewInMemoryRepository()
	transactionRepo := transaction.NewInMemoryRepository()
	opTypeRepo := operation_type.NewInMemoryRepository()

	// Services
	accountSvc := account.NewService(accountRepo)
	transactionSvc := transaction.NewService(transactionRepo, accountRepo, opTypeRepo)

	// Handlers
	accountHandler := account.NewHandler(accountSvc)
	transactionHandler := transaction.NewHandler(transactionSvc)

	// Register routes
	httputil.Register(accountHandler)
	httputil.Register(transactionHandler)

	// Router
	router := httputil.NewRouter()

	port := "8080"

	log.Printf("🚀  Transactions API listening on :%s\n", port)
	if err := http.ListenAndServe(":"+port, router); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
