# GoMerce

**GoMerce** is a RESTful e-commerce API built with Go. This project was developed as a learning project to explore backend development, focusing on building a structured, secure, and maintainable backend application.

GoMerce covers various backend development concepts, including REST API development, authentication and authorization, database management, caching, concurrency control, and containerization using Docker.

## Tech Stack

| Technology | Purpose |
|---|---|
| Go | Backend programming language |
| Gin | HTTP framework |
| PostgreSQL | Relational database |
| pgx / pgxpool | PostgreSQL driver and connection pooling |
| Redis | Caching and login protection |
| Goose | Database migration |
| JWT | Authentication |
| bcrypt | Password hashing |
| Docker | Application containerization |
| Docker Compose | Multi-container orchestration |

## Architecture

GoMerce follows a **layered architecture** that separates application responsibilities into distinct layers.

```text
gomerce/
├── cmd/
│   └── api/
│       └── main.go
├── internal/
│   ├── cache/
│   ├── config/
│   ├── database/
│   ├── handler/
│   ├── logger/
│   ├── middleware/
│   ├── model/
│   ├── repository/
│   ├── response/
│   ├── router/
│   ├── security/
│   └── service/
├── migrations/
├── .dockerignore
├── .env.example
├── .gitignore
├── .postgres.env.example
├── Dockerfile
├── docker-compose.yaml
└── go.mod
├── go.sum
```

**Layer responsibilities:**

- **Handler:** Handles HTTP requests, request binding, and HTTP responses.
- **Service:** Contains the application's business logic.
- **Repository:** Manages direct database interactions using manual SQL queries.
- **Model:** Defines the application's data structures.
- **Middleware:** Handles authentication, authorization, and request protection.
- **Cache:** Manages Redis integration.
- **Config:** Handles application configuration through environment variables.

## Features

### 1. Product & Category Management

- Product CRUD operations.
- Category CRUD operations.
- Pagination.
- Filtering.
- Sorting.
- Redis caching.
- Cache invalidation.

### 2. Payment & Orders (Already exists but not integrated yet/need integration)

- Order feature.
- Checkout feature.
- Payment feature (Simulation).
- Payment status.
- Payment Webhook simulation.
- Stock Reservation feature.
- Idempotency Keys

### 3. Authentication & Authorization

- User registration and login.
- Password hashing using bcrypt.
- JWT access tokens.
- Refresh tokens.
- Refresh token rotation.
- Role-Based Access Control (RBAC).
- Authentication middleware.
- Authorization middleware.

### 4. Database Management

- PostgreSQL integration.
- Connection pooling using pgxpool.
- Manual SQL queries.
- Repository Pattern.
- Database migrations using Goose.
- Database Transaction and Rollbacks.
- SQL injection prevention.
- Input validation.

### 5. Backend Security

- Rate limiting.
- Login brute-force protection.
- Login attempt tracking using Redis.
- Account lockout mechanism.
- Request timeout configuration.
- Graceful Shutdown.

### 6. Concurrency & Data Safety

- Concurrency control concepts.
- Race condition prevention concepts.
- Database locking concepts.
- Optimistic and pessimistic locking concepts.

### 7. Dockerization

- Dockerfile.
- Multi-stage Docker builds.
- Docker Compose.
- PostgreSQL and Redis containers.
- Non-root application container.

## Getting Started

### Prerequisites

Make sure you have the following installed:

- Go.
- Docker Desktop.
- Docker Compose.
- Git.

### 1. Clone the Repository

```bash
git clone github.com/gilbertopatricklie/GoMerce
cd gomerce
```

### 2. Configure Environment Variables

Create a `.env` file based on `.env.example`.

Example configuration:

```env
APP_ENV=development
APP_PORT=8080
LOG_LEVEL=info

DATABASE_URL=postgresql://gomerce:your_password@localhost:5234/gomerce_db?sslmode=disable

JWT_ACCESS_SECRET=your_access_secret
JWT_ACCESS_TTL=15m
JWT_REFRESH_TTL=168h

REDIS_URL=redis://localhost:6379/0

REQUEST_TIMEOUT=15s
```

Adjust the configuration according to your local environment.

**Important:** Never commit your `.env` file or expose credentials and secrets in a public repository.

### 3. Start Infrastructure

Start PostgreSQL and Redis using Docker Compose:

```bash
docker compose up -d postgres redis
```

### 4. Run Database Migrations

Make sure Goose is installed, then execute the migrations:

```bash
goose -dir migrations postgres "YOUR_DATABASE_URL" up
```

Replace `YOUR_DATABASE_URL` with your PostgreSQL connection string.

### 5. Run the Application

```bash
go run ./cmd/api
```

By default, the application runs at:

```text
http://localhost:8080
```

### Run with Docker Compose

To run the API along with PostgreSQL and Redis in containers:

```bash
docker compose up --build
```

## Learning Outcomes

Throughout the development of GoMerce, the following backend engineering concepts were explored and implemented:

- Go fundamentals and REST API development using Gin.
- Backend Graceful Shutdown.
- Layered architecture and separation of concerns.
- Repository Pattern and manual SQL queries.
- PostgreSQL, database transactions, and connection pooling.
- Order lifecycle and payment flow.
- Idempotency keys.
- Redis caching and cache invalidation.
- Authentication and authorization.
- Password security and brute-force protection.
- Pagination, filtering, and sorting.
- Concurrency control and race condition prevention.
- Docker multi-stage builds and container orchestration.

## Project Status

Some advanced features, particularly the full integration of stock reservation and order/payment simulation, remain unfinished.

---

## Things to Do

The following topics are planned for future development and learning.

### To do

- [ ] Integrate Order, payment and stock reservation to products and user.
- [ ] Use sqlc instead of manual SQL.
- [ ] Optimize redis / SQL if possible.
- [ ] Worker pools.
- [ ] Mocking.
- [ ] Benchmarking.
- [ ] Profiling with pprof.
- [ ] Load testing with k6.

### Thank you so much for looking at this README.md and for looking at my project. <3