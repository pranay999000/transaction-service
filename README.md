# Transactions API

A RESTful API built in **Go** (stdlib only, no external dependencies) that manages cardholder accounts and financial transactions.

---

Architecture Documentation

## Project Structure

This project follows a **feature-based architecture** where code is organized by business domain rather than technical layers.

```
transactions-api/
├── cmd/
│   └── api/
│       └── main.go              # Application entry point
├── internal/
│   ├── account/                 # Account feature
│   │   ├── handler.go          # HTTP handlers
│   │   ├── service.go          # Business logic
│   │   ├── repository.go       # Data access
│   │   └── models.go           # Domain models
│   │
│   ├── transaction/            # Transaction feature
│   │   ├── handler.go
│   │   ├── service.go
│   │   ├── repository.go
│   │   └── models.go
│   │
│   ├── operation_type/         # Operation type feature
│   │   ├── models.go           # Domain models + GetStrategy()
│   │   ├── repository.go
│   │   └── strategy/           # ⭐ Strategy Pattern
│   │       ├── strategy.go               # Interface
│   │       ├── normal_purchase.go        # Specific strategies
│   │       ├── purchase_installments.go
│   │       ├── withdrawal.go
│   │       ├── credit_voucher.go
│   │       └── multiply.go               # Generic strategy
│   │
│   └── http/                   # HTTP utilities
│       ├── errors.go           # Domain errors
│       └── router.go           # Router registration
│
└── pkg/
    └── response/               # HTTP response helpers
```

## Design Patterns

### 1. Feature-Based Architecture

**Benefits:**
- Code locality: All related code is co-located
- Clear boundaries: Each feature is self-contained
- Easier testing: Tests are organized by feature
- Better scalability: Easy to extract features into microservices

**Structure per feature:**
```
feature/
├── handler.go      # HTTP layer
├── service.go      # Business logic layer
├── repository.go   # Data access layer
└── models.go       # Domain models
```

### 2. Strategy Pattern (Operation Type Strategies)

Located in `internal/operation_type/strategy/`, this pattern allows different amount transformations based on operation types.

**Interface:**
```go
type AmountStrategy interface {
    Transform(amount float64) float64
}
```

**Current Strategies:**

| Strategy | File | Purpose | Example |
|----------|------|---------|---------|
| NormalPurchaseStrategy | `normal_purchase.go` | Debit (negative) | 100 → -100 |
| PurchaseInstallmentsStrategy | `purchase_installments.go` | Debit (negative) | 150 → -150 |
| WithdrawalStrategy | `withdrawal.go` | Debit (negative) | 50 → -50 |
| CreditVoucherStrategy | `credit_voucher.go` | Credit (positive) | -100 → 100 |
| MultiplyStrategy | `multiply.go` | Generic multiplier | 100 × 0.02 = 2 |

**Benefits:**
- Open/Closed Principle: Easy to add new strategies
- Single Responsibility: Each strategy handles one transformation
- Domain-Driven Design: Operation-specific strategies
- Testability: Strategies are independently testable

**Adding a new strategy:**

Option 1 - Dedicated strategy:
```go
// strategy/cashback.go
type CashbackStrategy struct{}

func (s CashbackStrategy) Transform(amount float64) float64 {
    return amount * 0.02
}
```

Option 2 - Reuse generic:
```go
case BonusPoints:
    return strategy.MultiplyStrategy{Factor: 3.0}
```

### 3. Dependency Injection

Dependencies flow from `main.go` through constructor functions:

```go
// Repositories
accountRepo := account.NewInMemoryRepository()

// Services (injected with repositories)
accountSvc := account.NewService(accountRepo)

// Handlers (injected with services)
accountHandler := account.NewHandler(accountSvc)
```

**Benefits:**
- Testability: Easy to inject mocks
- Flexibility: Easy to swap implementations
- Clarity: Dependencies are explicit

### 4. Repository Pattern

Each feature has a Repository interface that abstracts data access:

```go
type Repository interface {
    Create(...) (*Model, error)
    FindByID(id int) (*Model, error)
}
```

**Current Implementation:** In-memory (maps)
**Future Options:** PostgreSQL, MySQL, MongoDB, etc.

### 5. Router Registration Pattern

Handlers implement the `RouteRegistrar` interface:

```go
type RouteRegistrar interface {
    RegisterRoutes(mux *http.ServeMux)
}
```

**Flow:**
1. `httputil.Register(handler)` - Collects route registration functions
2. `httputil.NewRouter()` - Creates mux and executes all registrations
3. Routes are registered in one place

**Benefits:**
- Centralized route management
- Type-safe handler registration
- Easy to see all routes at once

## Layers

### 1. Handler Layer (`handler.go`)
- HTTP request/response handling
- Request validation
- Error mapping to HTTP status codes
- Calls service layer

### 2. Service Layer (`service.go`)
- Business logic
- Validation rules
- Orchestrates repositories
- Transaction boundaries (if needed)

### 3. Repository Layer (`repository.go`)
- Data access abstraction
- CRUD operations
- Query logic
- No business logic

### 4. Domain Layer (`models.go`)
- Domain models (structs)
- Value objects
- Domain constants
- No dependencies on other layers

## Error Handling

All domain errors are defined in `internal/http/errors.go`:

```go
var (
    ErrAccountNotFound      = errors.New("account not found")
    ErrAccountAlreadyExists = errors.New("account with this document number already exists")
    ErrInvalidOperationType = errors.New("invalid operation type")
    ErrInvalidAmount        = errors.New("amount must be greater than zero")
    ErrEmptyDocumentNumber  = errors.New("document number cannot be empty")
)
```

Handlers map these to appropriate HTTP status codes using `errors.Is()`.

## Testing Strategy

### Unit Tests
- Service layer: Business logic testing
- Repository layer: Data access testing
- Strategy layer: Transformation logic testing

### Test Organization
Tests are co-located with the code they test:
```
account/
├── service.go
├── service_test.go
├── repository.go
└── repository_test.go
```

### Coverage
- Account: 40%
- Operation Type: 94.7%
- Transaction: 62.8%

## API Endpoints

| Method | Path | Handler | Description |
|--------|------|---------|-------------|
| POST | `/accounts` | `account.CreateAccount` | Create new account |
| GET | `/accounts/{accountId}` | `account.GetAccount` | Get account by ID |
| POST | `/transactions` | `transaction.CreateTransaction` | Create transaction |

## Key Design Decisions

### Why Feature-Based over Layer-Based?
- **Scalability**: Easier to extract features into microservices
- **Team Organization**: Teams can own entire features
- **Code Locality**: All related code is in one place
- **Reduced Coupling**: Features are self-contained

### Why Strategy Pattern for Operation Types?
- **Extensibility**: Easy to add new operation types without modifying existing code
- **Domain Clarity**: Each operation has a clear, dedicated strategy
- **Flexibility**: Support for complex transformations (multiply, round, etc.)
- **Maintainability**: Avoids complex if/else chains

### Why Separate Strategy Folder?
- **Organization**: Clear separation of concerns
- **Scalability**: Easy to add many strategies without cluttering
- **Discoverability**: All strategies in one place
- **Clean Imports**: `strategy.NormalPurchaseStrategy{}`

## Future Improvements

1. **Database Integration**
   - Replace in-memory repositories with PostgreSQL
   - Add database migrations

2. **Validation Layer**
   - Add request validators using a library (e.g., validator)
   - Centralize validation logic

3. **Middleware**
   - Add logging middleware
   - Add authentication/authorization
   - Add rate limiting

4. **API Documentation**
   - Add OpenAPI/Swagger documentation
   - Generate from code comments

5. **Event Sourcing**
   - Track all transaction events
   - Enable audit trails
   - Support event replay

## Running the Application

```bash
# Build
go build ./cmd/api

# Run
./api

# Test
go test ./...

# Test with coverage
go test ./... -cover
```

## Development Guidelines

1. **Adding a New Feature:**
   - Create a new directory under `internal/`
   - Follow the handler → service → repository → models structure
   - Implement `RouteRegistrar` interface in handler
   - Register in `main.go`

2. **Adding a New Operation Type:**
   - Add constant in `operation_type/models.go`
   - Create strategy in `operation_type/strategy/`
   - Update `GetStrategy()` function
   - Update `SeedOperationTypes()`
   - Add tests

3. **Code Style:**
   - Follow Go conventions
   - Keep functions small and focused
   - Write tests for new code
   - Document exported types and functions


---

## Operation Types

| ID | Description              | Amount sign |
|----|--------------------------|-------------|
| 1  | Normal Purchase          | Negative    |
| 2  | Purchase with installments | Negative  |
| 3  | Withdrawal               | Negative    |
| 4  | Credit Voucher           | Positive    |

---

## Endpoints

### Create Account
```
POST /accounts
Content-Type: application/json

{
  "document_number": "12345678900"
}
```
**Response 201**
```json
{
  "account_id": 1,
  "document_number": "12345678900"
}
```

---

### Get Account
```
GET /accounts/{accountId}
```
**Response 200**
```json
{
  "account_id": 1,
  "document_number": "12345678900"
}
```

---

### Create Transaction
```
POST /transactions
Content-Type: application/json

{
  "account_id": 1,
  "operation_type_id": 4,
  "amount": 123.45
}
```
**Response 201**
```json
{
  "transaction_id": 1,
  "account_id": 1,
  "operation_type_id": 4,
  "amount": 123.45,
  "event_date": "2024-01-05T09:34:18Z"
}
```

> Always pass a **positive** `amount`. The API automatically applies the correct sign based on the operation type.

---

## Running the API

### Prerequisites
- Go 1.22+ **or** Docker + Docker Compose

### Option 1 — Go locally (fastest)

```bash
./run          # starts on :8080
./run build    # compile binary to ./bin/
./run test     # run all unit tests (with race detector)
```

### Option 2 — Docker

```bash
./run docker   # builds image & starts container on :8080
./run down     # tear down + delete the built image
./run stop     # tear down only (keeps the image)
```

You can override Docker naming with `IMAGE_NAME` (default: `transactions-api:local`) and `CONTAINER_NAME` (default: `transactions-api-api`).

### Custom port

```bash
PORT=9090 ./run
```

---

## Running Tests

```bash
./run test
# or directly:
go test -race -v ./...
```

Tests cover repository, service, and domain layers including:
- Sign convention enforcement for all operation types
- Duplicate document number rejection
- Account-not-found propagation
- Invalid amount / operation type validation

---

## Example cURL Session

```bash
# 1. Create an account
curl -s -X POST http://localhost:8080/accounts \
  -H "Content-Type: application/json" \
  -d '{"document_number":"12345678900"}' | jq

# 2. Get the account
curl -s http://localhost:8080/accounts/1 | jq

# 3. Create a purchase (will be stored as -50.0)
curl -s -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d '{"account_id":1,"operation_type_id":1,"amount":50.0}' | jq

# 4. Create a credit voucher (will be stored as +60.0)
curl -s -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d '{"account_id":1,"operation_type_id":4,"amount":60.0}' | jq
```

---

## Design Decisions

| Decision | Rationale |
|----------|-----------|
| Stdlib only (`net/http`) | Zero external deps, runs on any Go 1.22+ environment |
| Go 1.22 `ServeMux` with method+path patterns | Native routing without a framework |
| `sync.RWMutex` in repos | Safe for concurrent requests |
| Interfaces for every layer | Enables easy mocking/testing and future DB swap |
| Sentinel errors in `domain` | Handlers map domain errors to HTTP status codes cleanly |
| `scratch` Docker base image | Minimal attack surface, ~6 MB image |
