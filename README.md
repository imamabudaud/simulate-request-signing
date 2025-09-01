# Substack PKI - Request Signing System

This project implements a PKI-based request signing system for secure third-party integrations, demonstrating authenticity, integrity, and trust establishment without shared secrets.

## Features

- **Authenticity**: Ensures only the owner of the private key can initiate requests
- **Integrity**: Mathematical properties ensure payload tampering is detected
- **Trust Establishment**: Uses asymmetric cryptography (public/private keys) instead of shared secrets

## Architecture

### Services

1. **service-dona** (Port 9000) - E-wallet service with topup API
2. **service-koperasi** (Port 8000) - Cooperative service for allowance transfers
3. **tooling** - Database management and simulation tools

### Database Schema

- `dona_partners` - Partner information and public keys
- `dona_members` - Member data and balances
- `dona_topup` - Topup transaction records
- `koperasi_members` - Cooperative member data

## Setup

### Prerequisites

- Go 1.24+
- Docker and Docker Compose
- PostgreSQL

### Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd substack-pki
```

2. Install Go dependencies:
```bash
go mod tidy
```

3. Start the database:
```bash
docker-compose up -d postgres
```

4. Reset the database schema:
```bash
cd tooling
go run main.go resetdb
```

5. Start the services:

In one terminal:
```bash
cd openapi-dona
go run main.go
```

In another terminal:
```bash
cd service-koperasi
go run main.go
```

## Usage

### Initialize Partner

```bash
curl -X POST http://localhost:9000/v1.0/simulation/init-partner
```

Returns partner credentials including private key for signing requests.

### Initialize Member

```bash
curl -X POST http://localhost:9000/v1.0/simulation/init-member \
  -H "Content-Type: application/json" \
  -d '{"phoneNumber": "6281200001234", "balance": 100000}'
```

### Topup Request

```bash
curl -X POST http://localhost:9000/v1.0/emoney/topup.htm \
  -H "Content-Type: application/json" \
  -H "X-PARTNER-ID: <partner_id>" \
  -H "X-SIGNATURE: <signature>" \
  -d '{
    "partnerReferenceNo": "REF123",
    "customerNumber": "6281200001234",
    "amount": {
      "value": 10000,
      "currency": "IDR"
    }
  }'
```

### Allowance Transfer

```bash
curl -X POST http://localhost:8000/allowance/transfer \
  -H "Content-Type: application/json" \
  -d '{"phoneNumber": "6281200001234"}'
```

## Simulation

Run the complete simulation:

```bash
cd tooling
go run main.go simulate 10
```

This will:
1. Initialize a partner
2. Create 10 members
3. Process allowance transfers
4. Stop when insufficient balance

## Security

- Uses RSA-2048 for asymmetric cryptography
- SHA-256 for hashing
- PKCS#8 format for private keys
- PEM encoding for key storage

## API Endpoints

### Dona Service (Port 9000)

- `POST /v1.0/emoney/topup.htm` - Topup API with deposit balance management
- `POST /v1.0/simulation/init-member` - Initialize member
- `POST /v1.0/simulation/init-partner` - Initialize partner
- `GET /v1.0/simulation/members` - List members
- `POST /v1.0/simulation/sign` - Validate signature

**Topup API Details:**
- Automatically reduces partner's deposit balance when processing requests
- Returns `4033814` response code if insufficient deposit balance
- Uses database transactions to ensure data consistency
- Validates signature before processing any topup request

### Koperasi Service (Port 8000)

- `POST /allowance/transfer` - Transfer allowance

## Environment Variables

Create a `.env` file:

```env
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=postgres
DB_NAME=substack_pki
DB_SSLMODE=disable

DONA_PORT=9000
KOPERASI_PORT=8000
```

## Development

The system is designed for integration testing without mocking. Services run independently and communicate via HTTP, with the database being reset between test runs.

## Testing curl

### Prerequisites
1. Start the database: `docker-compose up -d postgres`
2. Start the openapi-dona service: `cd openapi-dona && go run cmd/main.go`
3. The service will be available at `http://localhost:9000`

### API Endpoints

#### 1. Initialize Partner
Creates a new partner with RSA key pair and initial deposit balance.

```bash
curl -X POST http://localhost:9000/v1.0/simulation/init-partner \
  -H "Content-Type: application/json"
```
``

#### 2. Initialize Member
Creates a new member with phone number and initial balance.

```bash
curl -X POST http://localhost:9000/v1.0/simulation/init-member \
  -H "Content-Type: application/json" \
  -d '{
    "phoneNumber": "+6281234567890",
    "balance": 100000
  }'
```

#### 3. List All Members
Retrieves all registered members.

```bash
curl -X GET http://localhost:9000/v1.0/simulation/members
```

#### 4. List All Partners
Retrieves all registered partners.

```bash
curl -X GET http://localhost:9000/v1.0/simulation/partners
```

#### 5. Validate Signature
Tests signature verification using headers for authentication and request body for payload.

```bash
curl -X POST http://localhost:9000/v1.0/simulation/sign \
  -H "X-PARTNER-ID: your-partner-id" \
  -H "X-SIGNATURE: base64-encoded-signature" \
  -H "Content-Type: application/json" \
  -d '{"test": "data"}'
```

**Response:**
```json
{
  "valid": true
}
```

**Note:** This endpoint uses headers for X-PARTNER-ID and X-SIGNATURE, but the payload comes from the request body. The public key is automatically loaded from the database using the X-PARTNER-ID header.

#### 6. Topup (with Signature Validation)
Processes a topup request with signature verification.

**Step 1: Generate signature for the payload**
```bash
# First, create a test payload
PAYLOAD='{"partnerReferenceNo":"REF123","customerNumber":"+6281234567890","amount":{"value":50000,"currency":"IDR"}}'

# Generate signature using the private key from partner creation
# You'll need to use the private key returned from init-partner
PRIVATE_KEY="-----BEGIN PRIVATE KEY-----\n..."
SIGNATURE=$(echo -n "$PAYLOAD" | openssl dgst -sha256 -sign <(echo -e "$PRIVATE_KEY") | base64)
```

**Step 2: Make the topup request**
```bash
curl -X POST http://localhost:9000/v1.0/emoney/topup.htm \
  -H "Content-Type: application/json" \
  -H "X-PARTNER-ID: YOUR_PARTNER_ID" \
  -H "X-SIGNATURE: $SIGNATURE" \
  -d '{
    "partnerReferenceNo": "REF123",
    "customerNumber": "+6281234567890",
    "amount": {
      "value": 50000,
      "currency": "IDR"
    }
  }'
```

**Response (Success):**
```json
{
  "responseCode": "2003800",
  "message": "Success"
}
```

**Response (Insufficient Balance):**
```json
{
  "responseCode": "4033814",
  "message": "Insufficient deposit balance"
}
```

### Complete Testing Workflow

Here's a complete testing sequence:

```bash
# 1. Start services
docker-compose up -d postgres
cd openapi-dona && go run cmd/main.go

# 2. In another terminal, create a partner
PARTNER_RESPONSE=$(curl -s -X POST http://localhost:9000/v1.0/simulation/init-partner)
PARTNER_ID=$(echo $PARTNER_RESPONSE | jq -r '.partner_id')
PRIVATE_KEY=$(echo $PARTNER_RESPONSE | jq -r '.private_key')

echo "Partner ID: $PARTNER_ID"

# 3. Create a member
curl -X POST http://localhost:9000/v1.0/simulation/init-member \
  -H "Content-Type: application/json" \
  -d '{
    "phoneNumber": "+6281234567890",
    "balance": 100000
  }'

# 4. Test signature validation
PAYLOAD='{"test":"data"}'
SIGNATURE=$(echo -n "$PAYLOAD" | openssl dgst -sha256 -sign <(echo -e "$PRIVATE_KEY") | base64)

curl -X POST http://localhost:9000/v1.0/simulation/sign \
  -H "X-PARTNER-ID: $PARTNER_ID" \
  -H "X-SIGNATURE: $SIGNATURE" \
  -H "Content-Type: application/json" \
  -d "$PAYLOAD"

# 5. Test topup with signature
TOPUP_PAYLOAD='{"partnerReferenceNo":"REF123","customerNumber":"+6281234567890","amount":{"value":50000,"currency":"IDR"}}'
TOPUP_SIGNATURE=$(echo -n "$TOPUP_PAYLOAD" | openssl dgst -sha256 -sign <(echo -e "$PRIVATE_KEY") | base64)

curl -X POST http://localhost:9000/v1.0/emoney/topup.htm \
  -H "Content-Type: application/json" \
  -H "X-PARTNER-ID: $PARTNER_ID" \
  -H "X-SIGNATURE: $TOPUP_SIGNATURE" \
  -d "$TOPUP_PAYLOAD"

# 6. Check partner balance
curl -X GET http://localhost:9000/v1.0/simulation/partners | jq ".[] | select(.partner_id == \"$PARTNER_ID\")"
```

### Notes
- The service runs on port 9000 by default
- All endpoints are prefixed with `/v1.0/`
- Signature validation is required for the topup endpoint
- Partner ID and signature must be provided in headers for topup requests
- The database is automatically created when the service starts