# SE423 — Software Construction & Development: Milestone 3 Final Report

> **Superseded.** This is an earlier working draft. The submitted Milestone 3 report is `docs/submission/SE423_M3_Final_Report.md` (PDF alongside it), which carries the final figures: 772/772 backend tests, 271/271 frontend tests, 75.5% core backend coverage and 86.14% frontend statement coverage. Where this draft differs, the submission report and `docs/evidence/m3/` are authoritative.

**Project:** GIKI Sports Complex Web Application  
**Repository:** `https://github.com/ArmanWali/Giki-Sports-Complex`  
**Milestone:** Milestone 3 — Final Integrated System, TDD, Refactoring, CI & Demo (50% of project grade)  
**Team Roster & Module Ownership:**
- **Zohaib Malik (2023787)** — SE423 M3 Lead / Integrator; `auth`/`authentication`/`session`/`user`, `padel` (Abstract Factory / Unit of Work, `HoldCleanerWorker`), `wallet` (double-entry ledger, JazzCash Adapter)
- **Arman Wali (2023129)** — `facility` & `seed` (Strategy pattern), `membership` (30-day pass validity), goose migrations (`00001`–`00015`), GitHub Actions CI pipeline
- **Abdullah Zia (2023050, `abdullahx404`)** — `content` (announcements/achievements draft → publish state machine, audit logging, image URL validation) & React 19 / TypeScript / Tailwind v4 Frontend (`frontend/src/`)

---

## 1. Final System Completeness & Correctness (Rubric: 20%)

The GIKI Sports Complex system is a **modular monolith** backed by **Go (Fiber v2)** + **PostgreSQL 17** (`pgx/v5`, `goose` migrations `00001`–`00015`) and a **React 19 + TypeScript + Vite + Tailwind CSS v4** frontend.

### 1.1 Implemented Functional Modules (≥ 4 Required; 7 Delivered)

| Module | Backend Package(s) | Frontend Page(s) / Component(s) | Core Business Logic |
|---|---|---|---|
| **Authentication & RBAC** | `auth`, `authentication`, `session`, `user` | `Login.tsx`, `AuthContext.tsx`, `Navbar.tsx` | Argon2id password hashing, dummy-hash timing mitigation, server-side sessions (30-min idle / 8-hr absolute), `RequireAnyRole`, `RequirePermission(cashier)`, trusted-`Origin` CSRF guard |
| **Facilities & Schedules** | `facility`, `seed` | `Home.tsx`, `FacilitiesGrid.tsx`, `FacilityCard.tsx`, `FacilityDetail.tsx`, `FacilityModals` | 11 seeded GIKI facilities, weekly student/faculty schedules, **Strategy pattern** (`EligibilityPolicy`), transactional `audit_logs` on every write |
| **Padel Court Booking** | `padel` | `PadelBooking.tsx`, `TimePicker.tsx` | 5-minute exclusive slot holds (`SELECT ... FOR UPDATE`), idempotent checkout via **Unit of Work + Abstract Factory** sharing one `pgx.Tx` with `wallet`, ticket check-in with ambiguity detection (`409` on 4-digit collision), background `HoldCleanerWorker` |
| **Digital Wallet & Top-Up** | `wallet`, `devwallet` | `Wallet.tsx` | Double-entry ledger (`wallet_transactions` + `wallet_entries`), derived balances, **sorted-UUID lock ordering**, idempotency keys, **Adapter pattern** for JazzCash initiation/webhooks, cashier cash top-up (`POST /api/wallet/top-up/cash`) |
| **Gym Memberships** | `membership` | `Membership.tsx` | 30-day passes on half-open interval `[T, T+30d)`, contiguous early renewal, atomic wallet debit + membership grant |
| **Director Content & Audit** | `content` | `AdminContent.tsx`, `DraftEditor.tsx`, `AnnouncementsSection.tsx`, `AchievementsSection.tsx` | Draft → Published state machine (`ValidateForPublish`), strict image URL validation & trimming (`CON-T1`/`CON-T2`), atomic `audit_logs` insertion, public feeds with `AbortController` & retry |
| **Shared Infrastructure** | `database`, `config` | `api.ts`, `types.ts`, `StatsStrip.tsx`, `NotFound.tsx` | `pgxpool` connection pooling, `goose` migrations (`00001`–`00015`), `database.RollbackUnlessCommitted` using `context.WithoutCancel` |

### 1.2 Section 3.1 Minimum Requirements Compliance Matrix

| §3.1 Requirement | How Satisfied | Verifiable Evidence |
|---|---|---|
| ≥ 4 distinct functional modules | 7 domain modules (`auth`, `facility`, `padel`, `wallet`, `membership`, `content`, `frontend`) | `backend/internal/*`, `frontend/src/pages/*` |
| SOLID principles | SRP, OCP, LSP, ISP, DIP applied across handlers, services, repositories, and policies | §6 below |
| ≥ 3 design patterns (≥1 creational, ≥1 structural/behavioral) | **Abstract Factory + Unit of Work** (`padel`), **Strategy** (`facility`), **Adapter** (`wallet` JazzCash), **State Machine** (`content`) | §6 below |
| Genuine concurrency + thread-safety strategy | `HoldCleanerWorker` goroutine, 50-contender checkout, sorted-UUID deadlock prevention | §4 below |
| Defensive coding & structured error handling | Strict JSON decoding (`DisallowUnknownFields`), body size limits (413/415), typed domain errors (`respondDraftError` table) | `facility/request.go`, `content/errors_http.go` |
| Persistent data layer with defined schema | PostgreSQL 17 with 15 `goose` migrations and `CHECK` / `UNIQUE` / `FK` constraints | `backend/migrations/00001`–`00015` |
| TDD automated test suite ≥ 60% core logic | **73.3%** backend core business logic (2539/3463 stmts), **80.96%** frontend statements; `[RED]`/`[GREEN]`/`[REFACTOR]` commits | §2 below |
| Hosted Git repo with individual attribution | `ArmanWali/Giki-Sports-Complex` with `.mailmap` unifying Arman, Zohaib, Abdullah | `git shortlog -sne` |
| CI pipeline on push | `.github/workflows/ci.yml` running Postgres 17, `gofmt`, `go vet`, `-race`, Vitest + coverage | §5 below |

---

## 2. TDD Test Suite & Coverage (Rubric: 15%)

### 2.1 Measured Coverage & Execution Results

- **Backend (Go `go test -tags integration -race -count=1 -p 1 -covermode=atomic ./internal/...`):**
  - **14 packages**, **293 test functions + 403 subtests = 696 tests**, **696 passed / 0 failed** (see `docs/evidence/m3/backend-test-summary.txt`).
  - **Core business logic (9 domain packages): 73.3% (2539/3463 statements)** — exceeds the ≥ 60% requirement by +13.3 percentage points.
  - Per-package breakdown: `authentication` 90.5%, `auth` 87.6%, `user` 87.5%, `session` 80.6%, `content` 78.9%, `padel` 76.4%, `membership` **69.9%** (closed `OPEN-02` from 56.7% via `handler_test.go`), `facility` 67.2%, `wallet` 67.2%.
- **Frontend (Vitest + `@vitest/coverage-v8`):**
  - **15 test files**, **231 tests**, **231 passed / 0 failed**.
  - **Statements: 80.96% (7062/8722)** · **Branches: 80.93% (1320/1631)** · **Functions: 58.13% (175/301)** · **Lines: 80.96%**.

### 2.2 Verifiable Red-Green-Refactor (`[RED]` → `[GREEN]` → `[REFACTOR]`) Commit Trail

All M3 feature, bug-fix, and refactoring work preserved merge commits (no squash-merging) so the TDD sequence remains inspectable in `git log`:

- **Content Image URL Trimming (`CON-T1`, `CON-T2` — Abdullah):**
  - `ad630b9`: `test(content): pin image URL limits and upload handler rejections (CON-T1)`
  - `aa82715`: `test(content): whitespace-only image URLs must be dropped and entries trimmed [RED]`
  - `dc80a23`: `fix(content): trim image URLs and drop whitespace-only entries (CON-T2) [GREEN]`
- **Rollback Helper (`RF-02` — Zohaib):**
  - `test(database): specify RollbackUnlessCommitted behaviour [RED]` → `feat(database): add RollbackUnlessCommitted helper [GREEN]` → `refactor: replace 20 swallowed tx.Rollback calls with shared helper (RF-02, CAPA-04) [REFACTOR]`
- **HoldCleanerWorker Race (`TE-DEF-03`/`04` — Zohaib):**
  - `test(padel): concurrent Start/Stop restart regression test [RED]` (saved log `TE-DEF-03-red-before-fix.txt`) → `fix(padel): serialise worker Start/Stop and make test double thread-safe [GREEN]` (`TE-DEF-03-green-after-fix.txt`)
- **Facility Request Helpers (`RF-01` — Arman):**
  - `test(facility): pin strict JSON decoding, slug and timestamp parsing [RED]` → `feat(facility): extract request helpers [GREEN]` → `refactor(facility): remove 4 duplicated decode blocks and nested parsing (RF-01) [REFACTOR]`
- **Content Error Mapping (`RF-03` — Zohaib):**
  - `7995e69` `[RED]` → `fb5125a` `[GREEN]` → `d7640d4` `[REFACTOR]`
- **Frontend UI & Navbar Tests (`FE-T1`, `FE-T2`, `FE-T3` — Abdullah):**
  - `d29166c` (`StatsStrip`, `NotFound`, `AchievementsSection`), `2b0ec9c` (`AnnouncementsSection`), `a96135c` (`Navbar`)

### 2.3 Test Relevance & Effectiveness Beyond Percentage

- **Mutation Testing (`MUT-01`):** Disabling sorted-UUID lock ordering in `wallet.PostTransactionTx` is immediately killed by `TestWalletService_BidirectionalTransfers_NoDeadlock_M3` with `SQLSTATE 40P01 (deadlock detected)` (`docs/evidence/m3/MUT-01-lock-ordering-disabled.txt`).
- **Race Detector (`-race`):** Uncovered `TE-DEF-03` (production race in `HoldCleanerWorker.Start`) and `TE-DEF-04` (test double race), both fixed and verified under `-race -count=5`.

---

## 3. Refactoring & Code-Smell Remediation (Rubric: 15%)

Full before/after details and McCabe cyclomatic complexity (`CC`) AST tool outputs are in `docs/m3-refactoring-report.md` and `docs/evidence/m3/complexity-*.txt`.

| ID | Smell & Location | Before | After | Behaviour Preservation |
|---|---|---|---|---|
| **RF-01** | Duplicated JSON decode/size/Content-Type blocks (4×), slug parsing (3×), arrow-code timestamps in `facility/handler.go` | `handler.go` 852 lines; `UpdateFacility` CC 33 / 175 lines | Extracted `facility/request.go` (`decodeStrictJSON`, `parseFlexibleTimestamp`, `optionalClearable`); `handler.go` 679 lines; `UpdateFacility` CC 22 / 113 lines | `TestDecodeStrictJSON` (10 cases), `TestSlugParam`, `TestParseFlexibleTimestamp`, `TestOptionalClearable` + all 4 HTTP integration suites green |
| **RF-02** | 20 swallowed `_ = tx.Rollback(ctx)` / `defer tx.Rollback(ctx)` calls across 9 packages | 4 inconsistent idioms; cancelled request ctx broke rollback in 8 packages | Unified `database.RollbackUnlessCommitted(ctx, tx, op)` using `context.WithoutCancel(ctx)` with 2 s timeout | `TestRollbackUnlessCommitted` (4 cases incl. cancelled ctx) + full `-race` integration suite green |
| **RF-03** | 4 duplicated `errors.As`/`errors.Is` chains & principal extraction in `content/handler.go` | `handler.go` 522 lines; `UpdateDraft` CC 21; `PublishDraft` CC 18 | Table-driven `respondDraftError` (`draftErrorRules`, 422 before 400 documented) & `auditFromPrincipal` in `content/errors_http.go`; `handler.go` 393 lines; `UpdateDraft` CC 11 | `TestRespondDraftError_Mapping` (9 cases) + `TestRespondDraftError_DoesNotLeakInternalDetails` + all `content` suites green |

**Repo-wide complexity trend:** 349 → 361 functions, average CC **5.09 → 4.87**, functions with `CC > 10` reduced **54 → 52**.

---

## 4. Concurrency Correctness & Robustness (Rubric: 10%)

### 4.1 Thread-Safety Mechanisms
1. **Pessimistic Row Locking + Idempotency Re-check (`padel`):** `LockSlotForBooking` (`SELECT ... FOR UPDATE`) serializes concurrent checkout contenders; `FindBookingByIdempotency` is re-checked inside the lock (`CAPA-01`).
2. **Sorted-UUID Deadlock Prevention (`wallet`):** `PostTransactionTx` sorts account UUIDs canonically before acquiring row locks, preventing AB/BA circular waits.
3. **Serialized Background Goroutine (`padel.HoldCleanerWorker`):** `Start()` and `Stop()` both acquire `stopMu`, channel references are passed by value to `loop()`, and `WaitGroup` ensures clean shutdown (`TE-DEF-03`).

### 4.2 Concurrency & Injected-Failure Verification Matrix

| Scenario | Test Name | Fault / Contention Injected | Verified Outcome |
|---|---|---|---|
| **C-01** | `TestCheckout_Concurrency_50Contenders_Integration` | 50 goroutines race for the same padel slot | Exactly 1 booking created, 1 wallet debit |
| **C-02** | `TestWalletService_ConcurrentDebitsCannotBothBeFunded` | 10 concurrent debits of full balance | Exactly 1 succeeds, 9 × `ErrInsufficientFunds`, balance 0 |
| **C-03** | `TestWalletService_BidirectionalTransfers_NoDeadlock_M3` | 40 concurrent A↔B transfers | Zero `40P01` deadlocks; total money conserved |
| **C-04** | `TestHoldCleanerWorker_ConcurrentStartStopRestart` | 8 goroutines × 50 Start/Stop cycles | Zero data races (`-race -count=5`), zero panics/hangs |
| **FI-01** | `TestWalletService_ForcedFailureOnSecondEntryRollsBackAtomically` | Forced error on 2nd ledger entry | Full tx rollback; zero partial balance movement |
| **FI-02** | `TestWalletService_ClientCancellationMidTransaction_RollsBack_M3` | `context.Cancel` mid-tx before `COMMIT` | Clean rollback; subsequent retry succeeds |
| **FI-03** | `TestHoldCleanerWorker_SurvivesSweepFailures_InjectedFailure` | 3 consecutive DB errors in sweep | Logged `[WARN]`; worker stays alive; 4th sweep succeeds |
| **FI-04** | `TestWalletService_DatabaseUnavailable_FailsCleanly_M3` | Closed DB pool (`pool.Close()`) | Wrapped infra error returned cleanly; no panic |
| **FI-05** | `TestPostgresRepository_PublishDraft_ForcedAuditFailure_Rollback` | Forced `audit_logs` insert failure on publish | Draft publish rolled back atomically |

---

## 5. CI/Build Pipeline (Rubric: 10%)

`.github/workflows/ci.yml` executes automatically on every push and pull request to `main`:
- **`backend-ci` (Ubuntu + PostgreSQL 17 service):** `go mod verify` → `gofmt -l ./internal ./cmd` (blocking) → `go vet -tags integration ./...` → `go run ./cmd/migrate up` → `go test -tags integration -race -count=1 -p 1 -timeout 15m -coverprofile=coverage.out -covermode=atomic ./internal/...` → coverage summary & artifact upload (`backend-coverage`).
- **`frontend-ci` (Node 20):** `npm ci` → `npm run build` (`tsc -b && vite build`) → `npx vitest run --coverage` → JSON coverage summary & artifact upload (`frontend-coverage`).

Multiple genuine green CI runs (including red-then-green PR #15 runs `47520123154` → `47520514298`, PR #16 `47520130660`/`47520816159`/`47524176592`, and Abdullah's `47514961175`/`47515099510`) are recorded in `docs/m3-test-execution-and-coverage.md` §7.

---

## 6. Architecture, SOLID & Pattern Integrity (Rubric: 10%)

- **Single Responsibility (SRP):** Handlers (`facility/handler.go`, `content/handler.go`) only parse/validate HTTP & map domain errors (`facility/request.go`, `content/errors_http.go`); services enforce business invariants; repositories isolate SQL.
- **Open/Closed (OCP):** `facility.EligibilityPolicy` (Strategy) allows adding new slot eligibility rules without modifying `facility.Service`; `content.draftErrorRules` table allows adding error mappings without editing 4 handler functions.
- **Liskov Substitution (LSP):** `MockPaymentAdapter` and `JazzCashAdapter` implement the same `wallet.PaymentGateway` interface.
- **Interface Segregation (ISP):** `padel` transactional repositories are split into focused interfaces (`BookingRepository`, `LedgerRepository`) instantiated per-tx by `TransactionRepositoryFactory` (Abstract Factory).
- **Dependency Inversion (DIP):** Services depend on repository/gateway interfaces, enabling unit testing with mocks (`mockRepository`, `MockPaymentAdapter`) and integration testing against real PostgreSQL 17.

---

## 7. Final Documentation (Rubric: 10%)

All documentation is synchronized with the final codebase:
- `README.md` — architecture, prerequisites, local setup, testing commands, REST API reference.
- `docs/m3-implementation-guide.md` — Abdullah's step-by-step M3 completion log.
- `docs/m3-refactoring-report.md` — before/after code & complexity metrics (`RF-01`..`RF-03`).
- `docs/m3-test-execution-and-coverage.md` — full backend/frontend test counts, coverage, concurrency/FI evidence, and CI runs.
- `docs/SE431_Milestone_3_Report.md` — full SQA Milestone 3 report.

---

## 8. Live Demo & Individual Q&A Guide (Rubric: 10%)

- **Abdullah Zia (`content` + React Frontend):**
  - Defends the `content` draft → publish state machine (`ValidateForPublish`), image URL trimming/limit enforcement (`CON-T1`/`CON-T2`), `RF-03` rule ordering (`IncompleteDraftError` 422 before `ErrInvalidInput` 400), `React.lazy` + `Suspense` route splitting (509 kB → 328.95 kB), and frontend Vitest UI state/Navbar tests (`FE-T1`–`FE-T3`).
- **Arman Wali (`facility`, `membership`, CI):**
  - Defends `EligibilityPolicy` Strategy pattern, `RF-01` request helpers, `membership` half-open `[T, T+30d)` renewal & `AUD-12` basis paths, and `.github/workflows/ci.yml`.
- **Zohaib Malik (`auth`, `padel`, `wallet`):**
  - Defends Abstract Factory / Unit of Work shared `pgx.Tx`, sorted-UUID lock ordering (`40P01` mutation kill), `HoldCleanerWorker` `stopMu` + channel copy fix (`TE-DEF-03`), 4-digit check-in collision `409` (`AUD-02`), and `RF-02` `context.WithoutCancel`.
