# TicketForge Frontend

React client for [TicketForge](../README.md).

**Live:** [ticket-forge-nine.vercel.app](https://ticket-forge-nine.vercel.app)

## Stack

React 19 · TypeScript · Vite · Tailwind CSS · React Router · TanStack Query · Zustand

## Run locally

Backend must be running on port `8080`.

```bash
npm install
npm run dev
```

Open [http://localhost:3000](http://localhost:3000). API calls are proxied to the backend in development.

## Build

```bash
npm run build
npm run preview
```

## Environment

| Variable | Description |
|----------|-------------|
| `VITE_API_URL` | Backend URL for production builds (optional in local dev) |

---

See the [root README](../README.md) for full project setup.
