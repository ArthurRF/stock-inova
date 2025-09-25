# Inova API

PocketBase server for the Inova project.

## Setup

1. Install Go dependencies:
```bash
go mod tidy
```

2. Run the server:
```bash
go run main.go serve --http=127.0.0.1:8090
```

The API will be available at `http://127.0.0.1:8090`

## Features

- Products collection with sample data
- CORS enabled for localhost:3000
- Public read access to products
- Admin UI at `http://127.0.0.1:8090/_/`

## API Endpoints

- `GET /api/collections/products/records` - List all products
- `GET /api/collections/products/records/:id` - Get specific product