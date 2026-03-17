# transaction-processing

**Hot-path module** for the Spire modern platform. Synchronous, low-latency (<10ms internal) transaction processing. Gateway, Transactions, Risk & Fraud, and HSM & Crypto communicate in-process.

## Sub-domains

| Sub-domain | Description |
|---|---|
| **Gateway** | TCP listener, ISO 8583 parse, protocol normalization, idempotency, request shaping. |
| **Transactions** | Auth workflow orchestration: validation, enrichment, risk, routing, response. |
| **Risk & Fraud** | Real-time risk evaluation, rules, velocity checks (in-process). |
| **HSM & Crypto** | Hardware-backed crypto: PIN verification, MACing, tokenization, signing (in-process). |

## Tech stack

- **Language:** Go
- **Build:** `go.mod` (single module)
- **Database migrations:** golang-migrate (`migrations/`)
- **Container:** Docker (multi-stage build)
- **CI/CD:** GitHub Actions (`.github/workflows/`)

## Project structure

```
transaction-processing/
├── .github/workflows/            # CI: build, test, Docker push
├── cmd/                          # Application entry points
│   ├── server/                   # Main application bundle (default entry point)
│   │   └── main.go               # Composes or delegates to modules; single deployable
│   ├── iso-gateway/              # ISO Gateway module entry point
│   │   └── main.go
│   ├── payment/                  # Payment module entry point
│   │   └── main.go
│   ├── risk-fraud/               # Risk & Fraud module entry point
│   │   └── main.go
│   └── hsm-crypto/               # HSM & Crypto module entry point
│       └── main.go
├── internal/                     # Private application packages (not importable)
│   ├── gateway/                  # TCP listener, ISO 8583, request shaping
│   ├── transactions/             # authorization orchestration
│   ├── fraud/                    # risk & fraud evaluation
│   ├── crypto/                   # HSM, PIN, MAC, tokenization
│   ├── iso/                      # ISO 8583 message types and parsing
│   ├── config/                   # app configuration
│   └── middleware/               # Logging, auth, recovery
├── api/                          # OpenAPI specs, proto definitions
├── migrations/                   # DB migrations (golang-migrate)
├── pkg/                          # Shared, importable packages
│   ├── crypto/                   # AES-256-CBC, RSA-OAEP, hash, PKI
│   └── secretvault/              # Secret resolution (e.g. GCP Secret Manager)
├── go.mod                        # Go module definition
├── go.sum                        # Module checksums
├── Dockerfile                    # Container build
└── .gitignore                    # Git ignore rules
```

## Getting started

```bash
# Clone
git clone git@github.com:PayWithSpireInc/transaction-processing.git
cd transaction-processing

# Build
go build ./cmd/server/...

# Run
go run ./cmd/server/

# Run tests (with coverage)
go test ./... -cover

```
