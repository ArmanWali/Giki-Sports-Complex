# Software Quality Assurance Plan (IEEE 730) — GIKI Sports Complex, Milestone 3

**Project:** GIKI Sports Complex web application (Go 1.26 + PostgreSQL 17 backend, React + TypeScript frontend)  
**Baseline:** `main` at Milestone 3 completion (`>= c2813bb`, PRs #15–#18 merged) · **Courses:** SE423 / SE431  
**Numbering:** IEEE 730-1998 section order (consistent with `docs/m3-final-audit-and-capa.md` citations to §8 problem reporting).

## Authoring status & section ownership

| § | Section | Author | Reviewer | Status |
|---|---|---|---|---|
| 1–4 | Purpose, reference documents, management, documentation | Arman Wali (integrated M3 baseline) | Zohaib Malik | **Complete** |
| 5 | Standards, practices, conventions and metrics | Abdullah Zia | Arman Wali | **Complete** |
| 6 | Reviews and audits | Abdullah Zia | Arman Wali | **Complete** |
| 7 | Test | Abdullah Zia (with M3 PR #17/#18 & QR updates) | Zohaib Malik | **Complete** |
| 8 | Problem reporting and corrective action | Abdullah Zia | Zohaib Malik | **Complete** |
| 9–13, 15 | Tools, code control, media control, supplier control, records, risk management | Zohaib Malik | Abdullah Zia | **Complete** |
| 14, 16, 17 | Training, glossary, SQAP change procedure (incl. AI-usage policy) | Arman Wali (integrated M3 baseline) | Abdullah Zia | **Complete** |

---

## 1. Purpose

This Software Quality Assurance Plan (SQAP) defines the quality assurance governance, verification gates, configuration controls, and objective evidence standards applied to the **GIKI Sports Complex Web Application** across Milestones 1, 2, and 3 for **SE-423 (Software Construction & Development)** and **SE-431 (Software Quality Assurance)**.

### 1.1 Scope of covered software items

- **Backend API & Domain Services (`backend/`):** Go 1.26 modular monolith using Fiber v2 and `pgx/v5`, organized into 15 `backend/internal/*` packages covering authentication & RBAC/permissions (`auth`, `authentication`, `session`, `user`, `permission`), facilities & eligibility policies (`facility`), padel holds/checkout/check-in (`padel`), double-entry ledger, cashier top-ups, and JazzCash gateway adapter (`wallet`, `audit`), gym memberships (`membership`), announcements & achievements (`content`), event management & atomic facility blockouts (`event`), and database migrations/connection/transaction utilities (`database`, `config`, `server`).
- **Database Schema & Migrations (`backend/migrations/`):** 15 Goose SQL migrations (`00001`–`00015`) enforcing uniqueness, check constraints, double-entry ledger invariants, user permissions (`00014`), and event/blockout constraints (`00015`).
- **Frontend Single-Page Application (`frontend/`):** React 19, TypeScript, Vite, and Tailwind CSS application covering landing/catalogue views, authentication, wallet & cashier/JazzCash top-ups, padel slot holds/bookings, gym memberships, announcements/achievements, and event/blockout management (`Events.tsx`), with lazy-loaded route bundles (`App.tsx`).
- **Automated Verification & CI Configuration (`.github/workflows/ci.yml`):** Dual-job GitHub Actions workflow running formatting, static analysis, Postgres 17 migrations, race-enabled Go unit + integration suites, coverage reporting, TypeScript build checks, and Vitest suites on every push and pull request.

### 1.2 Quality Assurance objectives

1. Prevent race conditions, double bookings, partial money movements, and unchecked error paths through database transactions, deterministic lock ordering, and `-race` integration testing.
2. Eliminate divergence between QA claims and repository state (`PA-M3-01`: no item marked `CLOSED`/`PASSED` without an immutable commit SHA and re-runnable test or CI evidence).
3. Enforce continuous traceability across requirements (`FR-01`–`FR-09`, `QR-01`–`QR-15`), design/code changes, defects, risks (`R-01`–`R-17`), and individual student accountability.

---

## 2. Reference documents

| Document | Path / Identifier | Role in SQAP |
|---|---|---|
| Joint Course Project Guidelines | `[Updated] SE423_SE431_Joint_Project_Guidelines.pdf` | Defines M1–M3 deliverables, minimum CI/TDD/review rules (§3), individual accountability (§7), and AI disclosure rules (§9) |
| SE423 Milestone 1 Proposal | `SE-423 — Software Construction and Development_Milestone_1.pdf` | Initial 7-module architecture, design patterns, branching plan, and lead rotation schedule |
| SE431 Milestone 1 SQAP Draft & RTM v1 | `SE-431 — Software Quality Assurance_Milestone_1.pdf` | Initial ISO/IEC 25010 `QR-01`–`QR-15` criteria, RTM v1, CoQ plan, and Risk Register `R-01`–`R-12` |
| M2 V&V Plan, RTM v2 & Risk Review | `docs/m2-vv-plan-rtm-and-risk.md` | IEEE 1012 verification vs. validation plan and M2 risk status |
| M2 Fagan Inspection Report | `docs/m2-fagan-inspection-report.md` | IEEE 1028 inspection findings (`DEF-01`–`DEF-05`) |
| M2 Black-Box & White-Box Test Designs | `docs/m2-black-box-test-design.md`, `docs/m2-white-box-test-design.md` | Equivalence partitioning, BVA (`56` cases), control-flow graphs, cyclomatic complexity, and basis paths |
| M2 Static Analysis & SCM Report | `docs/m2-static-analysis-and-scm.md` | Static findings (`SA-01`–`SA-07`) and SCM checks |
| M3 RTM v3 | `docs/m3-rtm-v3.md` | Final bidirectional traceability matrix (`FR-01`–`FR-09`, `QR-01`–`QR-15`) |
| M3 Test Execution & Coverage Report | `docs/m3-test-execution-and-coverage.md` | Measured test runs, concurrency/FI evidence, and CI run table (§7) |
| M3 GQM Measurement Program | `docs/m3-gqm-measurement-program.md` | Goal G1, Questions Q1–Q3, and metrics M1.1–M3.4 |
| M3 Final Audit & CAPA Register | `docs/m3-final-audit-and-capa.md` | Product/process audit (`AUD-01`–`AUD-12`), CAPA register, and `PA-M3-01` |
| M3 Final Risk Register | `docs/m3-final-risk-register.md` | Live risk scoring across `R-01`–`R-17` |
| M3 SCM & Contribution Plan | `docs/m3-scm-and-contribution-plan.md` | Rotated M3 roles, branch/PR workflow, and Q&A defense assignments |
| M3 Refactoring Report | `docs/m3-refactoring-report.md` | `RF-01`–`RF-03` behavior-preserving refactors and complexity disposition (`R-16`) |
| AI Usage Log | `docs/ai-usage-log.md` | Per-member prompt/output/verification log (`M3-01`–`M3-19`) |
| M3 Evidence Archive | `docs/evidence/m3/` | Raw backend/frontend coverage profiles, mutation/race logs, `QR-07`/`QR-09`/`QR-11`/`QR-15` logs, and `QR-08` checklist |

---

## 3. Management

### 3.1 Organization and lead rotation

The team comprises three members who rotate course leadership across all three milestones so every member leads at least one SE-423 and/or SE-431 deliverable (per joint guidelines §2):

| Milestone | SE-423 Lead (Construction & Integration) | SE-431 Lead (SQA & Audit) | Supporting Quality / Module Focus |
|---|---|---|---|
| **Milestone 1** | Zohaib Malik (`2023787`) | Arman Wali (`2023129`) | Abdullah Zia (`2023050`): UI flows & RTM modeling |
| **Milestone 2** | Arman Wali (`2023129`) | Abdullah Zia (`2023050`) | Zohaib Malik (`2023787`): Padel, Wallet, Fagan fixes |
| **Milestone 3** | Zohaib Malik (`2023787`) | Arman Wali (`2023129`) | Abdullah Zia (`2023050`): Test execution, GQM & SQAP §5–8 |

### 3.2 Quality tasks and authority

- **SE-423 Integrator (Zohaib Malik, M3):** Enforces PR branch scoping, reviews integration/concurrency tests, merges approved PRs with `--merge` (preserving `[RED]`/`[GREEN]`/`[REFACTOR]` history), and tags the release baseline (`v3.0-m3`).
- **SE-431 SQA Lead (Arman Wali, M3):** Owns the final audit (`docs/m3-final-audit-and-capa.md`), enforces `PA-M3-01` before any item closes, reviews SQAP compliance, and signs off GQM Q3 post-merge figures.
- **Test Execution & Measurement Lead (Abdullah Zia, M3):** Runs full clean-environment backend/frontend suites, verifies `docs/evidence/m3/` logs, reconciles coverage figures, and reviews SQAP §9–13, §15.
- **Authority:** Any team member may block a PR merge if CI is red, `-race` fails, `gofmt -l` fails, or an RTM/CAPA claim lacks executable evidence.

### 3.3 Release quality gates (Milestone 3 baseline)

Before any PR merges to `main`:
1. Both CI jobs (`Backend - vet, race-checked unit + Postgres integration tests, coverage` and `Frontend - typecheck, build, Vitest + coverage`) succeed cleanly.
2. Modified Go code passes `gofmt -l` and `go vet -tags integration ./...`.
3. Non-trivial bug fixes and new domain features exhibit test-first `[RED]` → `[GREEN]` commit progression where feasible.
4. Peer review occurs on GitHub and merges use standard merge commits (`git merge --no-ff` / GitHub "Create a merge commit").

---

## 4. Documentation

### 4.1 Required quality documents and verification mapping

| Artifact | Purpose | Review & Approval Rule | Location |
|---|---|---|---|
| **IEEE 730 SQAP** | Master quality plan (`§1`–`§17`) | Peer-reviewed across all 3 authors per Ownership Table | `docs/m3-sqap.md` |
| **RTM v3** | Bidirectional traceability `FR-01`–`FR-09` & `QR-01`–`QR-15` | Cross-checked against `go test`, `vitest`, and `docs/evidence/m3/` | `docs/m3-rtm-v3.md` |
| **Fagan Inspection & Final Audit / CAPA** | Defect detection (`DEF-*`, `AUD-*`) and corrective/preventive tracking | Verified by a second member (`PA-M3-01`) | `docs/m2-fagan-inspection-report.md`, `docs/m3-final-audit-and-capa.md` |
| **Test Design & Execution Reports** | Black-box/white-box cases, measured coverage, concurrency/FI results, CI logs | Backed by committed raw command outputs in `docs/evidence/m3/` | `docs/m2-black-box-test-design.md`, `docs/m2-white-box-test-design.md`, `docs/m3-test-execution-and-coverage.md` |
| **Risk Register & GQM Report** | Risk mitigation evidence (`R-01`–`R-17`) and metrics G1/Q1–Q3 | Scores adjusted only when backed by test/measurement output | `docs/m3-final-risk-register.md`, `docs/m3-gqm-measurement-program.md` |
| **Milestone Summary Reports & AI Log** | Course deliverables & complete AI tool disclosure | All numbers must match CI / `docs/evidence/m3/` | `docs/SE423_Milestone_3_Report.md`, `docs/SE431_Milestone_3_Report.md`, `docs/ai-usage-log.md` |

---

## 5. Standards, practices, conventions and metrics

### 5.1 Standards applied

| Standard | How it is used on this project |
|---|---|
| IEEE 730-1998 | Structure of this plan (`§1`–`§17`) |
| IEEE 1012 | V&V plan from M2 (`docs/m2-vv-plan-rtm-and-risk.md`); verification and validation are tracked separately in the RTM |
| IEEE 1028 | Fagan-style inspection (M2) and the M3 audit |
| ISO/IEC 25010 | Quality requirements `QR-01`…`QR-15`, each traced in `docs/m3-rtm-v3.md` |

### 5.2 Practices and conventions that are enforced, not just stated

| Practice | Enforcement |
|---|---|
| Go formatting | `gofmt -l` is a blocking CI step |
| Static checks | `go vet -tags integration ./...` in CI; TypeScript type check (`tsc -b`) inside `npm run build` |
| Test-first commits | Commit messages end in `[RED]`, `[GREEN]` or `[REFACTOR]`; the sequence is visible in `git log` (e.g., PR #16 wallet top-up, PR #17 Module 7 `event` management, `TE-DEF-03`, `AUD-02`) |
| Review | Pull request with green CI before merge, merge commits (no squash), so the TDD trail survives |
| Concurrency | Race detector (`-race`) and the `integration` build tag are mandatory in CI |
| Closure rule (`PA-M3-01`) | A CAPA or RTM row is CLOSED/PASSED only with a commit SHA and a named test that a second member has run, or a CI run link |

### 5.3 Measurement program (GQM summary)

Full data and collection commands: `docs/m3-gqm-measurement-program.md`.

**Goal G1:** evaluate the backend verification process for its ability to detect concurrency and data-integrity defects (double booking, wrong money movement, wrong check-in) before release.

| Question | Key metrics (M2 → M3) | Reading |
|---|---|---|
| Q1: how much core logic does CI-executed verification exercise? | Core statement coverage seen by CI 41.4% → 73.3% (14-pkg audit baseline, before PR #17/#18 additions); share of tests CI runs 60.1% → 100%; frontend tests in CI 0 → 271 (19 files); final core coverage 75.5% after `event` joined the domain set | The gain came from running tests that already existed, so integration tests are a required gate |
| Q2: how effective is verification at revealing real defects? | Major+ defects found after an M2 "closed" claim: 3; lock-ordering mutation killed 1/1; CAPA records accurate 1/5 → 5/5 | Inspection found defects well; closure was the weak step |
| Q3: is development test-first and the pipeline stable? | TDD-tagged commits, CI pass rate, commit concentration | Re-measured across merged M3 PRs #15–#18 (`docs/m3-test-execution-and-coverage.md` §7) |

---

## 6. Reviews and audits

| Review / audit | When | Scope | Records |
|---|---|---|---|
| Fagan-style inspection | M2 | Padel checkout, wallet and related design/code, with an inspector from another team | `docs/m2-fagan-inspection-report.md` (5 defects: 1 Critical, 2 Major, 2 Minor) |
| Static analysis | M2, re-run M3 | Go and frontend code | `docs/m2-static-analysis-and-scm.md`; new finding `SA-07` (27 files failed `gofmt`) |
| Internal product and process audit | 2026-12-03 | Every claim marked closed at M1/M2, checked against repository evidence; first full run with the integration tag and race detector | `docs/m3-final-audit-and-capa.md` |
| Pull-request & evidence reconciliation reviews | 2026-12-03 – 2026-12-05 | Diff, CI result, tests named in the message (PRs #15–#18 + `docs/m3-sqap-and-qr-evidence`) | GitHub pull requests & Actions run logs |

**Audit outcome:** 12 findings (`AUD-01`…`AUD-12`). Two were Major code defects hidden behind "closed" records: `AUD-02` (an ambiguous check-in code could check in the wrong booking) and `AUD-05` (CI never ran the integration suites). All were closed with evidence. The shared root cause was that records described the intended fix, not the verified one; `PA-M3-01` (§5.2) is the preventive action.

---

## 7. Test

### 7.1 Strategy

Black-box (equivalence partitioning, boundary value analysis) and white-box (control-flow graphs, cyclomatic complexity, basis paths) designs from M2 were executed against the final build, supplemented by runtime concurrency, failure-injection, performance load testing (`QR-07`), headless browser responsive/keyboard checks (`QR-09`/`QR-11`), and backup/restore recovery verification (`QR-15`). Every case traces to a requirement ID in `docs/m3-rtm-v3.md`.

### 7.2 Results on the Milestone 3 builds

| Suite | Executed | Passed | Failed | Notes / Reference |
|---|---|---|---|---|
| Backend M3 audit baseline (14 packages, unit + PostgreSQL integration, `-race`) | 696 (293 test functions + 403 subtests) | 696 | 0 | `docs/evidence/m3/backend-test-summary.txt` (prior to PRs #16–#18) |
| **Backend Final `main` Additions** (`PR #16` Wallet Cashier/JazzCash, `PR #17` Module 7 `internal/event` as 15th package, `PR #18` `membership/handler_test.go`) | Full `go test -tags integration -race` across all 15 packages | All | 0 | Verified in GitHub Actions runs `47524176592`, `47534935744`, and `47535826800` |
| **Backend final `main`** (15 packages, unit + PostgreSQL integration, `-race`) | 772 (315 test functions + 457 subtests) | 772 | 0 | `docs/evidence/m3/final-run-11a90e2-2026-12-05.txt`; backend code unchanged through `81c3037` |
| **Frontend final `main` (Vitest)** | 271 tests across 19 files | 271 | 0 | `docs/evidence/m3/frontend-final-81c3037-2026-12-06.txt`; expanded from 236/16 via the M3-21 test work and PR #20 |

### 7.3 Coverage (tool output, `docs/m3-test-execution-and-coverage.md` §4)

| Measure | Result | Requirement |
|---|---|---|
| **Backend core business logic, final** (10 domain packages incl. `event`) | **75.5%** (3077/4074 statements) | ≥ 60%: met |
| Backend, all internal packages, final | 75.3% | n/a |
| Backend core at the M3 audit baseline (9 packages) | 73.3% (2539/3463) | trend only |
| `membership` package after `OPEN-02` fix (`PR #18`) | **69.9%** (up from 56.7%) | All core domain packages ≥ 60% |
| Frontend statements / branches / functions, final (19 files, 271 tests) | 86.14% / 80.72% / 72.29% | Tool output in `frontend-final-81c3037-2026-12-06.txt` |
| Weakest core domain package, final | `facility` 67.2% | ≥ 60%: met |

### 7.4 Test effectiveness & Quality Requirement (`QR`) verification

- Mutation `MUT-01` (lock ordering disabled in `wallet.PostTransactionTx`) is killed by the bidirectional-transfer test with `deadlock detected (SQLSTATE 40P01)`.
- Injected-failure scenarios `FI-01`…`FI-05` (second-entry rollback, client cancel, worker sweep failure, database outage, publish audit failure) pass.
- **Load & concurrency benchmark (`QR-07`):** Verified via `docs/evidence/m3/QR-07-load-benchmark.txt` (`100` concurrent goroutines issuing `2,000` mixed HTTP requests — 70% reads / 20% holds / 10% checkouts — against Fiber + PostgreSQL 17 in `1.056 s` / `1,893.5 req/s`, Read `p95 = 142.306 ms`, Hold `p95 = 89.532 ms`, Checkout `p95 = 291.8 ms`, `0 / 2000` unexpected 5xx, `double_entry_net_sum = 0`, `duplicate_active_bookings = 0`).
- **Backup/restore disaster recovery drill (`QR-15`):** Verified via `docs/evidence/m3/QR-15-backup-restore-drill.txt` (`pg_dump` -> clean Postgres 17 restore + goose seed/domain integrity reconciliation in `591 ms` total recovery time against `<= 30 min` RTO, `100% MATCH`).
- **Responsive layout & keyboard traversal (`QR-09`/`QR-11`):** Verified via real headless `Chrome/158.0.8127.108` in `docs/evidence/m3/QR-09-QR-11-browser-and-keyboard-check.txt` (`0` horizontal overflow across `/`, `/padel`, `/membership`, `/wallet`, `/events`, `/login` at `390 px` & `1366 px`; 8 distinct Tab focus targets on `/login` with zero keyboard trap). Firefox/Safari live checks and the 5-user `QR-08` timed live walkthrough (`docs/evidence/m3/QR-08-usability-checklist.md`) remain explicitly marked pending live human session.

### 7.5 Open test items

| ID | Item | Disposition |
|---|---|---|
| OPEN-01 | FR-05 cashier top-up has no HTTP endpoint or UI | **Closed (merged in PR #16 `e07cacb`, verified in CI):** `00014_create_user_permissions.sql`, `RequirePermission(user.PermissionCashier)`, `POST /api/wallet/top-up/cash` (with `wallet.cashier_topup` audit log), JazzCash initiation/webhook endpoints, and `Wallet.tsx` UI verified by `TestTopUp_ValidationAndGatewayContracts`, `TestWalletTopUp_CashierAndJazzCash_Integration`, and `Wallet.test.tsx` (commits `94b925b`–`0b39d5b`, CI runs `47520130660`, `47524176592`) |
| OPEN-02 | `membership` coverage 56.7% | **Closed (merged in PR #18 `c2813bb`, verified in CI run `47535826800`):** `backend/internal/membership/handler_test.go` raised `membership` coverage from **56.7% → 69.9%** (all core packages now ≥ 60%) |

---

## 8. Problem reporting and corrective action

### 8.1 Process

1. Record each finding with an ID, source (inspection, static analysis, test, audit), severity and owner.
2. For code defects, write the failing test first and save its output as evidence (`docs/evidence/m3/`).
3. Fix, then re-run; the fix commit carries the ID in its message.
4. A second member re-runs the named test. Only then is the item CLOSED (`PA-M3-01`).
5. Items not closed are listed as retained, with reason, owner and risk ID.

### 8.2 Defects found during M3 test execution

| ID | Severity | Found by | Status |
|---|---|---|---|
| TE-DEF-01 | Minor | First integration run (CI created no migrated database) | Closed |
| TE-DEF-02 | Minor | First integration run (stale seed counts) | Closed |
| TE-DEF-03 | Major (production) | First `-race` run: `HoldCleanerWorker` restart race | Closed, `-race -count=5` green |
| TE-DEF-04 | Minor | First `-race` run: unsynchronised test double | Closed |
| TE-DEF-05 | Minor (test) | Full suite on a clean environment: `close of closed channel` panic in `TestWalletService_ConcurrentReplayExhaustedBalance_ExplicitSync`, because the before-commit hook also fires for the replaying second request | Closed: signal sent once via `sync.Once`; passes 3 consecutive `-race` runs |

### 8.3 CAPA status

Authoritative register: `docs/m3-final-audit-and-capa.md` §3. CAPA-01…05, CAPA-M3-01, CAPA-M3-02, and SA-06 are all closed with verification. Reconciled M3 GitHub Actions runs across `main` and PRs #15–#18 are recorded in `docs/m3-test-execution-and-coverage.md` §7.

### 8.4 Retained items

| Item | Reason | Owner | Risk |
|---|---|---|---|
| `padel.Service.Checkout` complexity (cyclomatic 33) | Refactoring the most concurrency-critical path late is riskier than the smell | Zohaib | R-16 (Medium) |
| 4-digit check-in code space | Collisions are now detected (HTTP 409); widening needs a UI change | Zohaib / Abdullah | R-14 (Low) |
| `TE-F2` intermittent FI-02 cancellation-test timeout (≈1.3% under a 6-process stress run, never seen in CI) | Root cause is in connection reuse after a cancelled commit; changing pool handling at the end of M3 is riskier than a rare test failure. Fix: discard the connection or retry the follow-up query | Zohaib | R-12 (Low) |
| Live human `QR-08` trial & macOS Safari/Firefox spot check | Hardware/participant availability pending final demo rehearsal; Chrome & automated tests complete | All | R-10 (Low) |

---

## 9. Tools, techniques, and methodologies

### 9.1 Engineering and QA toolset

| Category | Tool / Version | Purpose & Configuration |
|---|---|---|
| Backend runtime & compiler | Go (`go.mod` / `go 1.26.x`) | Compiles HTTP handlers, domain services, and migration/CLI binaries |
| Backend formatting & static analysis | `gofmt -l`, `go vet -tags integration ./...` | Mandatory formatting and static defect detection enforced in CI |
| Complexity measurement | Custom Go AST analyzer (`docs/evidence/m3/complexity-tool.go.txt`) | Measures per-function cyclomatic complexity including compound boolean branches (`&&`, `||`) |
| Backend test runner & detector | `go test -tags integration -race -p 1 -covermode=atomic` | Executes unit and real PostgreSQL integration suites serially across packages with race detection enabled |
| Database engine & migrations | PostgreSQL 17-alpine + Goose (`backend/migrations/`) | Disposable per-suite test DB isolation and deterministic `00001`–`00015` schema versioning |
| Frontend toolchain | Node 20, TypeScript (`tsc -b`), Vite, Vitest 3.2.7 + `@vitest/coverage-v8` | Bundle build, type checking, jsdom component/API mocking tests, and V8 coverage reports |
| Headless browser verification | Chrome (`Chrome/158.0.8127.108`) over CDP | Real DOM overflow checks (`390 px` / `1366 px`) and keyboard Tab-focus traversal (`QR-09`/`QR-11`) |
| Disaster recovery & load tooling | `pg_dump` / `psql` (PostgreSQL 17.4) + Go concurrent HTTP load harness | Empirically verifies `QR-15` recovery RTO/integrity and `QR-07` 100-goroutine p95/p99 latency |
| SCM & CI platform | Git + GitHub (`gh` CLI) + GitHub Actions (`.github/workflows/ci.yml`) | Pull requests, `.mailmap` author attribution, status checks, and coverage artifact retention |

### 9.2 Verification techniques and methodologies

- **Specification-based testing:** Equivalence Partitioning (EP) and Boundary Value Analysis (BVA) derived in `docs/m2-black-box-test-design.md` (56 core cases + M3 ambiguity & cashier cases).
- **Structure-based testing:** Control-Flow Graph (CFG) modeling and basis-path coverage (`docs/m2-white-box-test-design.md`) targeting critical financial/booking paths (`CalculateRenewalTermWithDuration`, `PostTransactionWithResult`, `HoldCleanerWorker.loop`).
- **Concurrency & failure-injection verification:** Synchronized goroutine barriers (`C-01`–`C-05`) and deliberate fault injection (`FI-01`–`FI-05`, `MUT-01`) proving atomicity and deadlock freedom under PostgreSQL row locks.
- **Test-First Construction (TDD):** Feature/fix branches record failing tests (`[RED]`) before implementation (`[GREEN]`) and extraction (`[REFACTOR]`).

---

## 10. Code control

### 10.1 Repository and branching model

- **Authoritative remote:** `https://github.com/ArmanWali/Giki-Sports-Complex`
- **Mainline (`main`):** Integrates milestone-ready code strictly through scoped pull requests (`feat/*`, `feature/*`, `fix/*`, `test/*`, `refactor/*`, `ci/*`, `docs/*`). Direct pushes to `main` bypassing PR review are prohibited for feature/code work once branch protections are active.
- **History preservation (`--no-ff` / merge commit):** PRs merge via standard merge commits (never squash-merged) so `[RED]`/`[GREEN]`/`[REFACTOR]` sequences remain auditable in `git log`.
- **Identity canonicalization (`.mailmap`):** Normalizes historical author email/name aliases cleanly across Git metrics without rewriting shared Git history.
- **Baseline release tagging:** Milestone releases are annotated on `main` (`v1.0-m1`, `v2.0-m2`, `v3.0-m3` per M1/M3 SCM plans).

### 10.2 Integration gates

Every PR targeting `main` triggers `.github/workflows/ci.yml`:
1. **`backend-ci`:** Checks `gofmt -l .`, boots `postgres:17-alpine`, applies migrations `00001`–`00015`, executes `go vet -tags integration ./...`, runs `go test -tags integration -race -count=1 -p 1 -covermode=atomic ./...`, prints statement coverage summary, and uploads `backend-coverage` artifacts.
2. **`frontend-ci`:** Installs locked dependencies (`npm ci`), builds TypeScript + Vite bundle (`npm run build`), runs `npx vitest run --coverage`, enforces coverage output, and uploads `frontend-coverage` artifacts.

### 10.3 Working-tree hygiene

- Temporary local binaries, build outputs, `.env` secrets, and local-only private academic/evaluation files (`Confidential_Evaluation_*`, local `.pdf`/`.tex` report generators) are excluded from Git commits and checked before staging via `git status` / `git diff --cached --stat`.

---

## 11. Media control

### 11.1 Execution environments, secrets, and storage media

- **Production/CI isolation:** Automated backend integration tests create isolated disposable databases or truncated schemas guarded by test safety checks so a developer database is never accidentally mutated.
- **Credential & secret handling:** Runtime secrets (`SESSION_HASH_KEY`, `DATABASE_URL`, `JAZZCASH_INTEGRITY_SALT`, merchant credentials) are supplied strictly via environment variables (`.env` locally, excluded in `.gitignore`) and never hard-coded in source or committed into artifacts.
- **Static & build artifacts:** Compiled binaries and frontend `dist/` bundles are excluded from version control; deployable images build reproducibly from tagged `main` commits plus `backend/migrations/` and locked dependency manifests (`go.sum`, `package-lock.json`).

### 11.2 Backup, restore, and disaster recovery media control (`QR-15`)

- **Procedure:** Logical full-cluster schema and data backups use `pg_dump` against PostgreSQL 17 with post-restore integrity verification (`SELECT 1`, double-entry ledger zero-sum check `SUM(debit) - SUM(credit) = 0`, active booking/membership/blockout reconciliation).
- **Verified M3 Drill (`docs/evidence/m3/QR-15-backup-restore-drill.txt`):** Full dump (`66,452` bytes) and clean restore into a freshly migrated database completed in **`591 ms`** (well inside the `<= 30 min` RTO target) with **`100% MATCH`** across 11 facilities, 77 schedules, ledger balances, bookings, memberships, and event blockouts.

---

## 12. Supplier control

### 12.1 Third-party open-source dependencies

| Ecosystem | Control Mechanism | Verification Gate |
|---|---|---|
| **Go Backend (`backend/go.mod`, `go.sum`)** | Cryptographic module checksums verified automatically by `go test` / `go vet` (Go proxy + `go.sum`) | `backend-ci` fails immediately on missing/tampered checksums or incompatible Go API changes |
| **Node / React Frontend (`frontend/package.json`, `package-lock.json`)** | Exact resolved dependency tree enforced via `npm ci` in CI and local clean builds | `frontend-ci` runs `npm ci`, `npm run build` (`tsc -b`), and `npx vitest run` against pinned versions |
| **Database Container (`postgres:17-alpine`)** | Pinned major PostgreSQL 17 image in CI matching local PostgreSQL 17.4 test environment (`R-12` resolved) | Migrations `00001`–`00015` execute cleanly from empty state every CI run |

### 12.2 External service providers (`JazzCashAdapter`)

- **Isolation via Adapter Pattern:** External payment gateway communication is encapsulated behind `wallet.PaymentGatewayAdapter` (`backend/internal/wallet/adapter.go`).
- **Cryptographic callback integrity:** `JazzCashAdapter` enforces HMAC-SHA256 secure-hash generation and verification (`VerifyCallback`) plus constant-time/exact parameter checks covered offline by `adapter_test.go` and `topup_integration_test.go`.
- **Sandbox unavailability fallback (`R-06`):** Because the university team has no live commercial JazzCash merchant account, `MockPaymentAdapter` provides deterministic local/demo execution behind the identical webhook/signature verification contract without modifying domain wallet logic.

---

## 13. Records collection, maintenance, and retention

| Record Type | Storage Location | Retention / Access Policy |
|---|---|---|
| Source code, migrations, and documentation baselines | GitHub repository (`main` + milestone tags `v1.0-m1`..`v3.0-m3`) | Retained permanently across milestones; never history-rewritten on shared `main` |
| Raw test, coverage, race, mutation, and `QR` verification logs | `docs/evidence/m3/*.txt` and `*.out` | Committed to repository under version control for auditability (`PA-M3-01`) |
| CI execution logs and uploaded coverage zip artifacts | GitHub Actions workflow runs (`GIKI Sports Complex CI`) | Retained per GitHub repository artifact policy (linked by run ID in `docs/m3-test-execution-and-coverage.md` §7) |
| PR code review discussions and approval timestamps | GitHub Pull Requests (#1–#19+) | Preserved permanently on GitHub as individual & review accountability evidence |
| Inspection, Audit, CAPA, Risk, and AI Usage records | `docs/m2-*.md`, `docs/m3-*.md`, `docs/ai-usage-log.md` | Maintained alongside code changes; updated cleanly in milestone PRs |

---

## 14. Training

### 14.1 Domain and tooling onboarding applied by the team

- **Backend concurrency & transactional correctness:** All team members reviewed `pgx.Tx` Unit-of-Work boundaries, PostgreSQL `SELECT ... FOR UPDATE` row-locking semantics, sorted UUID lock ordering (`wallet.PostTransactionTx`), and `-race` testing following `TE-DEF-03` and `DEF-01`–`DEF-05` findings.
- **Course QA practices (IEEE 1028 / GQM / TDD):** Team training was reinforced through the external peer Fagan inspection in M2 (`docs/m2-fagan-inspection-report.md`), the M3 audit walkthrough (`AUD-01`–`AUD-12`), and per-member adherence to `[RED]`/`[GREEN]`/`[REFACTOR]` test-first workflows (`docs/m3-scm-and-contribution-plan.md`).
- **Demo & Q&A readiness:** Each module owner rehearses explaining architectural trade-offs, test failures/fixes, and live CI evidence for their owned subsystems per `docs/m3-scm-and-contribution-plan.md` §5 and joint guidelines §9 (`AI-Assisted Work Defense`).

---

## 15. Risk management

Risk governance follows a continuous 3-milestone lifecycle (`R-01`–`R-12` opened in M1, reviewed in M2, audited and expanded to **`R-01`–`R-17`** in `docs/m3-final-risk-register.md`). Each risk is scored on Probability `P in {1,2,3}` × Impact `I in {1,2,3}` (**High >= 6, Medium 3–5, Low <= 2**).

### 15.1 Key quality risk posture at Milestone 3

- **Proven & Closed Technical Risks:** Slot double-booking (`R-01`), partial wallet/booking failure (`R-02`), RBAC bypass (`R-03`), facility policy mismatch (`R-04`), migration drift (`R-05`), atomic event blockout/refund races (`R-08` via Module 7 PR #17), pass expiry boundary errors (`R-09` via `AUD-12`), CI environment drift (`R-12`), QA record divergence (`R-13` via `PA-M3-01`), and background `HoldCleanerWorker` concurrency race (`R-15` via `TE-DEF-03`).
- **Accepted Residual Risks (Documented & Bounded):**
  - `R-06` (Low for demo / Medium for production): Live JazzCash commercial sandbox unavailable; mitigated via `MockPaymentAdapter` + HMAC signature unit/integration tests.
  - `R-14` (Low): 4-digit check-in codes can collide under high volume; mitigated via HTTP `409 Conflict` ambiguity detection + explicit `booking_id` disambiguation (`AUD-02`).
  - `R-16` (Medium): `padel.Service.Checkout` cyclomatic complexity (`V(G)=33`); deliberately retained rather than late-refactored and heavily guarded by 50-contender concurrency and failure-injection tests.
- **Active Monitored Process Risks:** Late/concentrated integration compression (`R-07`, Medium), AI-generated logic defense discipline (`R-11`, Medium — mitigated via `docs/ai-usage-log.md` and oral defense prep), and per-member Git contribution visibility (`R-17`, High/Monitored until final submission — mitigated via `.mailmap` and scoped M3 PRs per author).

---

## 16. Glossary

| Term | Definition in This Project |
|---|---|
| **Booking Hold** | A 5-minute tentative reservation lock (`status = HELD`, `hold_expires_at`) on a padel slot before wallet checkout confirms it (`CONFIRMED`). |
| **CAPA** | Corrective and Preventive Action (`docs/m3-final-audit-and-capa.md`) addressing root causes of defects (`PA-M3-01` closure rule). |
| **Double-Entry Ledger** | Accounting design in `wallet` (`wallet_transactions` + `wallet_entries`) where every transfer writes balanced debit/credit entries (`net sum == 0`). |
| **Idempotency Key** | Client-supplied unique token on wallet top-ups/transfers and padel checkout preventing duplicate debits or bookings on retries. |
| **Mandatory Blockout** | Administrative facility hold created under Module 7 (`event` package) that atomically cancels conflicting padel bookings and credits 100% `PADEL_REFUND` within one transaction. |
| **`PA-M3-01`** | Preventive Action requiring both a commit SHA and an independently verified test or green CI link before any audit/CAPA/RTM item is closed. |
| **Quality Requirement (`QR`)** | Non-functional requirement (`QR-01`–`QR-15`) defined under ISO/IEC 25010:2023 and traced in `docs/m3-rtm-v3.md`. |
| **`[RED]` / `[GREEN]` / `[REFACTOR]`** | Commit message markers demonstrating test-first execution: failing test first, minimal fix second, cleanup refactor third. |
| **RTM** | Requirements Traceability Matrix (`docs/m3-rtm-v3.md`) linking `FR-01`–`FR-09` and `QR-01`–`QR-15` to design, implementation, and tests. |
| **Unit of Work (UoW)** | Shared PostgreSQL transaction (`pgx.Tx`) injected across repository factories (`NewRepositoryFactoryWithTx`) to make multi-module mutations atomic. |

---

## 17. SQAP change procedure (including AI-usage policy)

### 17.1 SQAP revision control

1. Any amendment to this SQAP (process rules, closure criteria, metrics definitions, tool gates, or retained items) requires a dedicated Git pull request updating `docs/m3-sqap.md` and synchronized updates to any affected trace documents (`docs/m3-rtm-v3.md`, `docs/m3-final-audit-and-capa.md`, `docs/m3-final-risk-register.md`).
2. Changes must be reviewed by at least one team member other than the author (per the Ownership Table at the top of this plan) and merged via merge commit (`--no-ff`) after CI checks succeed.
3. Unilateral relaxation of a CI gate (e.g., removing `-race`, `-tags integration`, or `gofmt`) or downgrading a `FAILED` / `Not met` RTM row without documented engineering disposition is strictly prohibited (`PA-M3-01`).

### 17.2 AI-usage governance policy (Joint Guidelines §9 compliance)

1. **Mandatory logging:** Every substantial AI-assisted design, code, test, CI, or documentation edit must be logged in `docs/ai-usage-log.md` with date, team member, tool/model, prompt summary, affected files, human verification/overrides, and objective test evidence.
2. **No blind acceptance:** AI-generated code or QA documentation is treated as untrusted draft output until verified locally by tests (`go test -race -tags integration`, `vitest`) and peer-reviewed on GitHub. Examples caught and overridden during M3 include correcting wrong receiver names in `RF-02` (`M3-05`), catching `SQLSTATE 23514` check-constraint regression on `.Truncate(time.Second)` (`M3-14`), and forbidding fabricated runtime numbers (`QR-08` human walkthroughs vs. automated checks).
3. **Individual accountability:** Each team member must understand and be prepared to explain in oral evaluation every line they authored or merged with AI assistance.
