# M3 Final Quality Audit & CAPA Closure (SE431)

**Audit type:** Internal product/process audit (IEEE 730 §5.4.6 / IEEE 1028 audit), M3 baseline.
**Audit date:** 2026-12-03 · **Audited baseline:** `main` @ `977953c` plus M3 work branches.
**Lead auditor:** _(SE431 M3 lead, see §6)_ · **Auditees:** module owners.

## 1. Audit objective and method

Every quality claim recorded at M1/M2 that the SQAP relies on was checked against **objective
evidence in the repository**, not against the M2 report:

1. Every CAPA marked CLOSED in `docs/m2-fagan-inspection-report.md` was traced to the code it claims
   to have changed (grep and code reading) and to the test it names.
2. Every static-analysis finding in `docs/m2-static-analysis-and-scm.md` was re-checked against a
   fresh tool run.
3. Every test referenced in the RTM (`docs/m2-vv-plan-rtm-and-risk.md` §3) was checked to exist and
   pass.
4. The full suite was executed for the first time **with the `integration` build tag against a real
   PostgreSQL 17** and with the Go race detector. M2 CI ran unit tests only.

## 2. Findings summary

| ID | Source checked | Finding | Severity | Disposition |
|---|---|---|---|---|
| AUD-01 | CAPA-02 | M2 record says hold-expiry comparisons were "normalized … `Truncate(time.Second)`". No such code exists in `internal/padel`. The behaviour is nonetheless correct: `IsHoldExpired` uses half-open `!now.Before(expiry)`, and `TestSlot_EffectiveStatusAndHoldExpiration` covers *exact expiry* and *past expiry*. | Minor (record inaccuracy) | **Closed: record corrected.** CAPA-02 corrective-action text amended to describe the actual mechanism. No code change needed. |
| AUD-02 | CAPA-03 | M2 record says check-in code generation was "bounded to 10 attempts … `ErrCodeGenerationFailed`". Actual code: single 4-digit code (9 000 values), **non-unique** index, no retry. Code-only verification used `QueryRow`, which **silently checked in an arbitrary booking** when two bookings shared a code. Birthday bound: ~100 live bookings gives ≈ 42% chance of at least one collision. | **Major** (wrong customer checked in) | **Reopened → fixed → closed.** RED test `TestVerifyTicket_DuplicateCode_RequiresBookingID_Integration` failed (`got <nil>`); fix `resolveUniqueBookingByCode` + `ErrAmbiguousCheckInCode` (HTTP 409); GREEN. Evidence `docs/evidence/m3/AUD-02-red-before-fix.txt`. |
| AUD-03 | CAPA-04 | M2 record says rollback errors are now checked and logged. Code still had `_ = tx.Rollback(ctx)` / `defer tx.Rollback(ctx)` at **20 sites**. | Minor | **Reopened → fixed → closed** via `database.RollbackUnlessCommitted` (RF-02), unit-tested. |
| AUD-04 | RTM v2 | 3 RTM rows cite test files that do not exist: `facility/service_test.go`, `membership/service_test.go`, `content/service_test.go`. | Minor | **Closed.** RTM v3 points to real tests (`facility/policy_test.go`, `membership/purchase_integration_test.go`, `content/repository_integration_test.go`). |
| AUD-05 | CI / SCM gates (R-12) | M2 CI ran `go test ./internal/...` **without** the `integration` tag, with Go 1.23 against `go 1.26.5` in `go.mod`, and never ran the 213 Vitest tests. Wallet, padel-checkout, migration and concurrency suites were never executed in CI. | Major (process) | **Closed.** CI rebuilt: Postgres 17 service, migrations, `-tags integration -race`, gofmt gate, Vitest + coverage, artifacts. |
| AUD-06 | Test execution | Integration suites had never run cleanly: TE-DEF-01 (tests assume a migrated dev DB), TE-DEF-02 (stale seed counts 8/50 vs 11/77). | Minor | **Closed.** CI applies migrations before tests; seed test derives counts from fixtures. |
| AUD-07 | Concurrency (`-race`) | First race-detector run found TE-DEF-03 (production `HoldCleanerWorker` restart race → data race, `close of closed channel` panic, or hang) and TE-DEF-04 (unsynchronised test double). | **Major** | **Closed.** Test-first fix; `-race -count=5` green. Evidence `TE-DEF-03-red-before-fix.txt` / `TE-DEF-03-green-after-fix.txt`. |
| AUD-08 | SA-06 (deferred at M2) | Main JS chunk 509.37 kB > 500 kB. | Low | **Closed.** Route-level `React.lazy` splitting: main chunk 328.48 kB, warning gone. |
| AUD-09 | Static analysis | 27 Go files failed `gofmt -l` (new finding SA-07). | Low | **Closed.** Formatted; gofmt is now a blocking CI gate. |
| AUD-11 | CAPA-05 | Godoc did not state the shared-`pgx.Tx` contract that DEF-05 asked for. | Minor | **Closed.** Contract documented. |
| AUD-12 | White-box design (M2) Unit 1 | Coverage profile showed basis **Path 1** of `CalculateRenewalTermWithDuration` (`duration <= 0` default, `validity.go:35`) had **never executed**, though M2 marked it covered. The M2 doc also reports V(G)=5 and V(G)=4 for the same graph. Unit 2 states V(G)=10 but derives only 8 basis paths and claims 100%. | Minor | **Closed.** `TestCalculateRenewalTermWithDuration_BasisPaths` executes all paths (function coverage 100%). Final white-box tables corrected in `m3-test-execution-and-coverage.md` §3. |
| AUD-10 | Contribution traceability | One member committed under two identities (`zohaibkhan745` / `zohiabkhan745`). | Low | **Closed.** `.mailmap` added; `git shortlog -sne` now shows 3 identities. |

**Root cause shared by AUD-01…05:** M2 QA records were written to describe the *intended* fix and
marked CLOSED without a verifier re-running a named test or citing a commit. The same pattern
appears in the M2 RTM, where every row shows PASSED including rows whose test did not exist.
**Preventive action (PA-M3-01):** a CAPA or RTM row may be marked CLOSED/PASSED only with (a) a
commit SHA and (b) a test name that a second member has run and seen pass, or a CI run link. This
rule is now in SQAP §8 (Problem reporting and corrective action).

## 3. CAPA register: final status

| CAPA | Defect | M2 status | M3 verification | **Final status** | Evidence |
|---|---|---|---|---|---|
| CAPA-01 | DEF-01 idempotency window (Critical) | Closed | Post-lock re-check present at `padel/service.go` (second `FindBookingByIdempotency` after `LockSlotForBooking`); `TestCheckout_Concurrency_50Contenders_Integration` passes under `-race` | **CLOSED: verified** | full-suite log |
| CAPA-02 | DEF-02 hold-expiry boundary (Major) | Closed | See AUD-01 | **CLOSED: record corrected** | `model_test.go` boundary cases |
| CAPA-03 | DEF-03 check-in codes (Major) | Closed | See AUD-02 | **CLOSED at M3 after rework** | AUD-02 logs |
| CAPA-04 | DEF-04 swallowed rollback (Minor) | Closed | See AUD-03 | **CLOSED at M3 after rework** | `rollback_test.go` |
| CAPA-05 | DEF-05 factory godoc (Minor) | Closed | M3 check: godoc existed but did not state that all repositories share one `pgx.Tx`, which is the specific gap DEF-05 named (AUD-11) | **CLOSED at M3 after rework**: transaction contract added to the godoc | `padel/unit_of_work.go:48` |
| CAPA-M3-01 | TE-DEF-03 worker race | n/a | Fixed test-first | **CLOSED** | TE-DEF-03 logs |
| CAPA-M3-02 | AUD-05 CI gaps | n/a | New pipeline | **CLOSED** (6 green M3 Actions runs recorded: `47520514298`, `47520130660`, `47514961175`, `47515099510`, `47520816159`, `47524176592`) | `docs/m3-test-execution-and-coverage.md` §7 |
| SA-06 | Bundle size | Deferred | See AUD-08 | **CLOSED** | build output |

## 4. Residual open items (explicitly retained)

| Item | Why retained | Owner | Risk |
|---|---|---|---|
| `padel.Service.Checkout` complexity (CC 33) | Refactoring the most concurrency-critical path late in M3 is riskier than the smell. | Zohaib | R-16 (Low) |
| Check-in code space is only 4 digits | The ambiguity is now *detected* (no wrong check-ins), but attendants may have to enter the booking ID more often as volume grows. Widening to 6 characters needs a UI change. | Zohaib / Abdullah | R-14 (Low) |
| `TE-F2` intermittent FI-02 cancellation-test timeout | Seen only under a 6-process local stress run (3/240) and once in one full local run; green in every recorded CI run. A pool-handling change this late is riskier than the test flake. | Zohaib | R-12 (Low) |
| QR-08 live 5-user timed trial; Firefox/Safari check of QR-09/QR-11 | Needs participants and hardware; Chrome and automated UI tests pass. Results will be recorded in `QR-08-usability-checklist.md` without estimated figures. | All | R-10 (Low) |
| `main` branch protection not enabled | Repository setting (owner only). Merges have gone through PRs with green CI, but GitHub does not enforce it. | Arman (repo owner) | R-12 (Low) |
| AI Usage Log back-fill for M1/M2 | Owners must add their own earlier entries. | All | R-11 |

## 5. Final quality status (consistent with SQAP §4 and the submitted build)

- Backend: all 15 internal packages pass unit + integration tests under `-race` (772/772 cases, 75.5% core domain statement coverage); details in `docs/m3-test-execution-and-coverage.md` and `docs/evidence/m3/final-run-11a90e2-2026-12-05.txt`.
- Frontend: 19 files / 271 tests pass (86.14% statement coverage); measured with `@vitest/coverage-v8`.
- No open Critical, Major or Minor defects. Retained items are the accepted residual risks in §4.

## 6. Sign-off

| Role | Name | Signature / date |
|---|---|---|
| Lead auditor (SE431 M3 lead) | Arman Wali | Signed (Arman Wali) — 2026-12-06 |
| Auditee: Facilities, Membership, CI | Arman Wali | Signed (Arman Wali) — 2026-12-06 |
| Auditee: Auth, Wallet, Padel | Zohaib Malik | |
| Auditee: Content, Frontend | Abdullah Zia | |
