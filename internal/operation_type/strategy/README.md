# Amount Transformation Strategies

This package contains all the strategies for transforming transaction amounts based on operation types.

## Structure

```
strategy/
├── strategy.go                  # AmountStrategy interface
├── normal_purchase.go           # NormalPurchaseStrategy
├── purchase_installments.go    # PurchaseInstallmentsStrategy
├── withdrawal.go                # WithdrawalStrategy
├── credit_voucher.go            # CreditVoucherStrategy
└── multiply.go                  # MultiplyStrategy (generic)
```

## The AmountStrategy Interface

All strategies must implement this interface:

```go
type AmountStrategy interface {
    Transform(amount float64) float64
}
```

## Available Strategies

### Debit Strategies (Make Amounts Negative)

1. **NormalPurchaseStrategy** (`normal_purchase.go`)
   - Converts positive amounts to negative
   - Used for regular purchase transactions

2. **PurchaseInstallmentsStrategy** (`purchase_installments.go`)
   - Converts positive amounts to negative
   - Used for installment purchase transactions

3. **WithdrawalStrategy** (`withdrawal.go`)
   - Converts positive amounts to negative
   - Used for withdrawal transactions

### Credit Strategies (Make Amounts Positive)

4. **CreditVoucherStrategy** (`credit_voucher.go`)
   - Ensures amounts are positive
   - Used for credit voucher transactions

### Generic Strategies

5. **MultiplyStrategy** (`multiply.go`)
   - Multiplies amount by a configurable factor
   - Reusable for various custom operations (cashback, bonuses, fees, etc.)

## Adding a New Strategy

### Option 1: Create a Dedicated Strategy

For operation-specific logic, create a new file:

```go
// internal/operation_type/strategy/cashback.go
package strategy

// CashbackStrategy returns 2% of the transaction amount
type CashbackStrategy struct{}

func (s CashbackStrategy) Transform(amount float64) float64 {
    return amount * 0.02
}
```

Then register it in `models.go`:

```go
case Cashback:
    return strategy.CashbackStrategy{}
```

### Option 2: Reuse MultiplyStrategy

For simple multipliers, reuse the generic strategy:

```go
case BonusPoints:
    return strategy.MultiplyStrategy{Factor: 3.0}
```

## Design Principles

1. **Single Responsibility**: Each strategy file handles one transformation type
2. **Separation of Concerns**: Strategy logic is isolated from domain models
3. **Open/Closed**: Easy to add new strategies without modifying existing ones
4. **Clean Organization**: Each strategy in its own file for better maintainability

## Usage Example

```go
import "github.com/pranay999000/transactions-api/internal/operation_type/strategy"

// Get a strategy
s := strategy.NormalPurchaseStrategy{}

// Transform an amount
result := s.Transform(100.0)  // Returns -100.0
```

## When to Create a New File vs Reuse

**Create a new file when:**
- The operation has unique business logic
- The transformation is complex or may evolve
- You want clear traceability for a specific operation type

**Reuse MultiplyStrategy when:**
- The operation is just a simple multiplication
- The logic is unlikely to change
- You want to keep things simple

## Testing

All strategies should be tested in `strategy_example_test.go` at the parent level to ensure they work correctly with the operation type system.
