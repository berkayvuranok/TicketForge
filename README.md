# TicketForge

[![CI](https://github.com/berkayvuranok/TicketForge/actions/workflows/ci.yml/badge.svg)](https://github.com/berkayvuranok/TicketForge/actions/workflows/ci.yml)
[![Live Demo](https://img.shields.io/badge/demo-live-6366f1?style=flat-square)](https://ticket-forge-nine.vercel.app)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg?style=flat-square)](LICENSE)

**Enterprise event booking platform** — discover concerts, cinema, sports, and conferences; reserve seats; pay securely; enter with QR tickets.

🌐 **Live demo:** [ticket-forge-nine.vercel.app](https://ticket-forge-nine.vercel.app)

---

## About

TicketForge is a full-stack ticketing system built as a production-style portfolio project. It covers the complete event lifecycle: organizers publish events, users browse and book tickets, payments are processed, and QR codes are scanned at the venue.

The backend is a **Go modular monolith** with Clean Architecture. The frontend is a **React** SPA with a modern dark UI.

---

## Highlights

| Area | Capabilities |
|------|----------------|
| **Events** | Categories, search, publish/cancel workflow, banner images, venues |
| **Tickets** | VIP, Standard, Student, Early Bird — per-event pricing and capacity |
| **Booking** | Seat reservations, order checkout, payment confirmation |
| **Access** | JWT auth, role-based access (user, organizer, admin) |
| **Entry** | QR ticket generation, validation, check-in logs |
| **Platform** | Promo codes, notifications, admin analytics, rate limiting |

### User roles

| Role | What they can do |
|------|------------------|
| **User** | Browse events, book tickets, view orders & QR tickets |
| **Organizer** | Manage organizations, venues, events, and check-in |
| **Admin** | Platform dashboard, promo codes, refunds, analytics |

---

## Tech Stack

| Layer | Technologies |
|-------|--------------|
| **Backend** | Go 1.24, Gin, GORM, PostgreSQL, Redis, JWT, Swagger |
| **Frontend** | React 19, TypeScript, Vite, Tailwind CSS v4 |
| **State & HTTP** | TanStack Query, Zustand, Axios |
| **DevOps** | Docker Compose, Makefile, Vercel, Render |

---

## System Overview

```mermaid
flowchart LR
  subgraph Client
    UI[React SPA]
  end

  subgraph Backend
    API[Go API / Gin]
  end

  subgraph Data
    PG[(PostgreSQL)]
    RD[(Redis)]
  end

  UI -->|REST / JSON| API
  API --> PG
  API --> RD
```

In production, the frontend is hosted on **Vercel** and the API runs on **Render** (or locally via Docker). The UI talks to the backend over HTTPS with JWT authentication.

---

## Architecture

### Clean Architecture layers

```mermaid
flowchart TB
  subgraph Presentation
    H[Handlers]
    M[Middleware]
    R[Router]
  end

  subgraph Application
    S[Services]
  end

  subgraph Domain
    D[Interfaces]
    E[Entities]
  end

  subgraph Infrastructure
    REPO[Repositories]
    DB[(PostgreSQL)]
  end

  R --> M --> H --> S --> REPO --> DB
  S -.-> D
  REPO -.-> D
  E -.-> D
```

Each HTTP request follows a predictable path:

```
Request → Auth / Rate limit / CORS → Handler → Service → Repository → DB → JSON response
```

Business rules stay in **services**; handlers only parse input and return output. Repositories hide GORM and SQL details behind interfaces defined in `internal/domain/`.

### Booking flow

```mermaid
sequenceDiagram
  actor User
  participant UI as Frontend
  participant API as Go API
  participant DB as PostgreSQL

  User->>UI: Select event & tickets
  UI->>API: POST /reservations
  API->>DB: Lock seats (transaction)
  API-->>UI: Reservation (15 min hold)

  UI->>API: POST /orders
  API->>DB: Create order
  UI->>API: POST /payments/intent
  UI->>API: POST /payments/confirm
  API->>DB: Generate QR tickets
  API-->>UI: Booking confirmed

  User->>UI: View ticket QR code
```

Critical steps (reservation, order, payment) run inside **database transactions** to prevent overselling.

---

## Getting Started

**Requirements:** Go 1.24+, Node.js 20+, Docker, Make

```bash
git clone https://github.com/berkayvuranok/TicketForge.git
cd TicketForge
cp .env.example .env

make docker-up      # PostgreSQL + Redis
make dev            # API → http://localhost:8080

make seed           # demo events (first run)
make frontend-dev   # UI  → http://localhost:3000
```

**Swagger API docs:** [localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html)

**Full stack in Docker:**

```bash
docker compose up --build
# → http://localhost:8080 (API + UI)
```

Run `make help` for all available commands.

### Demo content

After `make seed`, the app includes sample events such as concerts, cinema premieres, sports matches, and tech conferences — each with multiple ticket types and pricing tiers.

---

## Deployment

```mermaid
flowchart LR
  subgraph Vercel
    FE[React Frontend]
  end

  subgraph Render
    BE[Go API]
    PG[(Postgres)]
    RD[(Redis)]
  end

  FE -->|VITE_API_URL| BE
  BE --> PG
  BE --> RD
```

| Component | Platform | Purpose |
|-----------|----------|---------|
| Frontend | Vercel | Static React build, global CDN |
| API + DB | Render Blueprint | Docker web service, Postgres, Redis |

Local development uses Docker Compose for Postgres and Redis; the API and frontend run natively with hot reload.

---

## API Overview

All responses use a consistent JSON envelope:

```json
{
  "success": true,
  "message": "Events retrieved",
  "data": [],
  "meta": { "page": 1, "total": 42 }
}
```

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/api/v1/auth/register` | Create account |
| POST | `/api/v1/auth/login` | Sign in |
| GET | `/api/v1/events` | List published events |
| GET | `/api/v1/events/:id` | Event details + ticket types |
| POST | `/api/v1/reservations` | Hold seats |
| POST | `/api/v1/orders` | Create order |
| POST | `/api/v1/payments/intent` | Start payment |
| GET | `/api/v1/tickets` | My tickets |
| GET | `/health` | Service health |

Interactive documentation: `/swagger/index.html`

---

## Project Layout

```
TicketForge/
├── cmd/api/           # Application entry & wiring
├── cmd/seed/          # Demo data CLI
├── frontend/          # React SPA
├── internal/
│   ├── handler/       # HTTP layer
│   ├── service/       # Business logic
│   ├── repository/    # Data access
│   ├── domain/        # Interfaces
│   └── entity/        # GORM models
├── migrations/        # SQL migrations
├── pkg/               # JWT, cache, logging
└── tests/             # Unit & integration tests
```

Frontend details: [frontend/README.md](frontend/README.md)

---

## License

MIT — free to use for learning and portfolio purposes.

---

**Author:** [berkayvuranok](https://github.com/berkayvuranok)
