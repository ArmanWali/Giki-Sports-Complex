# GIKI Sports Complex: Web Application

Facility timings, padel court booking with a digital wallet, gym memberships, and a Director of
Sports announcements/achievements portal for GIKI. Semester project for **SE423 Software
Construction & Development** and **SE431 Software Quality Assurance**.

[![CI](https://github.com/ArmanWali/Giki-Sports-Complex/actions/workflows/ci.yml/badge.svg)](https://github.com/ArmanWali/Giki-Sports-Complex/actions/workflows/ci.yml)

| Team member | Reg. no | Primary modules |
|---|---|---|
| Arman Wali | 2023129 | Facilities & schedules (Strategy pattern), gym memberships, migrations, CI |
| Zohaib Malik | 2023787 | Auth/sessions/RBAC, padel booking (Abstract Factory / Unit of Work), hold-cleaner worker, wallet ledger (Adapter) |
| Abdullah Zia | 2023050 | Announcements & achievements, React frontend |

---

## Architecture

A modular monolith. Each module is a Go package under `backend/internal/` with its own handler →
service → repository layers and PostgreSQL tables.

| Module | Package | Key design decisions |
|---|---|---|
| Authentication & RBAC | `auth`, `authentication`, `session`, `user` | Argon2id, server-side sessions (30 min idle / 8 h absolute), `RequireAnyRole` + trusted-Origin middleware |
| Facilities & schedules | `facility`, `seed` | **Strategy** pattern for audience eligibility; every write is audited in the same transaction |
| Padel booking | `padel` | 5-minute holds; checkout through a **Unit of Work + Abstract Factory** so booking and wallet debit share one `pgx.Tx`; background `HoldCleanerWorker` goroutine |
| Wallet | `wallet` | Double-entry ledger, balances derived from entries; **deadlock-free locking in sorted-UUID order**; idempotent references; **Adapter** for JazzCash |
| Memberships | `membership` | 30-day passes on a half-open interval `[T, T+30d)`; contiguous renewal |
| Events & blockouts | `event` | Campus events with `FOR UPDATE` facility locking, atomic blockouts, and 100% wallet refund on cancelled overlapping bookings |
| Content | `content` | Draft → published state machine with audit log |
| Shared | `database`, `config` | Pool, goose migrations (15), `RollbackUnlessCommitted` transaction cleanup |

Design and pattern rationale: `backend/GIKI_SPORTS_COMPLEX_BACKEND_DESIGN.md`, `docs/padel-booking-design.md`,
`docs/wallet-ledger-design.md`. Thread-safety strategy: `docs/m3-test-execution-and-coverage.md` §5.

Frontend: React 19 + TypeScript + Vite + Tailwind CSS v4. Routes are lazy-loaded.

---

## Getting started

**Prerequisites:** Go (version in `backend/go.mod`), Node 20+, Docker Desktop.

```bash
# 1. Configuration: copy and set DB_PASSWORD (any non-empty local value)
cp .env.example .env

# 2. Database: PostgreSQL 17 on 127.0.0.1:${DB_PORT:-5434}
docker compose up -d

# 3. Schema + demo data
cd backend
go run ./cmd/migrate up
go run ./cmd/seed --campus                              # 11 GIKI facilities + weekly schedules
go run ./cmd/provision-dev-user --dev --preset student  # also: --preset director
go run ./cmd/fund-dev-wallet --dev --preset student     # dev wallet credit (in-app cashier top-up via POST /api/wallet/top-up/cash, see FR-05)

# 4. API server → http://localhost:8081  (PORT in .env)
go run .

# 5. Frontend (new terminal) → http://localhost:5173, proxies /api to :8081
cd frontend
npm ci
npm run dev
```

Health checks: `GET /api/health` (process up), `GET /api/ready` (database reachable).

---

## Testing

| Suite | Command | Needs |
|---|---|---|
| Backend unit tests | `cd backend && go test ./internal/...` | nothing |
| **Full backend suite** (unit + PostgreSQL integration, race detector, coverage). This is what CI runs. | `cd backend && go run ./cmd/migrate up && go test -tags integration -race -p 1 -coverprofile=coverage.out ./internal/...` | Postgres from step 2 and `.env` |
| Frontend tests + coverage | `cd frontend && npx vitest run --coverage` | nothing |
| Formatting / vet gates | `gofmt -l backend/internal backend/cmd` (must print nothing), `go vet -tags integration ./...` | |

Integration suites create and drop a **disposable database per test**, and they assert that the dev
database is never modified. Run the migrations against the dev DB first.

**Current results (final M3 build):** 772/772 backend tests (315 test functions + 457 subtests across 15 packages) and 271/271 frontend tests (19 files) pass. Core business-logic coverage is 75.5% (3,077 / 4,074 statements); frontend statement coverage is 86.14%. Evidence is in `docs/evidence/m3/`.

### CI

`.github/workflows/ci.yml` runs on every push and every PR to `main`:
backend: `go mod verify` → gofmt gate → `go vet` → migrations on a Postgres 17 service → `go test -tags integration -race` with coverage;
frontend: `npm ci` → `tsc -b && vite build` → Vitest with coverage.
Coverage summaries are posted to the job summary, and the profiles are uploaded as artifacts.

---

## REST API

All routes are under `/api`. Mutating routes need a session cookie (`POST /api/auth/login`) and a
trusted `Origin` header. Admin routes need the `sports_director` or `super_admin` role.

| Area | Routes |
|---|---|
| Auth | `POST /auth/login`, `GET /auth/me`, `POST /auth/logout` |
| Facilities | `GET /facilities`, `GET /facilities/:slug`; admin: `POST /facilities`, `PATCH /facilities/:slug`, `POST /facilities/:slug/schedules`, `PUT`/`DELETE /facilities/:slug/schedules/:id` |
| Padel | `GET /padel/facilities`, `GET /padel/slots`, `POST /padel/slots/:id/hold`, `POST /padel/slots/:id/release-hold`, `POST /padel/checkout`, `POST /padel/bookings/:id/cancel`, `POST /padel/bookings/verify-ticket` (409 if a code matches several bookings: send `bookingId`); admin: `POST /admin/padel/slots/generate`, `PATCH /admin/padel/slots/:id`, `POST /admin/padel/bookings/:id/cancel` |
| Wallet | `GET /wallet/me`, `POST /wallet/top-up/initiate`, `POST /wallet/top-up/cash` (cashier), `POST /wallet/top-up/jazzcash/callback` |
| Events | `GET /events`; admin: `POST /admin/events`, `POST /admin/events/:id/cancel` |
| Memberships | `GET /memberships/plan`, `GET /memberships/me`, `POST /memberships/purchase`; admin: `GET /admin/memberships`, `PUT`/`PATCH /admin/membership/plan` |
| Content | `GET /content/announcements`, `GET /content/achievements`; admin: `GET`/`POST /admin/content/drafts`, `GET`/`PUT /admin/content/drafts/:id`, `POST /admin/content/drafts/:id/publish`, `POST /admin/content/upload` |
| Legacy prototype (JSON file store, not used by the current UI) | `GET`/`POST /bookings`, `DELETE /bookings/:id`, `GET /achievements`, `GET /announcements`, `GET /stats` |

Request/response contracts: `docs/facility-api.md`, `docs/authentication-http.md`, `docs/padel-booking-design.md`.

---

## Repository layout

```text
backend/
  main.go                 server wiring, routes, background worker lifecycle
  cmd/                    migrate, seed, provision-dev-user, fund-dev-wallet
  internal/<module>/      handler, service, repository, model, *_test.go (+ *_integration_test.go)
  migrations/             00001 … 00015 (goose)
frontend/src/             pages/, components/, context/, api.ts, test/
docs/                     design docs, M2/M3 quality reports, docs/evidence/m3/ (tool output)
.github/workflows/ci.yml  CI pipeline
```

## Quality documentation (SE431)

| Milestone 3 artefact | File |
|---|---|
| Test execution, coverage, concurrency & failure injection | `docs/m3-test-execution-and-coverage.md` |
| Refactoring (before/after) | `docs/m3-refactoring-report.md` |
| Final audit & CAPA closure | `docs/m3-final-audit-and-capa.md` |
| Final risk register | `docs/m3-final-risk-register.md` |
| GQM measurement program | `docs/m3-gqm-measurement-program.md` |
| RTM v3 | `docs/m3-rtm-v3.md` |
| SCM workflow & contribution plan | `docs/m3-scm-and-contribution-plan.md` |
| AI usage log | `docs/ai-usage-log.md` |
| M2 artefacts (inspection, static analysis, V&V, test design) | `docs/m2-*.md` |
