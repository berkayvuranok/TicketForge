# TicketForge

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

---

## Tech Stack

**Backend:** Go · Gin · PostgreSQL · GORM · Redis · JWT · Swagger · Docker

**Frontend:** React 19 · TypeScript · Vite · Tailwind CSS · TanStack Query · Zustand · Axios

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

---

## Architecture

```
React (Vite)  ──►  Go API (Gin)  ──►  PostgreSQL
                         │
                         └──►  Redis
```

Request flow: **Middleware → Handler → Service → Repository → Database**

Business rules live in the service layer; HTTP and persistence are kept separate so the codebase stays testable and easy to extend.

---

## API Overview

All responses use a consistent JSON envelope: `{ success, message, data, meta? }`.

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
cmd/api/          API entry point
frontend/         React application
internal/         Handlers, services, repositories, domain
migrations/       SQL schema migrations
pkg/              Shared libraries (JWT, cache, logging)
tests/            Unit & integration tests
```

Frontend details: [frontend/README.md](frontend/README.md)

---

## License

MIT — see [LICENSE](LICENSE) if present, otherwise use freely for learning and portfolio purposes.

---

**Author:** [berkayvuranok](https://github.com/berkayvuranok)
