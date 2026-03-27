package operation_type_test

import (
	"testing"

	"github.com/pranay999000/transactions-api/internal/operation_type"
	"github.com/pranay999000/transactions-api/internal/operation_type/strategy"
)

// Test all operation-specific strategies
func TestOperationSpecificStrategies(t *testing.T) {
	tests := []struct {
		name     string
		strategy strategy.AmountStrategy
		input    float64
		expected float64
	}{
		{
			name:     "NormalPurchaseStrategy with positive",
			strategy: strategy.NormalPurchaseStrategy{},
			input:    100.0,
			expected: -100.0,
		},
		{
			name:     "NormalPurchaseStrategy with negative",
			strategy: strategy.NormalPurchaseStrategy{},
			input:    -100.0,
			expected: -100.0,
		},
		{
			name:     "PurchaseInstallmentsStrategy with positive",
			strategy: strategy.PurchaseInstallmentsStrategy{},
			input:    200.0,
			expected: -200.0,
		},
		{
			name:     "WithdrawalStrategy with positive",
			strategy: strategy.WithdrawalStrategy{},
			input:    50.0,
			expected: -50.0,
		},
		{
			name:     "CreditVoucherStrategy with negative",
			strategy: strategy.CreditVoucherStrategy{},
			input:    -100.0,
			expected: 100.0,
		},
		{
			name:     "CreditVoucherStrategy with positive",
			strategy: strategy.CreditVoucherStrategy{},
			input:    100.0,
			expected: 100.0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.strategy.Transform(tt.input)
			if result != tt.expected {
				t.Errorf("expected %f, got %f", tt.expected, result)
			}
		})
	}
}

// Test GetStrategy returns the correct strategy for each operation type
func TestGetStrategy_ForEachOperationType(t *testing.T) {
	tests := []struct {
		name     string
		opType   operation_type.OperationTypeID
		input    float64
		expected float64
	}{
		{"NormalPurchase", operation_type.NormalPurchase, 50.0, -50.0},
		{"PurchaseInstallments", operation_type.PurchaseInstallments, 100.0, -100.0},
		{"Withdrawal", operation_type.Withdrawal, 25.0, -25.0},
		{"CreditVoucher negative input", operation_type.CreditVoucher, -200.0, 200.0},
		{"CreditVoucher positive input", operation_type.CreditVoucher, 200.0, 200.0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			strat := operation_type.GetStrategy(tt.opType)
			result := strat.Transform(tt.input)
			if result != tt.expected {
				t.Errorf("opType %d: expected %f, got %f", tt.opType, tt.expected, result)
			}
		})
	}
}

// Test that each strategy type is correctly assigned
func TestGetStrategy_ReturnsCorrectStrategyType(t *testing.T) {
	tests := []struct {
		name         string
		opType       operation_type.OperationTypeID
		expectedType string
	}{
		{"NormalPurchase", operation_type.NormalPurchase, "NormalPurchaseStrategy"},
		{"PurchaseInstallments", operation_type.PurchaseInstallments, "PurchaseInstallmentsStrategy"},
		{"Withdrawal", operation_type.Withdrawal, "WithdrawalStrategy"},
		{"CreditVoucher", operation_type.CreditVoucher, "CreditVoucherStrategy"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			strat := operation_type.GetStrategy(tt.opType)

			// Type assertions to verify correct strategy type
			switch tt.expectedType {
			case "NormalPurchaseStrategy":
				if _, ok := strat.(strategy.NormalPurchaseStrategy); !ok {
					t.Errorf("expected NormalPurchaseStrategy, got %T", strat)
				}
			case "PurchaseInstallmentsStrategy":
				if _, ok := strat.(strategy.PurchaseInstallmentsStrategy); !ok {
					t.Errorf("expected PurchaseInstallmentsStrategy, got %T", strat)
				}
			case "WithdrawalStrategy":
				if _, ok := strat.(strategy.WithdrawalStrategy); !ok {
					t.Errorf("expected WithdrawalStrategy, got %T", strat)
				}
			case "CreditVoucherStrategy":
				if _, ok := strat.(strategy.CreditVoucherStrategy); !ok {
					t.Errorf("expected CreditVoucherStrategy, got %T", strat)
				}
			}
		})
	}
}
