# Software Quality Assurance Plan (IEEE 730) — GIKI Sports Complex, Milestone 3

**Project:** GIKI Sports Complex web application (Go + PostgreSQL backend, React frontend)
**Baseline:** `main` after the M3 pull requests · **Courses:** SE423 / SE431
**Numbering:** IEEE 730-1998 section order (the audit report already cites §8 for problem reporting).

## Authoring status

| § | Section | Author | Reviewer | Status |
|---|---|---|---|---|
| 1–4 | Purpose, reference documents, management, documentation | Arman | Zohaib | to be added by Arman |
| 5 | Standards, practices, conventions and metrics | Abdullah | Arman | **written below** |
| 6 | Reviews and audits | Abdullah | Arman | **written below** |
| 7 | Test | Abdullah | Zohaib | **written below** |
| 8 | Problem reporting and corrective action | Abdullah | Zohaib | **written below** |
| 9–13, 15 | Tools, code control, media control, supplier control, records, risk management | Zohaib | Abdullah | to be added by Zohaib |
| 14, 16, 17 | Training, glossary, SQAP change procedure (incl. AI-usage policy) | Arman | Abdullah | to be added by Arman |

---

## 5. Standards, practices, conventions and metrics

### 5.1 Standards applied

| Standard | How it is used on this project |
|---|---|
| IEEE 730 | Structure of this plan |
| IEEE 1012 | V&V plan from M2 (`docs/m2-vv-plan-rtm-and-risk.md`); verification and validation are tracked separately in the RTM |
| IEEE 1028 | Fagan-style inspection (M2) and the M3 audit |
| ISO/IEC 25010 | Quality requirements QR-01…QR-15, each traced in `docs/m3-rtm-v3.md` |

### 5.2 Practices and conventions that are enforced, not just stated

| Practice | Enforcement |
|---|---|
| Go formatting | `gofmt -l` is a blocking CI step |
| Static checks | `go vet -tags integration ./...` in CI; TypeScript type check inside `npm run build` |
| Test-first commits | Commit messages end in `[RED]`, `[GREEN]` or `[REFACTOR]`; the sequence is visible in `git log` |
| Review | Pull request with green CI before merge, merge commits (no squash), so the TDD trail survives |
| Concurrency | Race detector (`-race`) and the `integration` build tag are mandatory in CI |
| Closure rule (PA-M3-01) | A CAPA or RTM row is CLOSED/PASSED only with a commit SHA and a named test that a second member has run, or a CI run link |

### 5.3 Measurement program (GQM summary)

Full data and collection commands: `docs/m3-gqm-measurement-program.md`.

**Goal G1:** evaluate the backend verification process for its ability to detect concurrency and
data-integrity defects (double booking, wrong money movement, wrong check-in) before release.

| Question | Key metrics (M2 → M3) | Reading |
|---|---|---|
| Q1: how much core logic does CI-executed verification exercise? | Core statement coverage seen by CI 41.4% → 73.3%; share of tests CI runs 60.1% → 100%; frontend tests in CI 0 → 213 | The gain came from running tests that already existed, so integration tests are a required gate |
| Q2: how effective is verification at revealing real defects? | Major+ defects found after an M2 "closed" claim: 3; lock-ordering mutation killed 1/1; CAPA records accurate 1/5 → 5/5 | Inspection found defects well; closure was the weak step |
| Q3: is development test-first and the pipeline stable? | TDD-tagged commits, CI pass rate, commit concentration | M3 figures to be re-measured after merge (owner: Arman) |

---

## 6. Reviews and audits

| Review / audit | When | Scope | Records |
|---|---|---|---|
| Fagan-style inspection | M2 | Padel checkout, wallet and related design/code, with an inspector from another team | `docs/m2-fagan-inspection-report.md` (5 defects: 1 Critical, 2 Major, 2 Minor) |
| Static analysis | M2, re-run M3 | Go and frontend code | `docs/m2-static-analysis-and-scm.md`; new finding SA-07 (27 files failed gofmt) |
| Internal product and process audit | 2026-12-03 | Every claim marked closed at M1/M2, checked against repository evidence; first full run with the integration tag and race detector | `docs/m3-final-audit-and-capa.md` |
| Pull-request review | Every change | Diff, CI result, tests named in the message | GitHub pull requests |

**Audit outcome:** 12 findings (AUD-01…AUD-12). Two were Major code defects hidden behind "closed"
records: AUD-02 (an ambiguous check-in code could check in the wrong booking) and AUD-05 (CI never ran
the integration suites). All were closed with evidence. The shared root cause was that records
described the intended fix, not the verified one; PA-M3-01 (§5.2) is the preventive action.

---

## 7. Test

### 7.1 Strategy

Black-box (equivalence partitioning, boundary value analysis) and white-box (control-flow graphs,
cyclomatic complexity, basis paths) designs from M2 were executed against the final build. Every
case traces to a requirement ID in `docs/m3-rtm-v3.md`.

### 7.2 Results on the final build

| Suite | Executed | Passed | Failed |
|---|---|---|---|
| Backend, 14 packages, unit + PostgreSQL integration, `-race` | 696 (293 test functions + 403 subtests) | 696 | 0 |
| Frontend, 15 files | 231 | 231 | 0 |

### 7.3 Coverage (tool output, `docs/m3-test-execution-and-coverage.md` §4)

| Measure | Result | Requirement |
|---|---|---|
| Backend core business logic (9 domain packages) | 73.3% (2539/3463 statements) | ≥ 60%: met |
| Backend, all internal packages | 73.4% | n/a |
| Frontend statements / branches | 80.96% / 80.93% | n/a |
| Weakest core package | `facility` / `wallet` 67.2% (`membership` raised 56.7% → 69.9%) | All core packages ≥ 60% |

### 7.4 Test effectiveness

Mutation MUT-01 (lock ordering disabled in `wallet.PostTransactionTx`) is killed by the
bidirectional-transfer test with `deadlock detected (SQLSTATE 40P01)`. Injected-failure scenarios
FI-01…FI-04 (AB/BA deadlock, client cancel, database outage, worker sweep failure) pass.

### 7.5 Open test items

| ID | Item | Disposition |
|---|---|---|
| OPEN-01 | FR-05 cashier top-up has no HTTP endpoint or UI | **Closed (merged in PR #16 `e07cacb`, verified in CI):** `00014_create_user_permissions.sql`, `RequirePermission(user.PermissionCashier)`, `POST /api/wallet/top-up/cash` (with `wallet.cashier_topup` audit log), JazzCash initiation/webhook endpoints, and `Wallet.tsx` UI verified by `TestTopUp_ValidationAndGatewayContracts`, `TestWalletTopUp_CashierAndJazzCash_Integration`, and `Wallet.test.tsx` (commits `94b925b`–`0b39d5b`, CI runs `47520130660`, `47524176592`) |
| OPEN-02 | `membership` coverage 56.7% | **Closed:** `backend/internal/membership/handler_test.go` raised `membership` coverage to **69.9%** (all core packages now ≥ 60%) |

---

## 8. Problem reporting and corrective action

### 8.1 Process

1. Record each finding with an ID, source (inspection, static analysis, test, audit), severity and owner.
2. For code defects, write the failing test first and save its output as evidence (`docs/evidence/m3/`).
3. Fix, then re-run; the fix commit carries the ID in its message.
4. A second member re-runs the named test. Only then is the item CLOSED (PA-M3-01).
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

Authoritative register: `docs/m3-final-audit-and-capa.md` §3. CAPA-01…05, CAPA-M3-01, CAPA-M3-02, and SA-06
are all closed with verification. Six green M3 Actions runs are recorded in `docs/m3-test-execution-and-coverage.md` §7.

### 8.4 Retained items

| Item | Reason | Owner | Risk |
|---|---|---|---|
| `padel.Service.Checkout` complexity (cyclomatic 33) | Refactoring the most concurrency-critical path late is riskier than the smell | Zohaib | R-16 (Low) |
| 4-digit check-in code space | Collisions are now detected (HTTP 409); widening needs a UI change | Zohaib / Abdullah | R-14 (Low) |
| AI Usage Log back-fill for M1/M2 | Owners add their own earlier entries | All | R-11 |
