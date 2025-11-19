# Go PostgreSQL Stock API

A RESTful API built with Go and PostgreSQL for managing stock information.

## Features

- Create, Read, Update, and Delete stock records
- PostgreSQL database integration
- Automatic table initialization
- RESTful API endpoints

## Prerequisites

- Go 1.23.4 or higher
- PostgreSQL database
- Go modules enabled

## Setup

1. Clone the repository:
```bash
git clone <your-repo-url>
cd go-postgres
```

2. Install dependencies:
```bash
go mod download
```

3. Create a `.env` file in the root directory:
```
POSTGRES_URL=postgres://username:password@localhost:5432/dbname?sslmode=disable
```

4. Run the application:
```bash
go run main.go
```

The server will start on port 8001.

## API Endpoints

- `GET /api/stocks` - Get all stocks
- `GET /api/stock/{id}` - Get stock by ID
- `POST /api/stock` - Create a new stock
- `PUT /api/stock/{id}` - Update a stock
- `DELETE /api/stock/{id}` - Delete a stock

## Example Request

Create a stock:
```bash
curl -X POST http://localhost:8001/api/stock \
  -H "Content-Type: application/json" \
  -d '{
    "stock_name": "Apple",
    "stock_price": 145.67,
    "stock_quantity": 1000,
    "company": "Apple Inc."
  }'
```

## Database Schema

The `stocks` table is automatically created on first connection with the following structure:
- `stock_id` (BIGSERIAL PRIMARY KEY)
- `stock_name` (VARCHAR)
- `stock_price` (NUMERIC)
- `stock_quantity` (BIGINT)
- `company` (VARCHAR)
- `created_at` (TIMESTAMP)
- `updated_at` (TIMESTAMP)

