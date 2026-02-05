# Design Document

## Assumptions

- **Database**: The system uses MySQL 8.0 as the primary data store.
- **Caching**: Redis (v7) is used for caching, specifically for the dashboard report which is computationally expensive.
- **Environment**: The application is containerized using Docker and Docker Compose.
- **Configuration**: All sensitive configuration (DB passwords, etc.) is managed via environment variables (`.env`).
- **API**: The API is RESTful and returns JSON responses.

## Optimizations

- **Database Indexing**: The `products` table should have indexes on filtered columns (`category_id`, `price`, `stock_quantity`, `is_active`) to speed up search queries (implied by usage, should be added in migration).
- **N+1 Problem**: The `GetFilteredPaginated` method in `ProductRepository` uses `JOIN` explicitly to fetch category names instead of relying on GORM's `Preload` in a loop, preventing the N+1 query problem.
- **Caching strategy**:
  - The dashboard report (`/reports/dashboard`) is cached in Redis with a TTL (default 5 minutes).
  - This cache is invalidated whenever a product is created, updated, or deleted to ensure data consistency.
- **Pagination**: API endpoints support pagination to avoid loading large datasets into memory.
- **DTOs**: Use of specific DTOs (Data Transfer Objects) for Requests and Responses (`ProductResponse`, `ProductListItem`) to decouple the internal DB model from the external API contract.

## Design Decisions

1.  **Layered Architecture**:
    - **Handler Layer**: Managed HTTP requests, validation, and response formatting.
    - **Service Layer**: Contains business logic (validation, calculations).
    - **Repository Layer**: Handles direct database interactions.
    - **Router**: Centralized route definitions.
    - This separation allows for easier testing and maintenance.

2.  **Dependency Injection**: Dependencies (repositories, services) are injected (manually in `main.go`/`router`) rather than using global variables. This facilitates unit testing.

3.  **Global Error Handling**: (Implied) The service layer returns standard Go errors, which the handler layer maps to appropriate HTTP status codes (400, 404, 500).

4.  **Configuration Management**: Uses a `config` package to load environment variables, making the app portable across environments.
