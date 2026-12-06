---
title: "SE423 Software Construction and Development — Milestone 3 Final Report"
subtitle: "GIKI Sports Complex Management System"
---

::: {.cover-meta}

| | |
|---|---|
| **Course** | SE423 Software Construction and Development (joint project with SE431) |
| **Milestone** | M3 (Week 13): final integrated system, TDD, refactoring, CI and demo |
| **Team** | Arman Wali (2023129), Zohaib Malik (2023787), Abdullah Zia (2023050) |
| **Repository** | https://github.com/ArmanWali/Giki-Sports-Complex |
| **Baseline measured** | 2026-12-05, `main` at commit `11a90e2` |
| **Prepared by** | Abdullah Zia (content module and React frontend owner) |

:::

# 1. Executive summary

The GIKI Sports Complex system is a modular monolith: a Go (Fiber v2) REST API over PostgreSQL 17 and a
React 19 + TypeScript + Tailwind v4 frontend. It lets students and staff view facilities and schedules, hold and
book padel courts, pay from a double-entry wallet, buy gym passes, read announcements and achievements, and lets
administrators run events that block facilities and refund the affected bookings.

| Rubric criterion (SE423 M3) | Weight | Status | Section |
|---|---|---|---|
| Final system completeness and correctness | 20 | 7 domain modules complete and integrated | §3, §4 |
| TDD test suite and coverage | 15 | 772 backend and 271 frontend tests; core coverage 75.5% against a 60% requirement | §10 |
| Refactoring and code-smell remediation | 15 | 3 smells corrected with before/after evidence and green tests | §11 |
| Concurrency correctness and robustness | 10 | 5 concurrency scenarios and 5 injected failures tested | §7 |
| CI / build pipeline | 10 | Build, format, vet, race-checked tests and coverage on every push | §12 |
| Architecture, SOLID and pattern integrity | 10 | Abstract Factory with Unit of Work, Strategy, Adapter, State machine | §5, §6 |
| Final documentation | 10 | README, SQAP, reports, evidence files | §13 |
| Live demo and individual Q&A | 10 | Owner defence topics and demo script | §14 |

# 2. System and users

| User | What they do |
|---|---|
| Student | Browse facilities and timetables, hold and book padel slots, top up and spend wallet money, buy a gym pass |
| Faculty | Same, with faculty priority windows |
| Cashier | Credit a wallet with cash (permission `cashier`) |
| Sports director / admin | Edit facilities and schedules, publish announcements and achievements, create events and blockouts, cancel bookings with refund |

# 3. Architecture

## 3.1 Technology and layout

| Layer | Technology |
|---|---|
| Backend | Go, Fiber v2, `pgx/v5` connection pool, `goose` migrations |
| Database | PostgreSQL 17 (docker compose, port 5434) |
| Frontend | React 19, TypeScript, Vite, Tailwind CSS v4, React Router |
| Tests | Go `testing` with the `integration` build tag; Vitest and React Testing Library |
| CI | GitHub Actions: `backend-ci` (PostgreSQL 17 service) and `frontend-ci` (Node 20) |

Each backend package under `backend/internal/` follows the same shape: `model` (entities and rules), `service`
(business logic), `repository` (SQL), `handler` (HTTP). Handlers parse and validate, services decide, repositories
persist. Dependencies point inward through interfaces.

## 3.2 Modules and ownership

| Module | Backend packages | Frontend | Owner |
|---|---|---|---|
| Authentication and RBAC | `auth`, `authentication`, `session`, `user` | `Login.tsx`, `AuthContext.tsx`, `Navbar.tsx` | Zohaib |
| Facilities and schedules | `facility`, `seed` | `Home.tsx`, `FacilitiesGrid.tsx`, `FacilityCard.tsx`, `FacilityDetail.tsx` | Arman |
| Padel court booking | `padel` | `PadelBooking.tsx`, `TimePicker.tsx` | Zohaib |
| Wallet and top-up | `wallet`, `devwallet` | `Wallet.tsx` | Zohaib |
| Gym memberships | `membership` | `Membership.tsx` | Arman |
| Announcements and achievements (content) | `content` | `AdminContent.tsx`, `DraftEditor.tsx`, `AnnouncementsSection.tsx`, `AchievementsSection.tsx` | Abdullah |
| Events and blockouts | `event` | `Events.tsx` | Zohaib |
| Shared infrastructure | `database`, `config` | `api.ts`, `types.ts` | all |

## 3.3 Data layer

PostgreSQL schema `giki_sports`, 15 goose migrations, each reversible:

| # | Migration | Purpose |
|---|---|---|
| 00001 | `create_giki_sports_schema` | Schema and extensions |
| 00002 | `create_facilities_and_schedules` | Facilities and weekly schedules |
| 00003 | `create_users_and_sessions` | Users, roles, server-side sessions |
| 00004 | `create_audit_logs` | Append-only audit trail |
| 00005 | `create_content_items` | Announcements and achievements |
| 00006 | `create_wallet_ledger` | Wallets, transactions, entries |
| 00007 | `create_padel_booking_tables` | Slots, bookings, idempotency records |
| 00008 | `create_gym_memberships_tables` | Membership passes |
| 00009 | `add_image_urls_to_content_items` | Image URL list for content |
| 00010 | `expand_schedule_audiences` | More audience types |
| 00011 | `drop_facility_location` | Removes a dead column (static-analysis finding SA-03) |
| 00012 | `add_facility_status_enhancements` | Facility status values |
| 00013 | `create_gym_membership_plans` | Plan catalogue |
| 00014 | `create_user_permissions` | Permission grants such as `cashier` |
| 00015 | `create_events_and_blockouts` | Events and facility blockouts |

Integrity is enforced by the database as well as by code: `CHECK`, `UNIQUE` (including the user and idempotency-key
pair for checkout) and foreign-key constraints.

# 4. Section 3.1 minimum requirements

| Requirement | How it is met | Evidence |
|---|---|---|
| At least 4 modules with real business logic | 7 domain modules (table in §3.2) | `backend/internal/*` |
| SOLID with justification | §6 | `docs/m3-refactoring-report.md` |
| At least 3 patterns, one creational and one structural or behavioural | Abstract Factory with Unit of Work, Strategy, Adapter, State machine | §5 |
| Genuine concurrency with a thread-safety strategy | 50-contender checkout, background hold cleaner, sorted lock ordering | §7 |
| Defensive programming and structured exceptions | Strict JSON, size and content-type guards, typed domain errors mapped to HTTP codes | §8 |
| Persistent layer with defined schema | PostgreSQL, 15 migrations | §3.3 |
| TDD suite covering at least 60% of core logic | 75.5% backend core, 86.14% frontend statements | §10 |
| Hosted Git repository with attributable history | GitHub, `.mailmap`, 19 merged pull requests | §14 |
| CI that builds and tests on push | `.github/workflows/ci.yml` | §12 |

# 5. Design patterns

| Pattern | Category | Where | Problem solved | Rejected alternative |
|---|---|---|---|---|
| **Abstract Factory** with **Unit of Work** | Creational | `padel/unit_of_work.go`: `TransactionRepositoryFactory` supplies `BookingRepository` and `LedgerRepository`; `UnitOfWork.Execute` owns the transaction | A booking and its payment must commit or roll back together, so both repositories must share one database transaction | Building each repository inside the booking and wallet services separately was rejected: it repeats setup and makes related writes in separate transactions easy to introduce. Passing raw transaction pointers across package boundaries was rejected because it leaks persistence detail into services. |
| **Strategy** | Behavioural | `facility/policy.go`: `EligibilityPolicy` with `Audience()` and `Evaluate(AccessRequest)`; student, faculty, team and general policies | Each audience has its own access and priority rules that change independently | One method with conditionals for every group was rejected: a new group (for example alumni) would force changes and re-testing of the scheduling code. |
| **Adapter** | Structural | `wallet/adapter.go`: `PaymentGateway` interface, `JazzCashAdapter`, `MockPaymentAdapter` | Provider request and webhook formats must not leak into ledger logic, and tests need an offline gateway | Calling the gateway directly from the wallet service was rejected: it would mix network and provider formats with financial rules. |
| **State machine** | Behavioural | `content/model.go`: draft to published with `ValidateForPublish` | Incomplete drafts are allowed, but only complete ones may be published | Not recorded in the M2 report. The design reason is that FR-07 allows saving partial drafts and only publishing needs a complete item. |

The Unit of Work contract is documented on the factory: every repository from one factory is bound to the same
transaction, locks taken by one are held for the other, and callers must not keep a factory after the callback returns.
The event module also defines its own `UnitOfWork` so that cancelling bookings, refunding and writing the audit row
happen in one transaction.

# 6. SOLID

| Principle | Where applied | Why |
|---|---|---|
| Single responsibility | Handlers only parse and map errors (`facility/request.go`, `content/errors_http.go`); services hold rules; repositories hold SQL | Each reason to change lives in one place |
| Open / closed | New eligibility rule means a new `EligibilityPolicy`; new content error mapping means a new row in `draftErrorRules` | Extension without editing tested code |
| Liskov substitution | `JazzCashAdapter` and `MockPaymentAdapter` are interchangeable behind `PaymentGateway` | Tests and the demo use the mock without special cases |
| Interface segregation | `BookingRepository` (slots and bookings) and `LedgerRepository` (wallet transfers) are separate, small interfaces | A service sees only what it needs |
| Dependency inversion | Services depend on repository and gateway interfaces, and tests use fakes or a real database | Unit tests run without a database; integration tests run against PostgreSQL |

# 7. Concurrency and thread safety

## 7.1 Strategy

1. **Row locking with an idempotency re-check (`padel`).** `LockSlotForBooking` runs `SELECT … FOR UPDATE`, so contenders for
   one slot queue up. The idempotency lookup is repeated inside the lock (CAPA-01), so a retry sees the first request's result.
2. **Sorted lock ordering (`wallet`).** `PostTransactionTx` locks wallet rows in canonical UUID order, which prevents AB/BA
   deadlocks. Mutation MUT-01 removes the ordering and the bidirectional test fails with `SQLSTATE 40P01`.
3. **Serialised background worker (`padel.HoldCleanerWorker`).** `Start` and `Stop` both take `stopMu`, channels are passed to the
   loop by value, and a wait group makes shutdown clean (TE-DEF-03).
4. **Single transaction per business action.** Facility row lock, booking cancellation, refund and audit row in the event module commit together.

## 7.2 Verification

| ID | Test | Injected condition | Outcome |
|---|---|---|---|
| C-01 | `TestCheckout_Concurrency_50Contenders_Integration` | 50 goroutines, one slot | 1 booking, 1 debit |
| C-02 | `TestWalletService_ConcurrentDebitsCannotBothBeFunded` | 10 debits of the whole balance | 1 succeeds, 9 insufficient funds |
| C-03 | `TestWalletService_BidirectionalTransfers_NoDeadlock_M3` | 40 opposite transfers | No deadlock, money conserved |
| C-04 | `TestHoldCleanerWorker_ConcurrentStartStopRestart` | 8 goroutines, 50 cycles | No race, panic or hang |
| FI-01 | `…ForcedFailureOnSecondEntryRollsBackAtomically` | Error on the second ledger entry | Full rollback |
| FI-02 | `…ClientCancellationMidTransaction_RollsBack_M3` | Context cancelled before COMMIT | Nothing persisted, retry works |
| FI-03 | `…SurvivesSweepFailures_InjectedFailure` | 3 consecutive sweep errors | Worker keeps running |
| FI-04 | `…DatabaseUnavailable_FailsCleanly_M3` | Closed pool | Wrapped error, no panic |
| FI-05 | `…PublishDraft_ForcedAuditFailure_Rollback` | Audit insert fails | Publish rolled back |
| TC-FR-08 | event service test | Refund fails during blockout | Whole cascade rolled back |

Known limitation (TE-F2): FI-02 failed once in a full run and 3 times in 240 runs when six copies ran in parallel against
one database; the likely cause is a pooled connection keeping an expired read deadline after a cancelled commit. It is
recorded in the SQA report and no production code was changed.

# 8. Defensive programming and error handling

| Boundary | Defence |
|---|---|
| JSON bodies | Strict decoding that rejects unknown fields; size limit with 413 and content-type check with 415 (`facility/request.go`) |
| Uploads | Allowed image extensions only, at most 10 images per request and 10 MB per file; server body limit 25 MB (CON-F1) |
| Content | Title length and image URL count and length validated; whitespace-only URLs dropped and entries trimmed (CON-T2) |
| Domain errors | Typed errors mapped by a table (`respondDraftError`), with the 422 incomplete-draft rule evaluated before the generic 400 rule; internal details are never returned to the client |
| Authentication | Argon2id hashes, a dummy hash to avoid a timing side channel, server-side sessions (30 minutes idle, 8 hours absolute), role and permission middleware, trusted-origin check on mutating routes |
| Transactions | `database.RollbackUnlessCommitted` uses a detached context with a 2-second timeout, so a cancelled request still rolls back |
| Money | Integer paisa amounts, double-entry rows, derived balances, unique idempotency keys |
| Check-in | A shared 4-digit code that matches several bookings returns HTTP 409 instead of checking in an arbitrary one (AUD-02) |

# 9. Persistence

See §3.3. Migrations are applied with `go run ./cmd/migrate up` and were verified to revert and restore in
`docs/evidence/m3/QR-15-backup-restore-drill.txt`. Seed data installs 11 GIKI facilities and their schedules.

# 10. TDD, test suite and coverage

## 10.1 Results (race detector on, PostgreSQL integration included)

| Suite | Tests | Result |
|---|---|---|
| Backend, 15 packages | 772 (315 functions and 457 subtests) | all pass |
| Frontend, 19 files | 271 | all pass |

## 10.2 Coverage

| Backend package | Statements covered |
|---|---|
| authentication | 88.8% |
| content | 88.0% |
| auth | 87.6% |
| session | 80.6% |
| padel | 76.5% |
| user | 76.2% |
| wallet | 72.3% |
| event | 71.6% |
| membership | 69.9% |
| facility | 67.2% |
| **Core (10 domain packages)** | **75.5% (3077 of 4074)** |
| All internal packages | 75.3% |

Frontend (`frontend-final-81c3037-2026-12-06.txt`, after PR #20): statements 86.14%, branches 80.72%, functions 72.29%.

## 10.3 Red-green-refactor trail

Merge commits (no squash) keep the sequence visible in `git log`. Examples, each with saved evidence:

| Work | RED | GREEN | REFACTOR |
|---|---|---|---|
| RF-01 facility request helpers | pin strict decoding tests | extract `request.go` | remove 4 duplicated blocks |
| RF-02 rollback helper | specify `RollbackUnlessCommitted` | add helper | replace 20 swallowed rollbacks |
| RF-03 content error mapping | `7995e69` | `fb5125a` | `d7640d4` |
| TE-DEF-03 worker race | concurrent restart test, log saved | serialise Start/Stop | n/a |
| AUD-02 check-in ambiguity | failing test, log saved | 409 on ambiguity | n/a |
| FR-05 cashier top-up | `976a1b0` | `0b39d5b` | n/a |
| CON-T2 whitespace image URLs | `aa82715` | `dc80a23` | n/a |
| CON-F1 upload limit | `ce67b08` | `8ef4ae7` | n/a |
| FE-F1 unused component | `184fb14` | `adce117` | n/a |

## 10.4 Effectiveness beyond percentage

Mutation MUT-01 (lock ordering disabled) is killed by the bidirectional-transfer test. The race detector found one
production race and two test defects. Characterization tests of the content module found two real defects (CON-T2, CON-F1).

# 11. Refactoring and code-smell remediation

| ID | Smell and place | Before | After | Behaviour preserved by |
|---|---|---|---|---|
| RF-01 | Duplicated JSON decode, size and content-type blocks (4 times), slug parsing (3 times), nested timestamp parsing in `facility/handler.go` | 852 lines; `UpdateFacility` complexity 33, 175 lines | `facility/request.go` helpers; 679 lines; `UpdateFacility` complexity 22, 113 lines | `TestDecodeStrictJSON` (10 cases), `TestSlugParam`, `TestParseFlexibleTimestamp`, `TestOptionalClearable`, 4 HTTP integration suites |
| RF-02 | 20 swallowed `tx.Rollback` calls in 9 packages with 4 different idioms | A cancelled request context broke rollback in 8 packages | One `RollbackUnlessCommitted(ctx, tx, op)` helper | `TestRollbackUnlessCommitted` (4 cases, including a cancelled context) and the full race-checked suite |
| RF-03 | 4 duplicated `errors.As` chains and principal extraction in `content/handler.go` | 522 lines; `UpdateDraft` complexity 21, `PublishDraft` 18 | Table-driven `respondDraftError` in `errors_http.go`; 393 lines; `UpdateDraft` complexity 11 | `TestRespondDraftError_Mapping` (9 cases), `…DoesNotLeakInternalDetails`, all content suites |

Repository-wide (Go AST McCabe scan): 349 to 361 functions, average complexity 5.09 to 4.87, functions above 10 reduced from 54 to 52.
`padel.Service.Checkout` (complexity 33) is retained on purpose because changing the most concurrency-critical path late is riskier than the smell (risk R-16).

# 12. CI pipeline

`.github/workflows/ci.yml` runs on every push and pull request.

| Job | Steps |
|---|---|
| `backend-ci` (Ubuntu, PostgreSQL 17 service) | `go mod verify`; `gofmt -l` (blocking); `go vet -tags integration ./...`; `go run ./cmd/migrate up`; `go test -tags integration -race -count=1 -p 1 -timeout 15m -coverprofile … ./internal/...`; coverage summary and artifact |
| `frontend-ci` (Node 20) | `npm ci`; `npm run build` (`tsc -b && vite build`); `npx vitest run --coverage`; coverage artifact |

Evidence of genuine runs (more than 100 so far; 63 of 83 non-cancelled runs passed, including intentional red-then-green runs):

| Run | Commit | Backend | Frontend | Note |
|---|---|---|---|---|
| 1 | `e3f5d1b` | failure | success | M2: cookie max-age jitter |
| 2 | `977953c` | success | success | M2 fix |
| 3 | `5f76df9` | failure | success | `Truncate(time.Second)` violated a database constraint |
| 4 | `dc8ef03` | success | success | Truncation reverted |
| 5 | `0b39d5b` | success | success | Cashier top-up GREEN, race-checked |
| 12 | `397de9b` | success | success | Event module merged |
| 13 | `c2813bb` | success | success | Membership coverage |
| 97 | `ce67b08` | failure | failure | CON-F1 RED |
| 98 | `8ef4ae7` | success | failure | CON-F1 GREEN; frontend red only because the branch carried an unrelated RED commit |
| 101 | `e0a8b4c` | success | success | Both fixes in `main` |

# 13. Documentation

| Document | Content |
|---|---|
| `README.md` | Architecture, prerequisites, setup, test commands, API reference |
| `docs/m3-sqap.md` | IEEE 730 SQAP (17 sections) |
| `docs/m3-refactoring-report.md` | Before and after for RF-01 to RF-03 |
| `docs/m3-test-execution-and-coverage.md` | Test counts, coverage, concurrency evidence, CI runs |
| `docs/SE423_Milestone_3_Report.md`, `docs/SE431_Milestone_3_Report.md` | Working reports by the team |
| `docs/submission/*.pdf` | These two submission reports |
| `docs/evidence/m3/` | Raw tool output and saved RED/GREEN logs |

## 13.1 Setup

```
cp .env.example .env                                    # set DB_PASSWORD (any non-empty local value)
docker compose up -d                                    # PostgreSQL 17 on port 5434
cd backend && go run ./cmd/migrate up && go run ./cmd/seed --campus
go run ./cmd/provision-dev-user --dev --preset student  # also: --preset director
go run .                                                # API on http://localhost:8081
cd ../frontend && npm ci && npm run dev                 # UI on http://localhost:5173, proxies /api
```

# 14. Contribution, demo and Q&A

| Member | Owns | Defends |
|---|---|---|
| Abdullah Zia | `content`, React frontend | Draft-to-published state machine and `ValidateForPublish`; why the 422 rule precedes the 400 rule; image URL trimming; why the server body limit became 25 MB; route splitting with `React.lazy` (509 kB to about 332 kB); loading, error, retry and empty states |
| Arman Wali | `facility`, `membership`, migrations, CI | `EligibilityPolicy`; RF-01; the half-open `[T, T+30d)` renewal rule; the workflow file |
| Zohaib Malik | `auth`, `padel`, `wallet`, `event` | Abstract Factory and Unit of Work; sorted lock ordering and the mutation kill; hold-cleaner fix; 409 on check-in ambiguity; RF-02; event blockout cascade |

Suggested demo order (about 10 minutes): log in as a student, hold and book a padel slot, show the wallet debit; log in as cashier and
top up; buy a gym pass; log in as director, publish an achievement with an image, create an event that blocks the court and show the
refund; run `go test -tags integration -race ./internal/...` and show the green CI page.

# 15. Limitations and open items

| Item | Detail |
|---|---|
| Branch protection | The `v3.0-m3` tag now exists. `main` is still not protected on GitHub (`protected: false`, 2026-12-06), so SQA finding SCM-F1 stays open until the owner enables it |
| TE-F2 | Rare failure of the cancellation test under heavy load |
| Complexity | 52 functions above complexity 10; `Checkout` retained (R-16) |
| Payment gateway | Tested against the mock; live JazzCash sandbox not exercised |
| Browsers | Interface verified in Chrome; Firefox and Safari pending |
| Report accuracy (DOC-F1) | Closed in `81c3037`: `README.md` and `docs/SE423_Milestone_3_Report.md` now give the real repositories, 15 migrations and the cashier endpoint. The shorter `docs/SE42x_Milestone_3_Report.md` files are marked as superseded by this report |
