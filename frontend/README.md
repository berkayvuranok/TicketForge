# TicketForge Frontend

React + TypeScript + Vite frontend for the TicketForge event booking platform.

## Tech Stack

- **React 19** + **TypeScript**
- **Vite** — dev server and build tool
- **Tailwind CSS v4** — styling
- **React Router** — client-side routing
- **TanStack Query** — server state & caching
- **Zustand** — auth state persistence
- **Axios** — HTTP client with JWT refresh interceptor
- **Lucide React** — icons

## Pages

| Route | Page | Auth |
|-------|------|------|
| `/` | Home — hero + featured events | Public |
| `/events` | Event listing + search | Public |
| `/events/:id` | Event detail | Public |
| `/login` | Sign in | Public |
| `/register` | Create account | Public |
| `/profile` | Profile, password, notifications | Required |
| `/orders` | Order history | Required |
| `/tickets` | My tickets + QR codes | Required |
| `/organizations` | Create & list organizations | Required |
| `/admin` | Admin dashboard | Admin only |

## Quick Start

```bash
# From project root — ensure backend is running first
make docker-up    # PostgreSQL + Redis
make dev          # Backend API on :8080

# In another terminal
make frontend-dev # Frontend on :3000
```

Or from this directory:

```bash
cp .env.example .env
npm install
npm run dev
```

Open [http://localhost:3000](http://localhost:3000)

## Environment

| Variable | Default | Description |
|----------|---------|-------------|
| `VITE_API_URL` | `http://localhost:8080` | Backend API base URL |

In development, Vite proxies `/api` and `/health` to the backend automatically.

## Project Structure

```
src/
  api/           Axios client + API modules
  components/    Layout, EventCard, ProtectedRoute, UI
  pages/         Route pages
  store/         Zustand auth store
  types/         TypeScript interfaces
  lib/           Utilities
```

## Build

```bash
npm run build   # Output to dist/
npm run preview # Preview production build
```
