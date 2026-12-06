# M3 Final Test Execution & Coverage Report (SE431 · SE423 TDD/coverage/concurrency evidence)

**Build under test:** final M3 build (`main` after M3 PRs; tag `v3.0-m3`).
**Execution environment:** Go 1.27.4 (local), Go per `go.mod` in CI; PostgreSQL 17-alpine (a
disposable database per integration suite); Node 20 / Vitest 3.2.7 + `@vitest/coverage-v8`.
**Command (backend):** `go test -tags integration -race -count=1 -p 1 -covermode=atomic -coverprofile=… ./internal/...`
**Command (frontend):** `npx vitest run --coverage`

All figures below are copied from tool output in `docs/evidence/m3/`. None are estimated.

## 1. Execution summary

| Suite | Executed | Pass | Fail | Skip | Evidence |
|---|---|---|---|---|---|
| Backend: final `main`, 15 packages, unit + PostgreSQL integration, `-race` | 315 test functions + 457 subtests = **772** (up from the 696-case, 14-package audit baseline via PRs #16–#18 and CON-F1) | **772** | 0 | 0 | `final-run-11a90e2-2026-12-05.txt` (final); `backend-test-summary.txt` (696 audit baseline); CI runs `47524176592`, `47534935744`, `47535826800` |
| Frontend: **19 files** (React Testing Library, jsdom) | **271** (expanded from 236 via `api.test.ts`, `FacilityCard.test.tsx`, `FacilitiesGrid.test.tsx`, `HomeFeeds`, `UiStates`, `FacilityList`, `Auth`, `AdminContent`, `DraftEditor`, then PR #20 `types` validation tests) | **271** | 0 | 0 | `frontend-final-81c3037-2026-12-06.txt` (final); `frontend-test-and-coverage.txt` (231/15 snapshot); CI runs `47534935744`, `47535826800` |

**Change from M2:** M2's CI executed only the 167 backend test functions that lack the
`integration` build tag, i.e. **60% of the 278 that existed**. It ran no frontend tests and no race
detector. The final pipeline runs all 15 backend internal packages (unit + Postgres integration, `-race`) and all **271** frontend Vitest tests on every push.

### 1.1 Failures found during M3 execution and their corrective actions

These failures are the reason the final numbers are trustworthy. Each was observed failing, fixed,
and re-run.

| ID | Found by | Failure observed | Root cause | Corrective action | Re-test |
|---|---|---|---|---|---|
| TE-DEF-01 | First integration run | 6 suites failed: `relation "giki_sports.users" does not exist` | Suites assert the dev DB is untouched, so they require a migrated dev DB. CI never created one. | CI applies migrations before tests; README documents the precondition. | PASS |
| TE-DEF-02 | First integration run | `expected 8 facilities inserted, got 11`; `expected 50 schedules, got 77` | Hard-coded counts went stale when the seed catalogue grew | Expected counts derived from `CampusFacilityFixtures()` | PASS |
| TE-DEF-03 | First `-race` run | `WARNING: DATA RACE` ×4, `close of closed channel` panic, and a 30 s hang (`TE-DEF-03-red-before-fix.txt`) | `HoldCleanerWorker.Start` replaced its channels without holding `stopMu` (production bug) | Serialised Start/Stop; loop receives channel copies | PASS `-race -count=5` |
| TE-DEF-04 | First `-race` run | Data race in `TestHoldCleanerWorker_BackgroundTicker` | Test double's map not synchronised | Mutex + locked accessor in `mockRepository` | PASS |
| TE-DEF-05 | Full suite on a clean environment | `panic: close of closed channel` in `TestWalletService_ConcurrentReplayExhaustedBalance_ExplicitSync` | The before-commit hook also fires for the replaying second request, so the test closed its `req1Entered` channel twice (test defect, not production) | Signal sent once via `sync.Once` | PASS `-race -count=3` and full suite |
| AUD-02 | M3 audit (CAPA-03 re-check) | `expected ErrAmbiguousCheckInCode, got <nil>` (`AUD-02-red-before-fix.txt`) | Code-only check-in picked an arbitrary booking on a code collision | `resolveUniqueBookingByCode` → 409 | PASS |
| AUD-12 | Coverage profile | `validity.go:35` hit count 0 | M2 basis Path 1 was never executed | `TestCalculateRenewalTermWithDuration_BasisPaths` | PASS, function 100% |
| TE-F2 (open) | Full local run under CPU load | `count headers: timeout: read tcp …:5432: i/o timeout` in `TestWalletService_ClientCancellationMidTransaction_RollsBack_M3` (FI-02); 3/240 runs under a 6-process stress set-up, 0 failures in 30 isolated runs and in every recorded CI run | Probable pooled connection keeping an expired read deadline after the context is cancelled before COMMIT | **Retained open** (owner Zohaib, risk R-12): discard the connection after a cancelled commit or retry the follow-up query; no production code changed in M3 | `final-run-11a90e2-2026-12-05.txt` |
| BB-EP-CNT-02 | Black-box execution (§2) | Designed expectation "blank title → rejected on save" does not match the build: drafts may be saved incomplete, and blank titles are rejected **at publish** | The M2 test design contradicted the FR-07 draft workflow (`TestHandler_CreateDraft_IncompleteAllowed`) | Test case corrected to FR-07: save accepted, publish → 422 (`TestPostgresRepository_PublishDraft_IncompleteAndWhitespaceRejected`) | PASS |
| BB-EP-WAL-07/08 | Black-box execution (§2) | Initial M2 audit observed no HTTP cashier top-up endpoint (`Only GET /api/wallet/me`). **Resolved (`OPEN-01`):** implemented `00014_create_user_permissions.sql`, `RequirePermission(user.PermissionCashier)`, `POST /api/wallet/top-up/cash` + `audit_logs`, JazzCash endpoints, and `Wallet.tsx` UI | FR-05 cashier top-up was unimplemented before PR #16 | Added test-first (`976a1b0` `[RED]` → `0b39d5b` `[GREEN]`), merged in PR #16 (`e07cacb`) | PASS (`TestTopUp_ValidationAndGatewayContracts`, `TestWalletTopUp_CashierAndJazzCash_Integration`, CI `47520130660`) |

## 2. Black-box test execution (M2 design: `docs/m2-black-box-test-design.md`)

Each designed case was traced to the automated test that executes it, and run against the final build.

| Case(s) | Req | Technique | Executing test(s) | Result |
|---|---|---|---|---|
| EP-AUTH-01…03 (email format/blank) | FR-01, QR-13 | EP | `TestUser_NormalizeEmail`, `TestHandler_Login_ContentTypeAndBodyLimits` | PASS |
| EP-AUTH-04/05 (correct / wrong password, dummy-hash timing) | FR-01, QR-13 | EP | `TestService_Login_Success`, `TestService_Login_Rejections_And_DummyVerification`, `TestHandler_Login_InvalidCredentials_SetsNoCookie` | PASS |
| EP-AUTH-06…08, BVA-SESS-01…06 (idle 1799/1800/1801 s, absolute 28799/28800/28801 s) | FR-01, QR-13 | EP + BVA | `TestSession_ConstantsAndInvariants`, `TestAuthenticationService_Integration`, `TestService_ValidateSession` | PASS |
| EP-PADEL-01…03 (available / held by other / booked) | FR-03, QR-01 | EP | `TestPadelRepository_HoldSlot_ConcurrencyAndExclusivity`, `service_test.go` hold cases | PASS |
| EP-PADEL-04/05, BVA-PADEL-01…03 (299/300/301 s) | FR-03 | EP + BVA | `TestSlot_EffectiveStatusAndHoldExpiration`, `TestPadelRepository_LazyHoldAndCleanExpiredHolds` | PASS |
| EP-PADEL-06…08 (idempotency first / replay / mismatched replay) | QR-04 | EP | `TestCheckout_HappyPath_Integration`, `checkout_test.go` | PASS |
| **New M3:** check-in code collision | FR-03 | EP (error guessing) | `TestVerifyTicket_DuplicateCode_RequiresBookingID_Integration` | PASS (after AUD-02 fix) |
| EP-GYM-01, 03 (valid plan, sufficient funds) | FR-04, QR-06 | EP | `TestPurchase_HappyPath_WalletDebitAnd30DayTerm_Integration` | PASS |
| EP-GYM-02 (unknown plan → 400) | FR-04 | EP | `TestHTTP_MembershipEndpoints_Integration` step 2b (**first executed at M3**) | PASS |
| EP-GYM-04 (insufficient funds, no membership) | QR-06 | EP | `TestPurchase_InsufficientFunds_Rollback_Integration` | PASS |
| EP-GYM-05/06, BVA-GYM-01…06 | QR-06 | EP + BVA | `TestPassValidity_HalfOpenInterval_QR06`, `TestEarlyRenewal_Adds30DaysToExistingExpiry_QR06`, `TestRenewal_WhenExpiredOrFirstPurchase`, `TestRenewal_EarlyRenewal_ContiguousTerm_Integration` | PASS |
| EP-WAL-01…03, BVA-WAL-01/02 (amount 0 / negative / min 1) | FR-05, QR-03 | EP + BVA | `TestPostTransaction_InputValidation` | PASS |
| EP-WAL-04/05, BVA-WAL-03…05 (balance −1 / = / +1) | QR-03 | EP + BVA | `TestWalletService_InsufficientFunds`, `TestWalletService_ConcurrentDebitsCannotBothBeFunded` | PASS |
| EP-WAL-06 (self-transfer) | FR-05 | EP | `TestPostTransaction_InputValidation` | PASS |
| EP-WAL-07/08 (cashier top-up role) | FR-05, QR-02 | EP | `TestTopUp_ValidationAndGatewayContracts`, `TestWalletTopUp_CashierAndJazzCash_Integration`, `Wallet.test.tsx` | **PASS (`OPEN-01` closed, PR #16)** |
| EP-CNT-01, 03, 04, 06 | FR-07 | EP | `TestValidateDraftTitle`, `TestPostgresRepository_PublishDraft_CompleteAnnouncementAndAchievement`, `TestPostgresRepository_ListPublishedByKind_HidesDrafts` | PASS |
| EP-CNT-02 (blank title) | FR-07 | EP | corrected case: `TestHandler_CreateDraft_IncompleteAllowed` + `TestPostgresRepository_PublishDraft_IncompleteAndWhitespaceRejected` | FAIL vs M2 design → design corrected → PASS |
| EP-CNT-05 (publish with blank body) | FR-07 | EP | `TestPostgresRepository_PublishDraft_IncompleteAndWhitespaceRejected` | PASS |

**Black-box totals:** 56 designed cases (36 EP + 20 BVA) + 2 new M3 additions (check-in code collision; Module 7 `TC-FR-08`). **55/56 executed as designed and pass**, 1 corrected and pass (`EP-CNT-02`), 0 blocked (**execution rate 56/56 = 100%** after closing `OPEN-01`).

## 3. White-box test execution (M2 design: `docs/m2-white-box-test-design.md`)

V(G) is re-measured on the final code with the AST tool (`complexity-tool.go.txt`), counting each
`&&`/`||` as a decision. Branch execution is read from the coverage profile.

| Unit | Final V(G) | Basis paths required | Paths executed | Function statement coverage | Notes |
|---|---|---|---|---|---|
| `membership.CalculateRenewalTermWithDuration` | 4 | 4 | **4** | **100%** | M2 doc gave both 5 and 4 for this graph; 4 is correct (`if`, `if a‖b`). Path 1 was never executed before M3 (AUD-12). |
| `wallet.Service.PostTransactionWithResult` | 14 (compound conditions counted) | 14 | 13 | **96.8%** (was 93.5% before FI-04) | M2 stated V(G)=10 but listed only 8 paths. `TestWalletService_DatabaseUnavailable_FailsCleanly_M3` now drives the outage path. This executes the pre-flight query failure branch (`service.go:115`). One path is still unexecuted: the pre-flight query succeeds but `pool.Begin` then fails (`service.go:127`). Accepted: it needs a fault-injecting driver to fail between two calls. |
| `padel.HoldCleanerWorker.loop` | 6 | 6 | 6 | **100%** (was 92.3%) | The "sweep failed → log WARN" branch (`worker.go:146`) is now executed by `TestHoldCleanerWorker_SurvivesSweepFailures_InjectedFailure`. |
| **New M3:** `padel.resolveUniqueBookingByCode` | 7 | 4 behavioural paths (0 / 1 / 2 matches, DB error) | 3 | 81.2% | The DB-error path is untested; accepted (same pattern as other repository query errors). |
| **New M3:** `database.rollbackUnlessCommitted` | 3 | 3 | 3 | **100%** | |

## 4. Coverage (actual tool output)

### 4.1 Backend: core business logic

**Final measurement (`main` at `11a90e2`, backend unchanged through `81c3037`; `final-run-11a90e2-2026-12-05.txt`):**
**10 domain packages: 3077 / 4074 statements = 75.5%** (requirement ≥ 60%: met); all internal packages 75.3%.
Per package: auth 87.6%, authentication 88.8%, content 88.0%, event 71.6%, facility 67.2%, membership 69.9%,
padel 76.5%, session 80.6%, user 76.2%, wallet 72.3%. Every domain package is above 60%.

M3 audit baseline (before PRs #16–#18 added `event` as the 10th domain package), kept for the M3 trend:

| Package | Statements | Coverage | | Package | Statements | Coverage |
|---|---|---|---|---|---|---|
| auth | 129 | 87.6% | | padel | 902 | 76.4% |
| authentication | 274 | 90.5% | | session | 98 | 80.6% |
| content | 418 | 78.9% | | user | 72 | 87.5% |
| facility | 885 | 67.2% | | wallet | 320 | 67.2% |
| membership | 365 | **69.9%** (was 56.7%) | | | | |

Audit baseline core business logic (9 domain packages): 2539 / 3463 statements = 73.3%.
All internal packages including infrastructure at the audit baseline: 73.4%. Full per-function listing:
`backend-coverage-func.txt`; raw profile for `go tool cover -html`: `backend-coverage.out`.

**Closed (`OPEN-02`):** `membership` was previously 56.7% because its HTTP handler (`GetPlan`, `UpdatePlan`, validation/error paths) had only happy-path integration coverage. Adding `backend/internal/membership/handler_test.go` raised `membership` statement coverage to **69.9%**, bringing every core domain package above 60%.

### 4.2 Frontend

Final (`main` at `81c3037`, 271 tests; `frontend-final-81c3037-2026-12-06.txt`): Statements **86.14%** (7789/9042) · Branches **80.72%** (1470/1821) · Functions **72.29%** (227/314) · Lines **86.14%** (7789/9042).

### 4.3 Test effectiveness, beyond the percentage

The rubric asks whether the tests are relevant and effective, not just how much they cover.
Evidence that they detect real faults:

| Check | Result |
|---|---|
| **Mutation test MUT-01:** disable sorted-UUID lock ordering in `wallet.PostTransactionTx` | Killed. `TestWalletService_BidirectionalTransfers_NoDeadlock_M3` fails with `deadlock detected (SQLSTATE 40P01)` (`MUT-01-lock-ordering-disabled.txt`); passes with ordering restored |
| Race detector on full suite | Found 1 production race (TE-DEF-03) and 1 test race (TE-DEF-04); now clean |
| Regression tests written RED before the fix | TE-DEF-03 and AUD-02 (logs in `docs/evidence/m3/`); RF-01/02/03 helpers tested before extraction (`[RED]`→`[GREEN]`→`[REFACTOR]` commits) |

## 5. Concurrency correctness & injected-failure scenarios (SE423, 10 marks)

| ID | Scenario (deliberately injected or tested) | Test | Expected graceful behaviour | Result |
|---|---|---|---|---|
| C-01 | 50 users check out the same slot at once | `TestCheckout_Concurrency_50Contenders_Integration` | Exactly 1 booking, 1 debit | PASS |
| C-02 | 10 concurrent debits of the full balance | `TestWalletService_ConcurrentDebitsCannotBothBeFunded` | Exactly 1 succeeds, 9 × `ErrInsufficientFunds`, balance 0 | PASS |
| C-03 | 40 opposite-direction transfers A↔B at once | `TestWalletService_BidirectionalTransfers_NoDeadlock_M3` | No 40P01, money conserved (mutation-verified) | PASS |
| C-04 | Worker Start/Stop from 8 goroutines × 50 cycles | `TestHoldCleanerWorker_ConcurrentStartStopRestart` | No race, no panic, no hang | PASS |
| C-05 | Concurrent replay of the same / conflicting reference | `TestWalletService_ConcurrentReplay*_ExplicitSync`, `…SameReference` | One posting; conflicts rejected | PASS |
| FI-01 | Forced failure writing the 2nd ledger entry | `TestWalletService_ForcedFailureOnSecondEntryRollsBackAtomically`, `TestCheckout_AtomicRollback_FailureInjection_Integration` | Full rollback, no partial money movement | PASS |
| FI-02 | Client disconnects (context cancelled) after writes, before COMMIT | `TestWalletService_ClientCancellationMidTransaction_RollsBack_M3` | Error returned, nothing persisted, retry succeeds | PASS |
| FI-03 | DB error in 3 consecutive background sweeps | `TestHoldCleanerWorker_SurvivesSweepFailures_InjectedFailure` | Each failure logged `[WARN]`; worker keeps running; next sweep releases the hold | PASS |
| FI-04 | Database unavailable (pool closed) | `TestWalletService_DatabaseUnavailable_FailsCleanly_M3` | Wrapped infrastructure error, no panic, not misreported as a business error | PASS |
| FI-05 | Audit-log insert fails during publish | `TestPostgresRepository_PublishDraft_ForcedAuditFailure_Rollback` | Publish rolled back | PASS |

## 6. Open items (traceable dispositions)

| ID | Item | Disposition | Owner |
|---|---|---|---|
| OPEN-01 | FR-05 cashier top-up has no HTTP endpoint or UI, so EP-WAL-07/08 cannot execute | **Closed:** implemented test-first (`976a1b0` `[RED]` → `0b39d5b` `[GREEN]`) with `00014_create_user_permissions.sql`, `RequirePermission(user.PermissionCashier)`, `POST /api/wallet/top-up/cash` + `audit_logs`, `POST /api/wallet/top-up/initiate`, `POST /api/wallet/webhook/jazzcash`, and `Wallet.tsx` UI; verified by `TestTopUp_ValidationAndGatewayContracts`, `TestWalletTopUp_CashierAndJazzCash_Integration`, `Wallet.test.tsx`, and CI run `47520130660` | Zohaib (wallet owner) |
| OPEN-02 | `membership` coverage 56.7% | **Closed:** added `backend/internal/membership/handler_test.go` (`GetPlan`, `UpdatePlan` validation/401/403/404/500, `GetMySummary`, `PurchasePass`, `ListMembershipsAdmin`), raising `membership` coverage to **69.9%** | Arman / Zohaib |

## 7. CI pipeline evidence

| Run # | Trigger (branch / PR) | Commit | Backend job | Frontend job | Link |
|---|---|---|---|---|---|
| 1 | push `main` (M2) | `e3f5d1b` | **failure** (cookie max-age jitter) | success | Actions run #1 |
| 2 | push `main` (M2) | `977953c` | success | success | Actions run #2 |
| 3 | PR #15 (`fix/padel-contracts-and-legacy-routes`) | `5f76df9` | **failure** (`chk_padel_bookings_updated_after_created` from `.Truncate(time.Second)`) | success | [run 47520123154](https://github.com/ArmanWali/Giki-Sports-Complex/actions/runs/47520123154) |
| 4 | PR #15 (`fix/padel-contracts-and-legacy-routes`) | `dc8ef03` | **success** (reverted `.Truncate(time.Second)`) | success | [run 47520514298](https://github.com/ArmanWali/Giki-Sports-Complex/actions/runs/47520514298) |
| 5 | PR #16 (`feat/wallet-cashier-rbac-and-jazzcash`) | `0b39d5b` | **success** (`-race -tags integration`, Postgres 17) | success | [run 47520130660](https://github.com/ArmanWali/Giki-Sports-Complex/actions/runs/47520130660) |
| 6 | `test/content-image-urls` (`CON-T1`/`CON-T2`) | `dc80a23` | **success** | success | [run 47514961175](https://github.com/ArmanWali/Giki-Sports-Complex/actions/runs/47514961175) |
| 7 | push `main` (`FE-T1`) | `d29166c` | **success** | success | [run 47515099510](https://github.com/ArmanWali/Giki-Sports-Complex/actions/runs/47515099510) |
| 8 | PR #16 (`feat/wallet-cashier-rbac-and-jazzcash` final) | `220c2b7` | **success** | success | [run 47520816159](https://github.com/ArmanWali/Giki-Sports-Complex/actions/runs/47520816159) |
| 9 | push `main` (PR #16 merge) | `e07cacb` | **success** | success | [run 47524176592](https://github.com/ArmanWali/Giki-Sports-Complex/actions/runs/47524176592) |
| 10 | push `main` (`FE-T2`, `FE-T3`, `PadelBooking` flake fix) | `27b0e51` | **success** | **success** (231/231) | [run 47527614702](https://github.com/ArmanWali/Giki-Sports-Complex/actions/runs/47527614702) |
| 11 | push `main` (PR #15 merge `fix/padel-contracts`) | `aa6959f` | **success** | **success** | [run 47529619132](https://github.com/ArmanWali/Giki-Sports-Complex/actions/runs/47529619132) |
| 12 | push `main` (PR #17 merge Module 7 `feature/event-management`) | `397de9b` | **success** (15 pkgs incl. `event`) | **success** (**236/236**, 16 files) | [run 47534935744](https://github.com/ArmanWali/Giki-Sports-Complex/actions/runs/47534935744) |
| 13 | push `main` (PR #18 merge `OPEN-02` `membership` coverage) | `c2813bb` | **success** (`membership` 69.9%) | **success** (**236/236**, 16 files) | [run 47535826800](https://github.com/ArmanWali/Giki-Sports-Complex/actions/runs/47535826800) |
| 14 | push `main` (PR #20 merge `test/frontend-validation-and-types`) | `028efa5` | **success** | **success** (**271/271**, 19 files) | [run 47651606785](https://github.com/ArmanWali/Giki-Sports-Complex/actions/runs/47651606785) |
| 15 | push `main` (DOC-F1 sync, tagged `v3.0-m3`) | `81c3037` | **success** | **success** (**271/271**, 19 files) | [run 47671874199](https://github.com/ArmanWali/Giki-Sports-Complex/actions/runs/47671874199) |

The GitHub Actions API reported **126** workflow runs in total on 2026-12-06; the rows above are the ones cited as evidence.

Download each run's `backend-coverage` and `frontend-coverage` artifacts. The coverage figures in
the GitHub job summary match §4 for the audited baseline; PRs #17–#18 artifacts carry the expanded 15-package (`event`) and 16-file (`236`-test) figures. Additional local non-functional verification logs (`QR-07-load-benchmark.txt`, `QR-15-backup-restore-drill.txt`, `QR-09-QR-11-browser-and-keyboard-check.txt`, and `QR-08-usability-checklist.md`) reside in `docs/evidence/m3/`.
