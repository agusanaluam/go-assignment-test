# Product API Service

A robust Golang-based Product Management API featuring clean architecture, caching, and comprehensive reporting capabilities.

## 🚀 Features

- **RESTful API**: Full CRUD operations for Products and Categories.
- **Performance**: Redis caching for dashboard reports to minimize database load.
- **Search & Filtering**: Advanced filtering and sorting capabilities on products.
- **Architecture**: Follows Clean Architecture principles (Handlers, Services, Repositories).
- **Database**: Uses MySQL 8.0 with optimized queries (Joins over Preloads).
- **Testing**: Unit tests for core business logic.

## 🛠 Tech Stack

- **Language**: Go (Golang) 1.24+
- **Framework**: Gin Web Framework
- **Database**: MySQL 8.0
- **Cache**: Redis 7
- **ORM**: GORM
- **Containerization**: Docker & Docker Compose

## 📋 Prerequisites

- Docker Desktop / Docker Compose
- Go 1.24+ (for local development)

## 🏎️ Getting Started

### Quick Start (Docker)

1.  **Clone the repository**

    ```bash
    git clone <repository-url>
    cd go-assignment-test
    ```

2.  **Environment Setup**
    Copy the example environment file:

    ```bash
    cp .env.example .env
    ```

    _Note: The default `.env` provided works out-of-the-box with Docker Compose._

3.  **Run with Docker Compose**

    ```bash
    docker-compose up -d --build
    ```

    This starts MySQL, Redis, and the API service.
    - API: `http://localhost:8080`
    - MySQL Port: `3306`
    - Redis Port: `6379`

### Local Development

1.  Ensure MySQL and Redis are running locally.
2.  Update `.env` to point to localhost (DB_HOST=localhost, REDIS_HOST=localhost).
3.  Run the application:
    ```bash
    go run cmd/main.go
    ```

## 📚 API Documentation

### Swagger / OpenAPI

The full API specification is available in [docs/swagger.yaml](docs/swagger.yaml).
You can import this file into **Postman** or **Swagger Editor** to explore the endpoints.

### Key Endpoints

- **Category**: `GET /categories`, `POST /categories`
- **Product**: `GET /products`, `POST /products`, `PUT /products/:id`, `DELETE /products/:id`
- **Report**: `GET /reports/dashboard` (Returns aggregated stats)

For detailed request/response formats, please refer to the Swagger file.

## 🧪 Running Tests

Run the unit tests to verify the business logic:

```bash
go test ./internal/services/... -v
```

## 🏗 Design Decisions & Optimizations

We have documented our architectural choices, database optimizations, and caching strategies separately.

👉 **[Read the Design Documentation](docs/DESIGN.md)**

## 📂 Project Structure

```
.
├── cmd/                # Application entrypoint
├── docs/               # Documentation (Swagger, Design)
├── internal/
│   ├── config/         # Configuration loading
│   ├── handlers/       # HTTP Request Handlers
│   ├── models/         # Database Models & DTOs
│   ├── repository/     # Database Access Layer
│   ├── router/         # Gin Route setup
│   └── services/       # Business Logic & Interfaces
├── pkg/                # Shared packages (DB, Cache)
└── docker-compose.yml  # Docker services definition
```
