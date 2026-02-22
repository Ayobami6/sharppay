# Sharppay Backend

Sharppay is a production-ready fintech backend built with Go, Gin, and SQLite. It features user authentication, a digital wallet system with unique virtual account numbers, and atomic ledger-based transactions.

## Features

- **Authentication**: JWT-based (Access + Refresh tokens).
- **Wallet System**: Automatic wallet creation on registration, real-time balance management.
- **Funding**: Simulated wallet funding via virtual account numbers.
- **Transfers**: Atomic wallet-to-wallet transfers using user tags (@example) and simulated external bank transfers.
- **Ledger**: Double-entry style transaction recording for auditability.
- **Logging**: Structured logging using Uber's Zap logger to `app.log`.

## Setup Instructions

### Prerequisites

- Go 1.23+
- SQLite3

### Installation

1.  **Clone the repository**:
    ```bash
    cd sharppay
    ```

2.  **Install dependencies**:
    ```bash
    go mod tidy
    ```

3.  **Configure environment**:
    ```bash
    cp .env.example .env
    ```
    *Edit `.env` to set your `JWT_SECRET`.*

4.  **Run the application**:
    ```bash
    go run cmd/main.go
    ```

## API Documentation

### Authentication
- `POST /api/v1/auth/register`: Register a new user.
- `POST /api/v1/auth/login`: Login and receive JWT tokens.

### Wallet (Protected)
- `GET /api/v1/wallet/details`: Get current wallet balance and account number.
- `POST /api/v1/wallet/fund`: Fund the wallet (Simulated).

### Transfers (Protected)
- `POST /api/v1/transfer/tag`: Transfer to another user using their tag.
- `POST /api/v1/transfer/bank`: Transfer to an external bank (Simulated).

### Transactions (Protected)
- `GET /api/v1/transactions/history`: View transaction history.

## Development

- **Logs**: System logs are stored in `app.log`.
- **Database**: SQLite database is stored in `sharppay.db`.
