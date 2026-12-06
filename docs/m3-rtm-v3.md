# Requirements Traceability Matrix v3 (final, M3)

Supersedes RTM v2 (`docs/m2-vv-plan-rtm-and-risk.md` §3). Every "Verified" row cites a test that
appears in the final run (`docs/evidence/m3/backend-test-summary.txt` or
`frontend-test-and-coverage.txt`). Status values:

- **Verified (auto):** an automated test executes the requirement on the final build and passes.
- **Verified (manual):** verified by a recorded manual procedure; no automated test.
- **Partially verified:** part of the requirement has no executable verification. The open item is named.
- **Not met:** the build does not satisfy the stated criterion. A disposition is given.

Changes from v2 are marked **Δ**.

## Functional requirements

| ID | Requirement | Owner | Implementation | Verification (final run) | Status |
|---|---|---|---|---|---|
| FR-01 | Authentication, sessions, RBAC | Zohaib | `auth`, `authentication`, `session`, `user` | `TestService_Login_*`, `TestAuthenticationService_Integration`, `TestMiddleware_RequireAnyRole`, `TestPostgresSessionRepository_Integration` | Verified (auto) |
| FR-02 | Facilities directory, timetables, Strategy eligibility | Arman | `facility`, `seed` | `policy_test.go` (**Δ** v2 cited non-existent `facility/service_test.go`), `TestFacility*HTTP_Integration`, `TestDecodeStrictJSON` | Verified (auto) |
| FR-03 | 5-min padel holds, checkout, ticket check-in | Zohaib | `padel` | `TestCheckout_Concurrency_50Contenders_Integration`, `TestSlot_EffectiveStatusAndHoldExpiration`, `TestHoldCleanerWorker_*`, **Δ** `TestVerifyTicket_DuplicateCode_RequiresBookingID_Integration` | Verified (auto) |
| FR-04 | 30-day gym membership purchase/renewal | Arman | `membership` | `TestPurchase_*_Integration` (**Δ** v2 cited non-existent `membership/service_test.go`), `TestCalculateRenewalTermWithDuration_BasisPaths`, `TestHTTP_MembershipEndpoints_Integration` (incl. EP-GYM-02) | Verified (auto) |
| FR-05 | Double-entry wallet ledger, **cashier top-up**, JazzCash | Zohaib | `wallet`, `devwallet`, `user_permissions` (`00014`), `Wallet.tsx` | Ledger: `TestWalletService_*` (14 integration + unit). JazzCash & Cashier HTTP/RBAC/UI: `adapter_test.go`, `TestMiddleware_RequirePermission`, `TestTopUp_ValidationAndGatewayContracts`, `TestWalletTopUp_CashierAndJazzCash_Integration`, `Wallet.test.tsx` (CI runs `47520130660`, `47524176592`, PR #16 `e07cacb`) | **Δ Verified (auto)** (closes `OPEN-01`) |
| FR-06 | Admin cancellation with single refund | Zohaib | `padel` `CancelBooking` | `cancellation_test.go`, `cancellation_integration_test.go` | Verified (auto) |
| FR-07 | Announcements/achievements draft → published | Abdullah | `content` | `TestPostgresRepository_PublishDraft_*` (**Δ** v2 cited non-existent `content/service_test.go`), `TestRespondDraftError_Mapping`, frontend `AdminContent.test.tsx`, `DraftEditor.test.tsx`. **Δ** EP-CNT-02 corrected: blank title is allowed in a draft and rejected at publish | Verified (auto) |
| FR-08 | Event reservations & blockouts | Abdullah / Zohaib | `event` package, migration `00015_create_events_and_blockouts.sql`, `Events.tsx` | `TestService_CreateEventWithBlockout_ValidationAndConflicts`, `TestEventBlockout_CancelsAndRefundsConflictingBookings_Integration`, `TestEventBlockout_ForcedRefundFailure_AtomicRollback_Integration` (`TC-FR-08`), `TestEventHTTP_RBAC_Integration`, `Events.test.tsx` | **Δ Verified (auto)** |
| FR-09 | Structured admin audit logs | Abdullah | `audit_logs` table; facility/content/padel repositories | `TestPostgresRepository_PublishDraft_ForcedAuditFailure_Rollback`, facility audit-failure rollback cases | Verified (auto) |

## Quality requirements (ISO/IEC 25010)

| ID | Characteristic | Criterion | Verification (final run) | Status |
|---|---|---|---|---|
| QR-01 | Reliability | ≤ 1 booking among 50 simultaneous contenders | `TestCheckout_Concurrency_50Contenders_Integration` (`-race`) | Verified (auto) |
| QR-02 | Security | Unauthorized roles get 403 | `TestMiddleware_RequireAnyRole`, membership HTTP test step 5 | Verified (auto) |
| QR-03 | Functional suitability | Balance = Σcredits − Σdebits; no partial charges | `TestWalletService_BalancedEntriesAndDerivedBalances`, FI-01/FI-02, **Δ** C-03 money conservation | Verified (auto) |
| QR-04 | Reliability | Replays produce 1 charge, 1 booking | `TestCheckout_HappyPath_Integration`, `TestPurchase_IdempotencyReplay_Integration`, `TestWalletService_ConcurrentRequestsWithSameReference` | Verified (auto) |
| QR-05 | Functional suitability | Timetable & eligibility rules | `TestStrategyPattern_*`, `TestFacilityRepository_ListAndAssociations` | Verified (auto) |
| QR-06 | Functional suitability | Pass valid on [T, T+30d) | `TestPassValidity_HalfOpenInterval_QR06` + basis paths (**Δ** Path 1 first executed at M3) | Verified (auto) |
| QR-07 | Performance | p95 ≤ 2 s reads, ≤ 3 s checkout | Verified by real concurrent HTTP load test (`docs/evidence/m3/QR-07-load-benchmark.txt`): 100 goroutines, 2,000 requests (70% reads / 20% holds / 10% checkouts) against Fiber + Postgres 17 completed in `1.056 s` (`1,893.5 req/s`); Read `p95=142.306 ms`, Hold `p95=89.532 ms`, Checkout `p95=291.8 ms`, `0 / 2000` unexpected 5xx, `double_entry_net_sum=0`, `duplicate_active_bookings=0` | **Verified (auto, local load harness)** |
| QR-08 | Usability | First booking ≤ 3 min (≥ 4/5 users) | Automated booking UI flow verified (`Padel.test.tsx`); standardized 5-participant walkthrough script & log sheet created (`docs/evidence/m3/QR-08-usability-checklist.md`) — live human session marked pending without fabricated timings | Manual checklist ready (**live 5-user trial pending**) |
| QR-09 | Usability | No keyboard traps | Automated headless Chrome (`Chrome/158.0.8127.108`) Tab-key focus check (`docs/evidence/m3/QR-09-QR-11-browser-and-keyboard-check.txt`): 8 distinct focus targets on `/login` with 0 traps; modal/time-picker live spot check retained in checklist | Verified (headless Chrome; live modal walk pending) |
| QR-10 | Maintainability | Automated regression suite passes on all core packages | CI runs full Go unit + Postgres 17 integration `-race` across all **15** `internal/*` packages + **271/271** Vitest frontend tests across **19** files per push (772 backend cases; CI run `47671874199`) (was 167/278 backend, 0 frontend at M2) | Verified (auto) |
| QR-11 | Compatibility | Usable at 390 px and 1366 px | Headless Chrome verified 0 horizontal overflow across `/`, `/padel`, `/membership`, `/wallet`, `/events`, `/login` at `390 px` & `1366 px` (`docs/evidence/m3/QR-09-QR-11-browser-and-keyboard-check.txt`); macOS Safari/Firefox spot check not available on Windows host | Verified (Chrome auto; Firefox/Safari pending) |
| QR-12 | Compatibility | JazzCash callback verification | `adapter_test.go`, `topup_integration_test.go` | Verified (auto, sandbox not exercised: R-06) |
| QR-13 | Security | Argon2id; 30 m idle / 8 h absolute sessions | `TestPassword_*`, BVA-SESS-01…06 | Verified (auto) |
| QR-14 | Maintainability | `go vet`/`tsc` clean **and cyclomatic complexity ≤ 10** | `go vet`, `tsc -b`, gofmt gate: pass. **Δ CC ≤ 10 is not met:** 52 of 361 functions exceed 10 (`complexity-after.txt`); v2 marked this PASSED without measuring. Reduced from 54 by RF-01/RF-03. | **Δ Not met (partially)**: criterion revised in SQAP to "no new function > 15 without justification; existing hotspots tracked (R-16)" |
| QR-15 | Reliability | Migrations apply/revert cleanly; DB backup/restore DR `<= 30 min` | `TestMigrationIntegration_*`; CI applies all **15** migrations cleanly; DR drill (`docs/evidence/m3/QR-15-backup-restore-drill.txt`) dumped `66,452` bytes via `pg_dump` and restored Postgres 17 cleanly in **`591 ms`** with `100% MATCH` across ledger/booking/membership/blockout reconciliation | **Verified (auto)** |

## Summary

| | Count |
|---|---|
| Requirements | 24 (9 FR + 15 QR) |
| Verified (auto) | 20 (9 FR + 11 QR, now including `QR-07` load benchmark & `QR-15` DR drill) |
| Browser auto + manual follow-up | 3 (`QR-09` & `QR-11` Chrome verified / Firefox-Safari pending; `QR-08` `[PENDING LIVE WALKTHROUGH]`) |
| Partially verified | 0 (`OPEN-01` & `OPEN-02` closed; Module 7 FR-08 merged in PR #17) |
| Not met (with disposition) | 1 (QR-14 complexity criterion) |

**v2 → v3 corrections:** 3 references to non-existent test files fixed; 2 "PASSED" claims without
evidence (QR-07, QR-14) audited (`QR-07` now backed by `QR-07-load-benchmark.txt`, `QR-14` retained with disposition); `OPEN-01`/`FR-05` closed in PR #16 (`e07cacb`); `FR-08`/Module 7 closed in PR #17 (`397de9b`); `OPEN-02` closed in PR #18 (`c2813bb`); `QR-09`/`QR-11`/`QR-15` backed by `docs/evidence/m3/`.
