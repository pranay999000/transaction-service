package transaction

import (
	"time"

	"github.com/pranay999000/transactions-api/internal/operation_type"
)

type Transaction struct {
	TransactionID   int                         `json:"transaction_id"`
	AccountID       int                         `json:"account_id"`
	OperationTypeID operation_type.OperationTypeID `json:"operation_type_id"`
	Amount          float64                     `json:"amount"`
	EventDate       time.Time                   `json:"event_date"`
}
