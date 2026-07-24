# Voucher Seat Assignment

Airline promotional campaign web app. For each flight, a crew member generates **3 unique random seats** for voucher winners. Duplicate voucher assignment for the same flight number + date is prevented, and records are persisted to SQLite.

## Stack

- **Backend:** Go + Gin
- **Database:** SQLite (`modernc.org/sqlite`, pure Go / no CGO)
- **Frontend:** Vite + React + TypeScript + Tailwind + shadcn/ui
- **FE data:** React Query
- **Infra:** Docker + docker-compose

## Project structure

```
voucher-monorepo/
├── frontend/            # Vite + React app
├── backend/             # Go + Gin server + SQLite
├── docker-compose.yml
└── README.md
```

## API

Base path: `/api`

| Method | Path | Description |
|---|---|---|
| POST | `/api/check` | Check if vouchers already exist for a flight + date |
| POST | `/api/generate` | Generate 3 unique seats, persist, and return them |
| GET | `/api/aircrafts` | List aircraft layouts (used by the seat map UI) |

### POST /api/check
```json
// request
{ "flightNumber": "GA102", "date": "2025-07-12" }
// response
{ "exists": true }
```

### POST /api/generate
```json
// request
{ "name": "Sarah", "id": "98123", "flightNumber": "ID102", "date": "2025-07-12", "aircraft": "Airbus 320" }
// response
{ "success": true, "seats": ["3B", "7C", "14D"] }
```

### GET /api/aircrafts
```json
[{ "code": "ATR", "name": "ATR", "rowStart": 1, "rowEnd": 18, "seatLetters": "ACDF" }]
```

## Aircraft seat layouts

| Aircraft | Rows | Seats per row |
|---|---|---|
| ATR | 1–18 | A, C, D, F |
| Airbus 320 | 1–32 | A, B, C, D, E, F |
| Boeing 737 Max | 1–32 | A, B, C, D, E, F |

Generated seats are always valid for the selected aircraft and occupy 3 distinct rows.

## Prerequisites

- **Node.js** v20+ (built/tested with Node 22)
- **Go** v1.26+
- (Optional) **Docker** + **Docker Compose** — to run the whole stack without installing Node/Go

## Setup (local)

Run the backend and frontend in two separate terminals.

### Backend

```bash
cd backend
go mod download        # install dependencies
go run .               # starts the API on http://localhost:8080
```

The SQLite file `vouchers.db` is created (and the `aircrafts` table seeded) on first run.

Configuration is read from the environment (defaults in parentheses):

| Var | Default | Purpose |
|---|---|---|
| `PORT` | `8080` | API listen port |
| `DB_PATH` | `vouchers.db` | SQLite file path |
| `ALLOWED_ORIGIN` | `http://localhost:5173` | CORS origin for the frontend dev server |

### Frontend

```bash
cd frontend
npm install            # install dependencies
npm run dev            # starts Vite on http://localhost:5173
```

The frontend reads the API base URL from `VITE_API_URL` (defaults to `http://localhost:8080/api`). Copy `.env.example` to `.env` to override.

Open **http://localhost:5173** in your browser.

## Docker

Runs both services together — the frontend is served by nginx, which also proxies `/api` to the backend (so no CORS setup is needed), and the SQLite database is stored in a named volume so it survives restarts.

```bash
docker compose up --build
```

Then open **http://localhost:3000**.

> The frontend is published on host port **3000** (port 8080 is left free for a locally-running backend). The backend is only reachable inside the compose network via the nginx proxy.

Stop and remove the containers:

```bash
docker compose down
```

## License

Assessment project.
