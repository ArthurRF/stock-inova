# Inova - Product Management System

A full-stack application with a PocketBase API backend and React frontend for managing products.

## Project Structure

```
inova/
├── api/          # PocketBase Go server
├── web/          # React TypeScript frontend
└── README.md     # This file
```

## Features

- **Backend (PocketBase)**:
  - Go-based PocketBase server
  - Auto-creates products collection
  - CORS configured for local development
  - Admin UI available
  - Public API access for products

- **Frontend (React)**:
  - TypeScript support
  - Responsive product grid layout
  - Axios for API communication
  - Error handling and loading states
  - Modern CSS styling

## Quick Start

### Prerequisites
- Go 1.22 or later
- Node.js 16 or later
- npm or yarn

### 1. Start the API Server

```bash
cd api
go mod tidy
go run main.go serve --http=127.0.0.1:8090
```

The API will be available at:
- API: `http://127.0.0.1:8090/api/`
- Admin UI: `http://127.0.0.1:8090/_/`

### 2. Start the Web Application

In a new terminal:

```bash
cd web
npm install
npm start
```

The React app will be available at `http://localhost:3000`

## API Endpoints

- `GET /api/collections/products/records` - List all products
- `GET /api/collections/products/records/:id` - Get specific product

## Development

### API Development
The PocketBase server automatically creates a `products` collection with the following fields:
- `name` (text, required)
- `description` (text, optional)
- `total` (number, required)

### Web Development
The React app fetches products from the API and displays them in a responsive grid layout.

## Database

PocketBase uses SQLite and stores data in `api/pb_data/`. The database file is automatically created on first run.

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Test both API and web components
5. Submit a pull request

## License

MIT License