# M3 Final Risk Register (SE431)

Continuation of the register opened at M1 (12 risks) and reviewed at M2
(`docs/m2-vv-plan-rtm-and-risk.md` §4). Scale unchanged: Probability P ∈ {1,2,3} × Impact
I ∈ {1,2,3} = score 1–9; **High ≥ 6, Medium 3–4, Low ≤ 2**. Priority = rank by current score,
then by impact.

**What changed at M3:** we stopped judging mitigations by whether they were *implemented* and
started judging them by whether *evidence shows they worked*. Each row's "Effectiveness" column
cites a test, log or measurement a grader can re-run. Two M2 assessments did not survive this check
(R-07 and R-12); they are re-scored honestly below.

## 1. Register

| ID | Risk | Owner | M1 P×I | M2 residual | **M3 P×I = score** | Priority | Mitigation (as implemented) | Effectiveness: M3 evidence | M3 status | Residual risk after M3 |
|---|---|---|---|---|---|---|---|---|---|---|
| R-01 | Two users confirm the same padel slot | Zohaib | 3×3=9 | 2 | 1×2=**2** | 9 | `SELECT … FOR UPDATE` on slot + unique constraint + double-checked idempotency (CAPA-01) | `TestCheckout_Concurrency_50Contenders_Integration` passes under `-race` in the final run; exactly 1 of 50 contenders succeeds | **Closed (mitigated)** | Low. Depends on the DB constraint, which is covered by a migration test. |
| R-02 | Partial checkout: money debited without booking, or vice versa | Zohaib | 2×3=6 | 2 | 1×2=**2** | 10 | Single `pgx.Tx` via Unit of Work / Abstract Factory | `TestCheckout_AtomicRollback_FailureInjection_Integration`, `TestWalletService_ForcedFailureOnSecondEntryRollsBackAtomically`, **new** `…ClientCancellationMidTransaction_RollsBack_M3` (no header, balance unchanged, retry succeeds) | **Closed** | Low |
| R-03 | Missing role checks permit unauthorized actions | Zohaib | 2×3=6 | 2 | 1×2=**2** | 11 | `RequireAnyRole` + trusted-Origin check on mutating routes | `TestMiddleware_RequireAnyRole`, authentication HTTP integration suite (90.5% coverage) | **Closed** | Low |
| R-04 | Facility eligibility rules applied wrongly | Arman | 3×2=6 | 2 | 1×2=**2** | 12 | Strategy pattern `EligibilityPolicy` | `policy_test.go` decision tables; facility HTTP integration suites green after RF-01 refactor | **Closed** | Low |
| R-05 | Migration failure / schema corruption | Arman | 2×3=6 | 2 | 1×2=**2** | 13 | Goose + advisory lock; CI now applies all 13 migrations to a fresh Postgres on every push | `TestMigrationIntegration_*` (database pkg); CI "Apply Database Migrations" step | **Closed** | Low |
| R-06 | Payment provider (JazzCash) sandbox unavailable | Zohaib | 3×2=6 | 2 | 2×1=**2** | 14 | Adapter pattern + `MockPaymentAdapter` | `adapter_test.go` signature/verification cases pass. Live sandbox still not exercised. | **Accepted** | Medium for production, Low for the course demo (mock gateway). |
| R-07 | Integration overload / late integration across 7 modules | Arman | 3×3=9 | 2 | 2×2=**4** | 5 | Modular monolith; TDD commits per module | **M2 assessment was optimistic.** `git log` shows 27 of 31 commits on 21–22 Nov (integration was compressed into 2 days), and integration tests had never run in CI. M3: integration suites now gate every push; M3 work is planned as per-member PRs (see `m3-scm-and-contribution-plan.md`). | **Open: monitored until submission** | Medium until the M3 PRs are merged on time |
| R-08 | Event blockout races an active booking | Abdullah / Zohaib | 2×3=6 | 2 | 1×2=**2** | 15 | Facility row lock (`FOR UPDATE`), atomic booking cancellation + 100% `PADEL_REFUND` + `audit_logs` in one `pgx.Tx` | `TestEventBlockout_CancelsAndRefundsConflictingBookings_Integration`, `TestEventBlockout_ForcedRefundFailure_AtomicRollback_Integration` (`TC-FR-08`) | **Closed** | Low |
| R-09 | Gym pass expiry miscalculated | Arman | 2×2=4 | 1 | 1×1=**1** | 18 | Pure function, half-open interval, controlled clock | **Gap found and fixed:** basis Path 1 had never executed (AUD-12). Now `TestCalculateRenewalTermWithDuration_BasisPaths` reaches 100% of the function. | **Closed** | Low. Membership package coverage is still the lowest core package (see GQM M1.2). |
| R-10 | Mobile layout broken | Abdullah | 2×2=4 | 1 | 1×1=**1** | 19 | Tailwind responsive layout | Manual check at 390 px / 1366 px (Chrome, Firefox) recorded at M2; re-checked on final build for the demo | **Closed** | Low |
| R-11 | Unverifiable AI-generated logic | All | 2×3=6 | 2 | 2×2=**4** | 6 | Fagan inspection; AI Usage Log; owner must defend | The M3 audit found QA records describing fixes that were never made (AUD-01…04): exactly the failure this risk predicts. Mitigations: `docs/ai-usage-log.md` with verification evidence per entry; PA-M3-01 (no CLOSED without a SHA plus a re-run test) | **Open: monitored** | Medium until the M1/M2 AI-log back-fill is done and every member rehearses Q&A on their module |
| R-12 | CI / test-environment drift | Arman | 2×2=4 | 1 | **Realised at M2 → 1×2=2** | 16 | Pinned versions, Docker Compose | **Risk materialised:** CI used Go 1.23 vs `go 1.26.5`, never ran integration or frontend tests, and drift hid TE-DEF-01/02 (AUD-05). M3 fix: `go-version-file`, Postgres service, `-tags integration -race`, Vitest, gofmt gate. | **Closed after corrective action** | Low |
| R-13 | **New (M3):** QA records diverge from the code (closed CAPAs not actually implemented) | SE431 lead | n/a | n/a | 2×3=**6** → after PA-M3-01: 1×2=**2** | 1 | Independent re-verification audit; PA-M3-01 closure rule | AUD-01…05, 11, 12 found and corrected at M3 | **Closed for M3**; rule stays in SQAP | Low |
| R-14 | **New (M3):** 4-digit check-in code collisions check in the wrong customer | Zohaib | n/a | n/a | 3×3=**9** before fix → 1×2=**2** | 2 | Ambiguity detection + 409 + booking-ID disambiguation (AUD-02) | `TestVerifyTicket_DuplicateCode_RequiresBookingID_Integration` RED → GREEN | **Mitigated; accepted residual** | Low. Attendants need the booking ID more often as volume grows; a 6-character code would remove this. |
| R-15 | **New (M3):** Background-worker concurrency failure (race / panic / hang) | Zohaib | n/a | n/a | 2×3=**6** before fix → 1×2=**2** | 3 | Start/Stop serialised; loop owns its channels; failed sweeps logged, worker keeps running | `TestHoldCleanerWorker_ConcurrentStartStopRestart` (RED: 4 data races + hang; GREEN `-race -count=5`); `…SurvivesSweepFailures_InjectedFailure` | **Closed** | Low |
| R-16 | **New (M3):** `padel.Service.Checkout` complexity (CC 33, 202 lines) hinders safe change | Zohaib | n/a | n/a | 2×2=**4** | 7 | Deliberately not refactored late in M3 (see refactoring report); protected by concurrency + failure-injection tests | Coverage of padel package 76%; 50-contender + rollback tests green | **Accepted** | Medium for future maintenance; not a submission risk |
| R-17 | **New (M3):** Uneven, late individual contribution evidence lowers individual marks (§7: 20%) | All | n/a | n/a | 3×2=**6** | 4 | Per-member M3 branches/PRs, each member authors their own commits (`m3-scm-and-contribution-plan.md`); `.mailmap` | M2 commit split 15 / 9 / 7. Re-measure at submission. | **Open** | Depends on M3 PR activity |

## 2. Mitigation effectiveness summary

| Outcome | Risks |
|---|---|
| Mitigation **proven effective** by re-runnable evidence | R-01, R-02, R-03, R-04, R-05, R-08, R-09 (after gap fix), R-15 |
| Mitigation **failed or was overstated**, corrected at M3 | R-12 (realised), R-07 (re-scored up), R-11 (re-scored up), R-13 (new) |
| **Accepted** residual risk with justification | R-06, R-14, R-16 |
| **Open** at submission, monitored | R-07, R-11, R-17 |

## 3. Risk trend (count by band)

| Milestone | High (≥6) | Medium (3–5) | Low (≤2) | Total |
|---|---|---|---|---|
| M1 | 10 | 2 | 0 | 12 |
| M2 (as reported) | 0 | 0 | 12 | 12 |
| M3 (current scores) | 1 (R-17) | 3 (R-07, R-11, R-16) | 13 | 17 |

M2 reported every risk as Low. M3 shows that was too optimistic for R-07, R-11 and R-12. The
register is more credible with three Medium/High rows backed by evidence than with twelve
unverified Lows.
