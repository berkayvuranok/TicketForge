# TicketForge

Enterprise-grade Event Booking Platform built with Go, Gin, PostgreSQL, Redis, and Clean Architecture.

## Features

- **Authentication**: Register, login, logout, JWT access/refresh tokens, email verification, password reset
- **Users**: Profile management, avatar upload, change password
- **Organizations**: Create organizations, invite members, role-based membership
- **Venues**: CRUD with capacity, address, and image support
- **Events**: Create, update, publish, cancel with categories and full-text search
- **Tickets**: Multiple ticket types (VIP, Standard, Student, Early Bird)
- **Pricing**: Promo codes with percentage/fixed discounts
- **Reservations**: Seat reservation with expiration and atomic transactions
- **Payments**: Payment intents, confirmation, refunds, invoices
- **Orders**: Order history and details
- **QR Tickets**: QR code generation, validation, duplicate entry prevention
- **Check-in**: Ticket scanning with entry logs
- **Notifications**: In-app and email notifications
- **Admin**: Dashboard, revenue stats, top events, user analytics
- **Infrastructure**: Redis caching, rate limiting, audit/activity logs, Prometheus metrics, graceful shutdown

## Tech Stack

| Component | Technology |
|-----------|------------|
| Language | Go 1.24+ |
| Framework | Gin |
| Database | PostgreSQL |
| ORM | GORM |
| Cache | Redis |
| Auth | JWT (access + refresh) |
| Validation | go-playground/validator |
| Config | Viper + .env |
| Logging | Zap |
| Testing | Testify |
| Docs | Swagger/OpenAPI |
| Dev | Air, Docker, Docker Compose, Makefile |

## Project Structure

```
cmd/api/              Application entry point
frontend/             React + Vite frontend (TypeScript, Tailwind)
configs/              Configuration loading (Viper)
database/             Database and Redis connections
internal/
  domain/             Repository interfaces
  entity/             GORM models
  repository/         Data access layer
  service/            Business logic
  handler/            HTTP handlers
  middleware/         Auth, logging, rate limiting, CORS
  validator/          Request validation
  dto/                Data transfer objects
  mapper/             Entity-to-DTO mappers
  router/             Route definitions
migrations/           SQL migrations (goose)
pkg/                  Shared utilities
tests/                Unit and integration tests
scripts/              Utility scripts
docs/                 Swagger documentation
```

## Quick Start

### Prerequisites

- Go 1.24+
- Docker & Docker Compose
- Make

### Setup

```bash
# Clone and enter project
cd TicketForge

# Copy environment file
cp .env.example .env

# Start PostgreSQL and Redis
make docker-up

# Install dependencies
make deps

# Run the API (with hot reload)
make dev
```

The API will be available at `http://localhost:8080`.

### Frontend

```bash
# Terminal 1 — backend
make docker-up
make dev

# Terminal 2 — frontend
make frontend-install   # first time only
make frontend-dev
```

Open [http://localhost:3000](http://localhost:3000)

See [frontend/README.md](frontend/README.md) for details.

### Docker (full stack)

```bash
docker compose up --build
```

## API Documentation

Swagger UI is available at:

```
http://localhost:8080/swagger/index.html
```

Generate/update docs:

```bash
make swagger
```

## API Response Format

All endpoints return a consistent JSON structure:

```json
{
  "success": true,
  "message": "Reservation created successfully",
  "data": {}
}
```

Paginated responses include a `meta` field:

```json
{
  "success": true,
  "message": "Events retrieved",
  "data": [],
  "meta": {
    "page": 1,
    "limit": 20,
    "total": 100,
    "total_pages": 5,
    "has_next": true,
    "has_prev": false
  }
}
```

## Key Endpoints

| Method | Path | Description |
|--------|------|-------------|
| POST | `/api/v1/auth/register` | Register user |
| POST | `/api/v1/auth/login` | Login |
| POST | `/api/v1/auth/refresh` | Refresh token |
| GET | `/api/v1/users/me` | Get profile |
| POST | `/api/v1/organizations` | Create organization |
| POST | `/api/v1/organizations/:id/venues` | Create venue |
| POST | `/api/v1/organizations/:id/events` | Create event |
| GET | `/api/v1/events/search?q=` | Full-text search |
| POST | `/api/v1/reservations` | Reserve seats |
| POST | `/api/v1/orders` | Create order |
| POST | `/api/v1/payments/intent` | Create payment intent |
| POST | `/api/v1/tickets/check-in` | Scan ticket |
| GET | `/api/v1/admin/dashboard` | Admin dashboard |
| GET | `/health` | Health check |
| GET | `/metrics` | Prometheus metrics |

## Testing

```bash
# All tests
make test

# Unit tests only
make test-unit

# Integration tests
make test-integration
```

## Database Migrations

```bash
# Run migrations
make migrate-up

# Rollback
make migrate-down

# Status
make migrate-status
```

## Security

- Bcrypt password hashing
- JWT access + refresh token rotation
- Role-based access control (RBAC)
- Input validation on all endpoints
- Rate limiting (configurable)
- Secure HTTP headers
- SQL injection protection via GORM parameterized queries

## Architecture

TicketForge is designed as a **modular monolith** using **Clean Architecture**. Business logic stays independent of HTTP and database details, which keeps the codebase maintainable and makes a future split into microservices straightforward.

### Runtime Topology

At runtime, four components work together in local development:

```
┌─────────────────────────────────────────────────────────────┐
│                     Client Layer                             │
│     Browser → React App (localhost:3000)                     │
└──────────────────────────┬──────────────────────────────────┘
                           │ HTTP/JSON (proxied /api → :8080)
                           ▼
┌─────────────────────────────────────────────────────────────┐
│              TicketForge API (Go + Gin)                      │
│                    localhost:8080                            │
│  ┌─────────────┐  ┌──────────────┐  ┌─────────────────────┐ │
│  │ Middleware  │  │   Handlers   │  │      Services       │ │
│  │ Auth, CORS  │→ │  REST /api   │→ │  Business Logic     │ │
│  │ Rate Limit  │  │  Validation  │  │  Transactions       │ │
│  └─────────────┘  └──────────────┘  └──────────┬──────────┘ │
│                                               │             │
│                                    ┌──────────▼──────────┐  │
│                                    │    Repositories     │  │
│                                    │  (GORM / Postgres)  │  │
│                                    └──────────┬──────────┘  │
└───────────────────────────────────────────────┼─────────────┘
                    │                             │
                    ▼                             ▼
         ┌──────────────────┐         ┌──────────────────┐
         │   PostgreSQL     │         │      Redis       │
         │   localhost:5432 │         │   localhost:6379 │
         │   Primary DB     │         │   Cache / Sessions│
         └──────────────────┘         └──────────────────┘
                    ▲                             ▲
                    └──────── docker compose up ──┘
```

**Local development flow:**

1. `make docker-up` — starts PostgreSQL and Redis
2. `make dev` — starts the API with Air hot-reload (`:8080`)
3. `make frontend-dev` — starts the React frontend (`:3000`)
4. Frontend proxies API requests to the backend automatically

**Production flow:**

```bash
docker compose up --build
```

This builds and runs the API container alongside Postgres and Redis.

### Clean Architecture Layers

Dependencies always point **inward**. Outer layers depend on inner abstractions, never the reverse.

```
┌────────────────────────────────────────────────────────────┐
│  Presentation Layer                                        │
│  handler/ · middleware/ · router/ · dto/ · validator/      │
├────────────────────────────────────────────────────────────┤
│  Application Layer                                         │
│  service/  — use cases, orchestration, domain rules        │
├────────────────────────────────────────────────────────────┤
│  Domain Layer                                              │
│  domain/   — repository interfaces, business contracts     │
│  entity/   — core models (User, Event, Order, Ticket…)     │
├────────────────────────────────────────────────────────────┤
│  Infrastructure Layer                                    │
│  repository/ · database/ · pkg/cache · pkg/jwt             │
└────────────────────────────────────────────────────────────┘
```

**Request path:**

```
HTTP Request
    → Middleware (auth, rate limit, logging, recovery)
    → Handler (bind & validate DTO)
    → Service (business logic)
    → Repository (database access)
    → PostgreSQL / Redis
    → Response (consistent JSON envelope)
```

### Dependency Injection

All components are wired manually in `cmd/api/main.go`:

```
Config → Logger → Database → Redis → JWT Manager
    → Repositories → Services → Handlers → Router → HTTP Server
```

This explicit wiring keeps dependencies visible and makes unit testing straightforward (interfaces can be mocked at the repository layer).

### Domain Modules

| Module | Service | Responsibility |
|--------|---------|----------------|
| **Auth** | `AuthService` | Register, login, logout, JWT refresh, email verification, password reset |
| **Users** | `UserService` | Profile, avatar, change password |
| **Organizations** | `OrganizationService` | Create org, invite members, roles (owner/admin/member) |
| **Venues** | `VenueService` | Venue CRUD, capacity, address, images |
| **Events** | `EventService` | Event lifecycle (draft → published → cancelled), categories, full-text search |
| **Reservations** | `ReservationService` | Seat holds with expiration, double-booking prevention |
| **Orders** | `OrderService` | Order creation from reservations, promo code discounts |
| **Payments** | `PaymentService` | Payment intents, confirmation, refunds, invoices |
| **Tickets** | `TicketService` | QR generation, validation, check-in, duplicate entry prevention |
| **Notifications** | `NotificationService` | In-app and email notifications |
| **Admin** | `AdminService` | Dashboard, revenue, top events, user analytics |

### Data Layer

**PostgreSQL** stores all persistent data across 27 entities:

```
Users · Organizations · Roles · Permissions
Venues · Events · Categories · TicketTypes
Reservations · Orders · OrderItems · Payments
Tickets · CheckInLogs · PromoCodes
Notifications · ActivityLogs · AuditLogs · RefreshTokens
```

**Redis** is used for caching and future session/token blacklist support.

**Migrations** live in `migrations/` (goose SQL files) and are complemented by GORM AutoMigrate on startup for development convenience.

**Atomic transactions** (Unit of Work pattern) protect critical flows:

- Reservation creation (seat count + reservation record)
- Order creation (reservation confirmation + order items)
- Payment confirmation (payment status + ticket generation)

### Security Architecture

```
Request
  → Rate Limiter (Redis-backed, configurable)
  → JWT Authentication (access token, Bearer header)
  → RBAC Authorization (user / organizer / admin / super_admin)
  → Input Validation (go-playground/validator)
  → Secure Headers (XSS, frame denial, CSP)
  → GORM parameterized queries (SQL injection protection)
  → Bcrypt password hashing
```

| Role | Access |
|------|--------|
| `user` | Profile, reservations, orders, tickets |
| `organizer` | Organization-scoped event/venue management |
| `admin` | Admin dashboard, promo codes, refunds |
| `super_admin` | Full admin access |

### Observability

| Endpoint | Purpose |
|----------|---------|
| `GET /health` | Liveness — checks PostgreSQL and Redis connectivity |
| `GET /metrics` | Prometheus metrics (request counts, latency) |
| Structured logs | Zap JSON/dev logs with request method, path, status, latency |

### Scalability Path

The modular monolith is structured so individual domains can be extracted into microservices later:

```
ticketforge-api (monolith)
        ↓ future split
┌───────────┬───────────┬───────────┬───────────┐
│ auth-svc  │ event-svc │ order-svc │ payment-svc│
└───────────┴───────────┴───────────┴───────────┘
```

Each service module already has clear boundaries: its own handler, service, repository, and domain interface.

### Verifying the Application

**1. Health check**

```bash
curl http://localhost:8080/health
```

Expected response:

```json
{
  "success": true,
  "message": "healthy",
  "data": { "database": "ok", "redis": "ok" }
}
```

**2. Docker services**

```bash
docker compose ps
```

Both `ticketforge-postgres` and `ticketforge-redis` should show status `healthy`.

**3. API process**

```bash
lsof -i :8080
```

A `main` or `air` process listening on port 8080 means the API is running.

**4. Quick smoke test**

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "test@example.com",
    "password": "Password123!",
    "first_name": "Test",
    "last_name": "User"
  }'
```

A successful response includes `access_token` and `refresh_token`.

**5. Swagger UI**

Open [http://localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html) to browse and test all endpoints interactively.

## Deployment

TicketForge is a **monorepo**: Go API + React frontend. They deploy differently.

### Render (Full stack — API + DB + Redis)

One-click Blueprint deploy (Docker web + Postgres + Redis):

[![Deploy to Render](https://render.com/images/deploy-to-render-button.svg)](https://render.com/deploy?repo=https://github.com/berkayvuranok/TicketForge)

Or manually: **Render Dashboard → New → Blueprint →** connect `berkayvuranok/TicketForge` repo.

The blueprint creates:
- `ticketforge` — Docker web service (API + embedded frontend)
- `ticketforge-db` — PostgreSQL
- `ticketforge-redis` — Redis

After deploy, copy your Render URL (e.g. `https://ticketforge.onrender.com`) and set in **Vercel**:

```
VITE_API_URL=https://ticketforge.onrender.com
```

Then redeploy Vercel frontend.

**Note:** Free tier services sleep after inactivity; first request may take ~30s.

### Vercel (Frontend only)

Vercel must **not** deploy the Go backend (Gin + Postgres + Redis cannot run as Vercel serverless). The repo includes `vercel.json` so Vercel builds the **Vite React app** from `frontend/` instead of detecting `go.mod`.

**1. Push `vercel.json` and redeploy**

After merging, Vercel should show framework **Vite** (not Go) in project settings.

**2. Set environment variable in Vercel**

| Variable | Example |
|----------|---------|
| `VITE_API_URL` | `https://your-go-api.railway.app` |

**3. Configure CORS on the Go API**

```env
CORS_ALLOWED_ORIGINS=https://ticket-forge-nine.vercel.app,https://your-custom-domain.com
```

**4. Deploy the Go API separately**

Use Docker (`docker compose up`), Railway, Render, or Fly.io. The API needs PostgreSQL and Redis.

### Docker (Full stack — API + Frontend)

The Dockerfile builds both the Go API and the React SPA. The API serves the static frontend from `/web/dist`:

```bash
docker compose up --build
```

Open `http://localhost:8080` — UI and `/api/v1/*` on the same origin (no `VITE_API_URL` needed).

### Design Principles

- **Clean Architecture** — separation of concerns across layers
- **Repository Pattern** — data access abstracted behind interfaces
- **Dependency Injection** — explicit wiring, no magic frameworks
- **SOLID** — single-responsibility services, interface-based repositories
- **Unit of Work** — atomic transactions for booking and payment flows
- **Consistent API contract** — uniform JSON response envelope across all endpoints

## License

MIT
