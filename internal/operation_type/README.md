# Operation Type Strategies

This package uses the **Strategy Pattern** with **map-based lookups** where each operation type has its own dedicated strategy that defines how amounts are transformed.

## Architecture

### Map-Based Design

Instead of using switch statements or arrays, we use **two maps** for O(1) constant-time lookups:

1. **`strategyMap`** - Maps operation type IDs to their strategies
2. **`operationTypesMap`** - Maps operation type IDs to complete operation type data

```go
var strategyMap = map[OperationTypeID]strategy.AmountStrategy{
    NormalPurchase:       strategy.NormalPurchaseStrategy{},
    PurchaseInstallments: strategy.PurchaseInstallmentsStrategy{},
    Withdrawal:           strategy.WithdrawalStrategy{},
    CreditVoucher:        strategy.CreditVoucherStrategy{},
}
```

### Performance

Benchmark results show excellent performance:
- **GetStrategy**: 1.247 ns/op with 0 allocations
- **GetOperationType**: 2.076 ns/op with 0 allocations

Maps provide O(1) lookup time regardless of the number of operation types, making them more scalable than switch statements.

## How It Works

Each operation type has an associated `AmountStrategy` that defines how the input amount should be transformed before being stored.

```go
type AmountStrategy interface {
    Transform(amount float64) float64
}
```

## Available Functions

### GetStrategy(opTypeID) → AmountStrategy
Returns the strategy for a given operation type ID. Returns a no-op strategy if not found.

```go
strategy := operation_type.GetStrategy(operation_type.NormalPurchase)
amount := strategy.Transform(100.0)  // Returns -100.0
```

### GetOperationType(opTypeID) → *OperationType
Returns the complete operation type for a given ID. Returns nil if not found.

```go
opType := operation_type.GetOperationType(operation_type.CreditVoucher)
if opType != nil {
    fmt.Println(opType.Description)  // "Credit Voucher"
}
```

### GetAllOperationTypes() → []OperationType
Returns all operation types as a slice.

```go
types := operation_type.GetAllOperationTypes()
for _, opType := range types {
    fmt.Printf("%d: %s\n", opType.ID, opType.Description)
}
```

## Operation-Specific Strategies

### 1. NormalPurchaseStrategy
Transforms amounts to negative (purchases deduct from balance).

```go
strategy := strategy.NormalPurchaseStrategy{}
result := strategy.Transform(100.0)  // Returns -100.0
```

### 2. PurchaseInstallmentsStrategy
Transforms amounts to negative (installment purchases deduct from balance).

```go
strategy := strategy.PurchaseInstallmentsStrategy{}
result := strategy.Transform(150.0)  // Returns -150.0
```

### 3. WithdrawalStrategy
Transforms amounts to negative (withdrawals deduct from balance).

```go
strategy := strategy.WithdrawalStrategy{}
result := strategy.Transform(50.0)   // Returns -50.0
```

### 4. CreditVoucherStrategy
Ensures amounts are positive (credits add to balance).

```go
strategy := strategy.CreditVoucherStrategy{}
result := strategy.Transform(-50.0)  // Returns 50.0
result := strategy.Transform(50.0)   // Returns 50.0
```

### 5. MultiplyStrategy (Generic)
Multiplies the amount by a configurable factor. Use this for custom operations.

```go
// Example: 2% cashback
strategy := strategy.MultiplyStrategy{Factor: 0.02}
result := strategy.Transform(1000.0)  // Returns 20.0

// Example: Triple points
strategy := strategy.MultiplyStrategy{Factor: 3.0}
result := strategy.Transform(100.0)   // Returns 300.0
```

## Adding a New Operation Type

### Step 1: Define the Constant

```go
const (
    // ... existing operation types
    Cashback OperationTypeID = 5
)
```

### Step 2: Create the Strategy (in strategy/ folder)

```go
// internal/operation_type/strategy/cashback.go
package strategy

type CashbackStrategy struct{}

func (s CashbackStrategy) Transform(amount float64) float64 {
    return amount * 0.02  // Return 2% of amount
}
```

### Step 3: Add to Maps

```go
// Add to strategyMap
var strategyMap = map[OperationTypeID]strategy.AmountStrategy{
    // ... existing entries
    Cashback: strategy.CashbackStrategy{},
}

// Add to operationTypesMap
var operationTypesMap = map[OperationTypeID]OperationType{
    // ... existing entries
    Cashback: {
        ID:          Cashback,
        Description: "2% Cashback",
        Strategy:    strategy.CashbackStrategy{},
    },
}
```

### That's it! No switch statements to update.

The new operation type is automatically available through:
- `GetStrategy(Cashback)` - Returns the strategy
- `GetOperationType(Cashback)` - Returns the operation type
- `GetAllOperationTypes()` - Includes the new type

## Benefits of Map-Based Approach

1. **Performance**: O(1) constant-time lookups
2. **Simplicity**: No switch statements to maintain
3. **Scalability**: Performance doesn't degrade with more operation types
4. **Type Safety**: Compile-time safety with map keys
5. **Single Source of Truth**: All operation types defined in one place
6. **Easy to Extend**: Just add entries to the maps

## Current Strategy Mapping

| Operation Type | Strategy | Behavior |
|----------------|----------|----------|
| Normal Purchase (1) | `NormalPurchaseStrategy` | Makes amount negative |
| Purchase Installments (2) | `PurchaseInstallmentsStrategy` | Makes amount negative |
| Withdrawal (3) | `WithdrawalStrategy` | Makes amount negative |
| Credit Voucher (4) | `CreditVoucherStrategy` | Makes amount positive |

## Usage in Repository

The repository automatically applies the strategy when creating transactions:

```go
func (r *inMemoryRepository) Create(
    accountID int,
    opTypeID operation_type.OperationTypeID,
    amount float64,
) (*Transaction, error) {
    // Get the appropriate strategy (O(1) map lookup)
    strategy := operation_type.GetStrategy(opTypeID)

    // Transform the amount using the strategy
    amount = strategy.Transform(amount)

    // Create transaction with transformed amount
    tx := &Transaction{
        TransactionID:   r.nextID,
        AccountID:       accountID,
        OperationTypeID: opTypeID,
        Amount:          amount,
        EventDate:       time.Now().UTC(),
    }
    // ...
}
```

No need to modify the repository when adding new operation types!

## Design Philosophy

Instead of having generic "NegateStrategy" or "PositiveStrategy" classes, we have operation-specific strategies like `NormalPurchaseStrategy` and `CreditVoucherStrategy`. This approach:

- Makes the code more self-documenting
- Allows each operation to have unique behavior in the future
- Follows Domain-Driven Design principles
- Makes it easier to understand what each operation does
- Uses maps for O(1) lookups instead of O(n) switch statements
