# Internal Transfer System

This project is a simple RESTful API for an internal money transfer system. It allows creating accounts, viewing account balances, and processing transfers between accounts.

## Prerequisites

Before you begin, ensure you have the following installed:
- [Go](https://golang.org/doc/install) (version 1.18 or higher)
- [Docker](https://docs.docker.com/get-docker/)
- [Docker Compose](https://docs.docker.com/compose/install/)

## Setup and Installation

1.  **Clone the repository:**

    ```bash
    git clone <your-repository-url>
    cd internal_transfer_system
    ```

2.  **Start the PostgreSQL Database:**

    This project uses Docker Compose to run a PostgreSQL database in a container. To start the database, run:

    ```bash
    docker-compose up -d
    ```

3.  **Run Database Migrations:**

    The database schema is managed using `goose`. To apply the migrations, run the following command:

    ```bash
    DATABASE_URL="postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable" go run cmd/migrate/main.go
    ```

## Running the Service

To start the API service, run the following command:

```bash
DATABASE_URL="postgres://postgres:postgres@localhost:5432/postgres?sslmode=disable" go run cmd/api/main.go
```

The API server will start on `http://localhost:8080`.

## API Endpoints

### 1. Create Account

-   **Endpoint**: `POST /accounts`
-   **Description**: Creates a new bank account.
-   **Request Body**:

    ```json
    {
      "account_id": "123",
      "balance": 100.0
    }
    ```

-   **`curl` Example**:

    ```bash
    curl -X POST http://localhost:8080/accounts \
    -H "Content-Type: application/json" \
    -d '{
      "account_id": "123",
      "balance": 1000
    }'
    ```

### 2. Get Account

-   **Endpoint**: `GET /accounts/{account_id}`
-   **Description**: Retrieves the balance of a specified account.
-   **`curl` Example**:

    ```bash
    curl http://localhost:8080/accounts/123
    ```

### 3. Create Transaction

-   **Endpoint**: `POST /transactions`
-   **Description**: Submits a new transaction to transfer an amount from a source account to a destination account.
-   **Request Body**:

    ```json
    {
      "source_account_id": "123",
      "destination_account_id": "456",
      "amount": 100.0
    }
    ```

-   **`curl` Example**:

    ```bash
    curl -X POST http://localhost:8080/transactions \
    -H "Content-Type: application/json" \
    -d '{
      "source_account_id": "123",
      "destination_account_id": "456",
      "amount": 100
    }'
    ```


This project is a simple internal transfers system with an HTTP interface, built using Go. It provides endpoints for creating accounts, querying account balances, and submitting transactions.
