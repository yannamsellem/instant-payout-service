# Instant Payout Service (Système d'Indemnisation Instantané)

This Go microservice is responsible for orchestrating and ensuring the absolute reliability of immediate customer compensation (instant payouts via bank transfer). 

Inspired by warranty extension platforms like Evy, the service orchestrates transactional state updates, performs automated fraud detection, and interfaces with potentially unstable third-party banking APIs. It is engineered to be **idempotent, resilient, and concurrent-safe** under senior-level system design expectations.

---

## 🚀 Key Business Case & Core Workflow

When a customer files a product claim (e.g., a broken smartphone screen) and it is approved, this microservice handles the payout process securely and asynchronously:

1. **REST Request**: The client requests a payout via `POST /api/v1/payouts`.
2. **Idempotency Hash**: The system computes a SHA-256 hash (`ClaimId`) from request parameters to ensure zero duplicate payouts.
3. **Database Register**: The payout is saved in PostgreSQL as `PENDING`.
4. **Asynchronous Orchestration**: A Temporal Workflow is triggered using `ClaimId` as the unique `WorkflowID`.
5. **Worker Execution Steps**:
   - **Fraud Check**: Calls a simulated internal validation service to check if the user is blacklisted.
   - **Processing Transition**: Database status is transitioned to `PROCESSING`.
   - **Bank Transfer Execution**: A simulated, unstable external banking API is invoked.
   - **DB Resolution**: On success or fatal error, the status transitions to `SUCCESS` or `FAILED`.

---

## 🛠️ Technology Stack

* **Language**: Go 1.26.2 (Vanilla, standard libraries where possible).
* **Database**: PostgreSQL (GORM ORM for schema migration and transactions).
* **Workflow Orchestration**: Temporal.io (guarantees transaction states and distributed event sourcing).
* **CLI Engine**: `github.com/urfave/cli/v3` (for structured, type-safe subcommand parameters and environment mappings).

---

## 📐 Architecture Layout (DDD & Clean Architecture)

The codebase strictly separates core business rules from external technologies, organized into the following layers:

```
├── cmd
│   └── main.go                  # CLI entry point (Server / Worker bootstrapper)
├── internal
│   ├── domain                   # Pure Domain: Entities, value objects & interfaces (no outer imports)
│   │   ├── payment_provider.go  # PaymentProvider interface
│   │   ├── payout.go            # Payout domain entity (GORM annotated)
│   │   ├── payout_repository.go # Repository interface definition
│   │   └── status.go            # PayoutStatus (PENDING, PROCESSING, SUCCESS, FAILED)
│   ├── application              # Application logic: Coordinates use cases and sagas
│   │   ├── payout.go            # PayoutUseCase handling db inserts & workflow dispatching
│   │   └── workflow
│   │       └── payout_workflow.go # Temporal Workflow orchestrating activities
│   ├── infrastructure           # Adapters & Implementations: Database, external APIs, workers
│   │   ├── db
│   │   │   └── gorm_payout_repository.go # PostgreSQL GORM implementation
│   │   ├── payment
│   │   │   └── bank_provider.go # Simulated unstable bank client (30% transient failures)
│   │   └── temporal
│   │       └── activities.go    # Concrete implementations of Temporal activities (Fraud check, DB update)
│   ├── interface
│   │   └── http
│   │       └── handler.go       # REST Controllers: Path param and native route matching (Go 1.22+)
│   └── utils
│       └── hash.go              # Crypto SHA-256 hashing utility
```

---

## 🎯 Advanced System Design Attributes

### 🛡️ 1. Distributed Idempotency
To prevent duplicate payouts under network failures or repeated client requests:
* **Database Level**: The database uses `ClaimId` (deterministic SHA-256) as its Primary Key. GORM blocks duplicate insertion, immediately returning the registered record on repeat calls.
* **Orchestration Level**: The Temporal `WorkflowID` is set to `ClaimId`. Temporal enforces that only one execution runs for any given Workflow ID, making concurrent race conditions physically impossible.
* **API Level**: The `ClaimId` is passed directly to the external third-party banking API as the transaction's idempotency key.

### 🔄 2. Fault Tolerance & Resilient Retries
The banking API is simulated with a 30% transient network drop rate:
* **Exponential Backoff**: Activities utilize custom Temporal retry policies with exponential backoff (initial interval: `1s`, maximum: `10s`, maximum attempts: `5`).
* **Intelligent Error Handling**: 
  - **Retryable Errors (`5xx`)**: Server errors trigger backoff retries automatically.
  - **Fatal Errors (`4xx`)**: Client-side errors (e.g. invalid IBAN, blacklisted fraud checks) abort execution immediately without wasting resources on retries.

### 🛑 3. Signal-Based Graceful Shutdown
Both the HTTP server and the Temporal worker capture system signals (`SIGINT`, `SIGTERM`):
* **HTTP Server**: Gracefully drains in-flight requests and shuts down within a 5-second timeout window.
* **Temporal Worker**: Leverages native `w.Run(tempWorker.InterruptCh())` to halt polling and finish in-flight workflow tasks before exiting cleanly.

---

## 📋 REST API Specifications

### 1. Request Payout
* **Endpoint**: `POST /api/v1/payouts`
* **Request Body (JSON)**:
```json
{
  "user_id": "usr_2002",
  "amount_cents": 2500,
  "currency": "EUR",
  "destination": "FR761234567890"
}
```
* **Response (`202 Accepted`)**:
```json
{
  "claim_id": "b3ecfb2ecf4b8cfc8d41e7f6f1c4e7c0cd364bb21a4f0b2fcf79db6a0664cd13",
  "user_id": "usr_2002",
  "amount_cents": 2500,
  "currency": "EUR",
  "destination": "FR761234567890",
  "status": "PENDING"
}
```

### 2. Get Payout Status
* **Endpoint**: `GET /api/v1/payouts/{id}`
* **Response (`200 OK`)**:
```json
{
  "claim_id": "b3ecfb2ecf4b8cfc8d41e7f6f1c4e7c0cd364bb21a4f0b2fcf79db6a0664cd13",
  "user_id": "usr_2002",
  "amount_cents": 2500,
  "currency": "EUR",
  "destination": "FR761234567890",
  "status": "SUCCESS"
}
```

---

## 🚀 Running the Local Stack

### Step 1: Start Containers
Spin up PostgreSQL, Temporal Core Server, and the Temporal Web UI:
```bash
docker-compose up -d
```
Verify they are running, and open the Temporal Admin Panel at `http://localhost:8080`.

### Step 2: Build the CLI Application
Compile the Go subcommands cleanly:
```bash
go build -o bin/cli ./cmd
```

### Step 3: Run the Temporal Worker
Start the background worker in a separate terminal:
```bash
./bin/cli worker run
```

### Step 4: Run the API Server
Start the HTTP API server in another terminal:
```bash
./bin/cli server run
```
*(By default, this connects GORM to host port `5433` and launches the REST endpoints on port `8080`. Customize flags via `./bin/cli server run --help` or environment variables like `PORT`).*

---

## 🧪 Demonstration & Manual Scenarios

### Test A: The Happy Payout Path
Trigger a valid payout:
```bash
curl -X POST http://localhost:8080/api/v1/payouts \
  -H "Content-Type: application/json" \
  -d '{"user_id":"usr_2002", "amount_cents":2500, "currency":"EUR", "destination":"FR761234567890"}'
```
Inspect logs in your worker's terminal to observe the transient retry backoffs, then poll the status endpoint to verify its transition from `PENDING` to `SUCCESS`:
```bash
curl http://localhost:8080/api/v1/payouts/b3ecfb2ecf4b8cfc8d41e7f6f1c4e7c0cd364bb21a4f0b2fcf79db6a0664cd13
```

### Test B: Double Submit (Idempotency)
Re-submit the exact same payload above. The API server instantly returns the existing DB record, blocking redundant workflow dispatches.

### Test C: Fraud Block (Fatal Abort)
Trigger a claim with user `blacklist-user`:
```bash
curl -X POST http://localhost:8080/api/v1/payouts \
  -H "Content-Type: application/json" \
  -d '{"user_id":"blacklist-user", "amount_cents":3000, "currency":"EUR", "destination":"FR761234567890"}'
```
Observe the workflow terminating immediately with status `FAILED` in the database, demonstrating intelligent validation rules.
