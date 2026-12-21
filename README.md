# Transaction Processing Engine

A simplified payment switch authorization engine built in Go using only the standard library (`net/http`, `encoding/json`, `crypto/sha256`, `sync`).

## Design Highlights (Good to Know for Interviews)

- **Why `sync.RWMutex`?** Multiple `GET` requests (balance & history) can read concurrently, while `POST /api/transaction` acquires an exclusive write lock so the balance check, balance update, and transaction logging happen atomically without race conditions.
- **Why `int64` for money?** Floating-point numbers (`float64`) introduce binary rounding errors (e.g., `0.1 + 0.2 != 0.3`). Using `int64` keeps arithmetic exact.
- **Security:** PINs are hashed with SHA-256 (`HashPIN`), compared in constant time (`subtle.ConstantTimeCompare`), and never stored or logged in plaintext.

## Setup & Run

**Prerequisites:** Go 1.22+ installed.

1. Run the unit tests:
   ```bash
   go test -v ./...
   ```

2. Start the server (listens on `:8080`):
   ```bash
   go run .
   ```

### Pre-seeded Cards

| Card Number | Holder | PIN | Balance | Status |
| :--- | :--- | :--- | :--- | :--- |
| `4123456789012345` | John Doe | `1234` | `1000` | `ACTIVE` |
| `4123456789019999` | Jane Smith | `5678` | `500` | `BLOCKED` |

## API Examples (`curl`)

### 1. Withdraw (Success)
```bash
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":200}'
```
Response:
```json
{"status":"SUCCESS","respCode":"00","balance":800}
```

### 2. Topup (Success)
```bash
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":"1234","type":"topup","amount":500}'
```

### 3. Invalid PIN
```bash
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":"9999","type":"withdraw","amount":100}'
```
Response:
```json
{"status":"FAILED","respCode":"06","message":"Invalid PIN"}
```

### 4. Insufficient Balance
```bash
curl -X POST http://localhost:8080/api/transaction \
  -H "Content-Type: application/json" \
  -d '{"cardNumber":"4123456789012345","pin":"1234","type":"withdraw","amount":99999}'
```
Response:
```json
{"status":"FAILED","respCode":"99","message":"Insufficient balance"}
```

### 5. Get Balance
```bash
curl http://localhost:8080/api/card/balance/4123456789012345
```

### 6. Get Transaction History
```bash
curl http://localhost:8080/api/card/transactions/4123456789012345
```

## Postman

Import [`postman_collection.json`](./postman_collection.json) into Postman to test all endpoints and failure scenarios.
