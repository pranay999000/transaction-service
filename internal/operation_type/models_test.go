package operation_type_test

import (
	"testing"

	"github.com/pranay999000/transactions-api/internal/operation_type"
)

// Test that GetStrategy works correctly with map lookup
func TestGetStrategy_MapLookup(t *testing.T) {
	tests := []struct {
		name     string
		opTypeID operation_type.OperationTypeID
		wantNil  bool
	}{
		{"Valid: NormalPurchase", operation_type.NormalPurchase, false},
		{"Valid: PurchaseInstallments", operation_type.PurchaseInstallments, false},
		{"Valid: Withdrawal", operation_type.Withdrawal, false},
		{"Valid: CreditVoucher", operation_type.CreditVoucher, false},
		{"Invalid: Unknown ID", operation_type.OperationTypeID(999), true}, // Returns nil for unknown IDs
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			strategy := operation_type.GetStrategy(tt.opTypeID)
			if strategy == nil && !tt.wantNil {
				t.Errorf("GetStrategy(%d) returned nil, want strategy", tt.opTypeID)
			}
			if strategy != nil && tt.wantNil {
				t.Errorf("GetStrategy(%d) returned strategy, want nil", tt.opTypeID)
			}
		})
	}
}

// Test GetOperationType map lookup
func TestGetOperationType(t *testing.T) {
	tests := []struct {
		name     string
		opTypeID operation_type.OperationTypeID
		wantNil  bool
		wantDesc string
	}{
		{
			name:     "Valid: NormalPurchase",
			opTypeID: operation_type.NormalPurchase,
			wantNil:  false,
			wantDesc: "Normal Purchase",
		},
		{
			name:     "Valid: CreditVoucher",
			opTypeID: operation_type.CreditVoucher,
			wantNil:  false,
			wantDesc: "Credit Voucher",
		},
		{
			name:     "Invalid: Unknown ID",
			opTypeID: operation_type.OperationTypeID(999),
			wantNil:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			opType := operation_type.GetOperationType(tt.opTypeID)
			if opType == nil && !tt.wantNil {
				t.Errorf("GetOperationType(%d) returned nil, want operation type", tt.opTypeID)
			}
			if opType != nil && tt.wantNil {
				t.Errorf("GetOperationType(%d) returned operation type, want nil", tt.opTypeID)
			}
			if opType != nil && !tt.wantNil && opType.Description != tt.wantDesc {
				t.Errorf("GetOperationType(%d).Description = %s, want %s", tt.opTypeID, opType.Description, tt.wantDesc)
			}
		})
	}
}

// Test GetAllOperationTypes returns all types
func TestGetAllOperationTypes(t *testing.T) {
	types := operation_type.GetAllOperationTypes()

	if len(types) != 4 {
		t.Errorf("GetAllOperationTypes() returned %d types, want 4", len(types))
	}

	// Verify all expected IDs are present
	expectedIDs := map[operation_type.OperationTypeID]bool{
		operation_type.NormalPurchase:       false,
		operation_type.PurchaseInstallments: false,
		operation_type.Withdrawal:           false,
		operation_type.CreditVoucher:        false,
	}

	for _, opType := range types {
		if _, exists := expectedIDs[opType.ID]; exists {
			expectedIDs[opType.ID] = true
		}
	}

	for id, found := range expectedIDs {
		if !found {
			t.Errorf("GetAllOperationTypes() missing operation type ID %d", id)
		}
	}
}

// Benchmark map lookup vs switch statement
func BenchmarkGetStrategy_MapLookup(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = operation_type.GetStrategy(operation_type.NormalPurchase)
	}
}

func BenchmarkGetOperationType_MapLookup(b *testing.B) {
	for i := 0; i < b.N; i++ {
		_ = operation_type.GetOperationType(operation_type.CreditVoucher)
	}
}

// Test that SeedOperationTypes still works (backward compatibility)
func TestSeedOperationTypes_BackwardCompatibility(t *testing.T) {
	types := operation_type.SeedOperationTypes()

	if len(types) != 4 {
		t.Errorf("SeedOperationTypes() returned %d types, want 4", len(types))
	}

	// Should return same data as GetAllOperationTypes
	allTypes := operation_type.GetAllOperationTypes()
	if len(types) != len(allTypes) {
		t.Errorf("SeedOperationTypes() and GetAllOperationTypes() returned different lengths")
	}
}
