package operation_type

import "github.com/pranay999000/transactions-api/internal/operation_type/strategy"

type OperationTypeID int

const (
	NormalPurchase       OperationTypeID = 1
	PurchaseInstallments OperationTypeID = 2
	Withdrawal           OperationTypeID = 3
	CreditVoucher        OperationTypeID = 4
)

type OperationType struct {
	ID          OperationTypeID        `json:"id"`
	Description string                 `json:"description"`
	Strategy    strategy.AmountStrategy `json:"-"` // Don't serialize the strategy
}


var strategyMap = map[OperationTypeID]strategy.AmountStrategy{
	NormalPurchase:       strategy.NormalPurchaseStrategy{},
	PurchaseInstallments: strategy.PurchaseInstallmentsStrategy{},
	Withdrawal:           strategy.WithdrawalStrategy{},
	CreditVoucher:        strategy.CreditVoucherStrategy{},
}

var operationTypesMap = map[OperationTypeID]OperationType{
	NormalPurchase: {
		ID:          NormalPurchase,
		Description: "Normal Purchase",
		Strategy:    strategy.NormalPurchaseStrategy{},
	},
	PurchaseInstallments: {
		ID:          PurchaseInstallments,
		Description: "Purchase with installments",
		Strategy:    strategy.PurchaseInstallmentsStrategy{},
	},
	Withdrawal: {
		ID:          Withdrawal,
		Description: "Withdrawal",
		Strategy:    strategy.WithdrawalStrategy{},
	},
	CreditVoucher: {
		ID:          CreditVoucher,
		Description: "Credit Voucher",
		Strategy:    strategy.CreditVoucherStrategy{},
	},
}

func GetStrategy(opTypeID OperationTypeID) strategy.AmountStrategy {
	if strat, ok := strategyMap[opTypeID]; ok {
		return strat
	}

	return nil
}

func GetOperationType(opTypeID OperationTypeID) *OperationType {
	if opType, ok := operationTypesMap[opTypeID]; ok {
		return &opType
	}
	return nil
}

func GetAllOperationTypes() []OperationType {
	types := make([]OperationType, 0, len(operationTypesMap))
	for _, opType := range operationTypesMap {
		types = append(types, opType)
	}
	return types
}

func SeedOperationTypes() []OperationType {
	return GetAllOperationTypes()
}
