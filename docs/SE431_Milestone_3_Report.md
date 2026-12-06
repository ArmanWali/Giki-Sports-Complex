# SE431 — Software Quality Assurance: Milestone 3 Final Report

> **Superseded.** This is an earlier working draft. The submitted Milestone 3 report is `docs/submission/SE431_M3_Final_Report.md` (PDF alongside it), which carries the final figures: 772/772 backend tests, 271/271 frontend tests, 75.5% core backend coverage and 86.14% frontend statement coverage. Where this draft differs, the submission report and `docs/evidence/m3/` are authoritative.

**Project:** GIKI Sports Complex Web Application  
**Repository:** `https://github.com/ArmanWali/Giki-Sports-Complex`  
**Milestone:** Milestone 3 — Final SQAP, Test Execution, GQM, Risk Register & Audit (50% of project grade)  
**Team Roster & SQA Ownership:**
- **Arman Wali (2023129)** — SE431 M3 Lead; SQAP §1–4, §14, §16, §17; M3 audit & GQM baseline
- **Abdullah Zia (2023050, `abdullahx404`)** — Test Execution & Measurement Lead; SQAP §5–8 (Standards/Metrics, Reviews/Audits, Test, Problem Reporting & CAPA); Frontend UI/Navbar tests (`FE-T1`–`FE-T3`); M3 evidence reconciliation
- **Zohaib Malik (2023787)** — SQAP §9–13, §15; M3 Risk Register & Refactoring Report; Concurrency/Failure-Injection evidence

---

## 1. Final IEEE 730 SQAP Integration (Rubric: 25%)

The project's Software Quality Assurance Plan (`docs/m3-sqap.md`) follows **IEEE 730-1998** section numbering across all **17 sections (`§1`–`§17`)** and integrates directly with the live repository, CI pipeline, and M1–M3 quality artifacts rather than treating earlier milestones as disconnected text:

- **Standards Applied (SQAP §5.1):**
  - **IEEE 730:** Governs the SQAP structure and mandatory quality-assurance controls.
  - **IEEE 1012:** V&V plan (`docs/m2-vv-plan-rtm-and-risk.md`) distinguishing Verification (unit/integration/static checks) from Validation (end-to-end workflows, usability, compatibility) in `docs/m3-rtm-v3.md`.
  - **IEEE 1028:** Governs the M2 Fagan-style inspection (`docs/m2-fagan-inspection-report.md`, including external peer inspector) and the M3 internal product/process audit (`docs/m3-final-audit-and-capa.md`).
  - **ISO/IEC 25010 (SQuaRE):** Quality requirements `QR-01`–`QR-15` traced to concrete tests or manual procedures in `docs/m3-rtm-v3.md`.
- **Enforced Practices & Preventive Action `PA-M3-01` (SQAP §5.2):**
  - `gofmt -l`, `go vet -tags integration ./...`, `tsc -b`, `go test -tags integration -race` (Postgres 17), and `vitest run --coverage` are **blocking CI gates** on every push/PR.
  - **Closure Rule (`PA-M3-01`):** No CAPA or RTM item may be marked `CLOSED` or `PASSED` without (a) a commit SHA and (b) a named test verified by a second team member or a green CI run link.

---

## 2. Final Test Execution & Coverage Report (Rubric: 20%)

Full tool outputs are stored in `docs/evidence/m3/` and documented in `docs/m3-test-execution-and-coverage.md`.

### 2.1 Overall Execution Summary

| Suite | Command / Environment | Executed | Passed | Failed | Coverage |
|---|---|---|---|---|---|
| **Backend (Go 1.26, Postgres 17, `-race`)** | `go test -tags integration -race -count=1 -p 1 -covermode=atomic ./internal/...` | **696** audit baseline (293 funcs + 403 subtests across 14 pkgs) + PR #16–#18 additions (**15 packages** incl. `event`) | **All pass** | 0 | **73.3%** core audit baseline (`2539/3463` stmts); **73.4%** all internal; `membership` raised 56.7% → **69.9%** |
| **Frontend (Vitest 3.2.7 + `@vitest/coverage-v8`)** | `npx vitest run --coverage` | **236** (**16 test files**, expanded from 231/15 via PR #15 & PR #17) | **236** | 0 | **80.96%** stmts (231/15 snapshot), updated artifacts uploaded on PR #17/#18 CI |

### 2.2 Black-Box Test Execution (EP & BVA)

All 56 M2 black-box cases (`docs/m2-black-box-test-design.md`) plus 1 new M3 case (check-in code collision) were executed against the final build:
- **Authentication (`EP-AUTH-01`–`08`, `BVA-SESS-01`–`06`):** Executed via `TestUser_NormalizeEmail`, `TestService_Login_*`, `TestSession_ConstantsAndInvariants` (1799/1800/1801 s idle, 28799/28800/28801 s absolute) → **PASS**.
- **Padel (`EP-PADEL-01`–`08`, `BVA-PADEL-01`–`03`):** Executed via `TestSlot_EffectiveStatusAndHoldExpiration` (299/300/301 s), `TestPadelRepository_HoldSlot_ConcurrencyAndExclusivity`, `TestCheckout_HappyPath_Integration`, and new `TestVerifyTicket_DuplicateCode_RequiresBookingID_Integration` → **PASS**.
- **Memberships (`EP-GYM-01`–`06`, `BVA-GYM-01`–`06`):** Executed via `TestPurchase_*_Integration`, `TestHTTP_MembershipEndpoints_Integration` (`EP-GYM-02` unknown plan → 400 first executed at M3), `TestPassValidity_HalfOpenInterval_QR06` → **PASS**.
- **Wallet (`EP-WAL-01`–`08`, `BVA-WAL-01`–`05`):** `EP-WAL-01`–`06` & `BVA-WAL-01`–`05` pass via `TestPostTransaction_InputValidation` and `TestWalletService_*`. `EP-WAL-07/08` (cashier top-up RBAC, previously blocked as `OPEN-01`) are now **CLOSED & PASSING** via PR #16 (`TestTopUp_ValidationAndGatewayContracts`, `TestWalletTopUp_CashierAndJazzCash_Integration`, `Wallet.test.tsx`).
- **Content (`EP-CNT-01`–`06`):** `EP-CNT-02` (blank title) was corrected from M2 design to match FR-07 (draft save allowed, publish → 422) and passes via `TestHandler_CreateDraft_IncompleteAllowed` + `TestPostgresRepository_PublishDraft_IncompleteAndWhitespaceRejected`.

### 2.3 White-Box Test Execution (CFG, Cyclomatic Complexity, Basis Paths)

| Unit Under Test | Final `V(G)` | Basis Paths Executed | Function Stmt Coverage | Evidence / Notes |
|---|---|---|---|---|
| `membership.CalculateRenewalTermWithDuration` | 4 | 4 / 4 | **100%** | Path 1 (`duration <= 0`) was unexecuted in M2 (`AUD-12`); fixed by `TestCalculateRenewalTermWithDuration_BasisPaths` |
| `wallet.Service.PostTransactionWithResult` | 14 | 13 / 14 | **96.8%** (up from 93.5%) | `FI-04` (`TestWalletService_DatabaseUnavailable_FailsCleanly_M3`) exercises pre-flight query outage path |
| `padel.HoldCleanerWorker.loop` | 6 | 6 / 6 | **100%** (up from 92.3%) | `FI-03` (`TestHoldCleanerWorker_SurvivesSweepFailures_InjectedFailure`) exercises sweep-failure `[WARN]` branch |
| `padel.resolveUniqueBookingByCode` (New M3) | 7 | 3 / 4 behavioral | **81.2%** | Covers 0, 1, and ≥2 matches (`ErrAmbiguousCheckInCode` 409) |
| `database.RollbackUnlessCommitted` (New M3) | 3 | 3 / 3 | **100%** | `TestRollbackUnlessCommitted` (committed, clean, error-logged, cancelled ctx) |

### 2.4 Defects Discovered & Resolved During M3 Execution

| ID | Severity | Discovery Activity | Root Cause & Corrective Action | Verification |
|---|---|---|---|---|
| `TE-DEF-01` | Minor | First M3 integration run | CI lacked migrated dev DB → CI now runs `go run ./cmd/migrate up` | PASS |
| `TE-DEF-02` | Minor | First M3 integration run | Hard-coded seed counts (8/50) stale vs 11/77 → derived from `CampusFacilityFixtures()` | PASS |
| `TE-DEF-03` | **Major** | First `-race` run | `HoldCleanerWorker.Start` replaced channels without `stopMu` → serialized Start/Stop + channel copy | PASS `-race -count=5` |
| `TE-DEF-04` | Minor | First `-race` run | Unsynchronized `mockRepository` map in test double → added mutex | PASS |
| `TE-DEF-05` | Minor | Clean-env full suite | `req1Entered` channel closed twice in replay test → `sync.Once` (`15f7eb2`) | PASS `-race -count=3` |

---

## 3. GQM Measurement Program (Rubric: 15%)

Full data and collection commands are in `docs/m3-gqm-measurement-program.md`.

- **Goal G1:** Analyze the backend verification process to evaluate and improve its ability to detect concurrency and data-integrity defects before release from the viewpoint of the SQA team.
- **Q1 (Core logic exercised by CI):**
  - `M1.1` Core statement coverage seen by CI: **41.4% (M2)** → **73.3% (M3)** (+31.9 pp, driven by enabling `integration` tests in CI).
  - `M1.2` Weakest core package: `user` 6.9% (M2) → `facility` / `wallet` **67.2% (M3)** (`membership` raised 56.7% → **69.9%** via `handler_test.go`).
  - `M1.3` Share of backend tests run by CI: **60.1% (167/278)** → **100% (all 15 `internal/*` packages including `event`)**.
  - `M1.4` Frontend tests run by CI: **0** → **236/236 (16 files)**.
- **Q2 (Defect-finding effectiveness):**
  - `M2.2` Major+ defects found after an M2 "CLOSED/PASS" claim: **3** (`TE-DEF-03`, `AUD-02`, `AUD-05`).
  - `M2.3` Mutation score (`MUT-01` lock ordering disabled): **1/1 killed** (`SQLSTATE 40P01`).
  - `M2.4` CAPA record accuracy: **1/5 (20%)** at M2 → **5/5 (100%)** re-verified at M3.
- **Q3 (TDD discipline & pipeline stability):**
  - `M3.1` TDD-tagged commits: 12/31 (38.7%) at M2 → explicit `[RED]`/`[GREEN]`/`[REFACTOR]` trails maintained across M3 PRs.
  - `M3.2` Defect fixes preceded by failing test: **2/2** with saved RED logs (`TE-DEF-03`, `AUD-02`).

---

## 4. Final Risk Register (Rubric: 15%)

Maintained continuously from M1 (12 risks) → M2 → M3 (17 risks) in `docs/m3-final-risk-register.md`:
- **Honest M3 Re-scoring:** M2 marked all 12 risks Low. M3 audit re-scored **R-07** (late batch integration: 27/31 M2 commits in 2 days) up to Medium (`2×2=4`) and **R-12** (CI/env drift) as **Realised (`AUD-05`) → Closed** after rebuilding CI.
- **New M3 Risks Identified & Mitigated:**
  - **R-13** (QA records diverging from code, `2×3=6` → `1×2=2` via `PA-M3-01`),
  - **R-14** (4-digit check-in collision, `3×3=9` → `1×2=2` via 409 disambiguation),
  - **R-15** (worker Start/Stop race, `2×3=6` → `1×2=2` via `TE-DEF-03` fix),
  - **R-16** (`padel.Service.Checkout` CC 33, `2×2=4`, accepted residual risk protected by 50-contender & rollback tests),
  - **R-17** (uneven M2 commit distribution `15/9/7`, `3×2=6`, mitigated by per-member M3 PRs & `.mailmap`).
- **Final Risk Trend (M3):** 1 High (R-17, tracked through final M3 commits), 3 Medium (R-07, R-11, R-16), 13 Low (mitigated/closed).

---

## 5. Final Audit & CAPA Closure (Rubric: 10%)

The M3 internal product/process audit (`docs/m3-final-audit-and-capa.md`, 2026-12-03) verified every M1/M2 claim against actual code, tests, and CI outputs:
- **12 Audit Findings (`AUD-01`–`AUD-12`):** Uncovered 2 Major hidden code/process defects (`AUD-02` arbitrary check-in on 4-digit collision; `AUD-05` CI skipping integration + frontend tests) and 4 record inaccuracies (`AUD-01`, `AUD-03`, `AUD-04`, `AUD-12`). All 12 are **CLOSED** with commit SHAs and logs.
- **CAPA Closure Status:** `CAPA-01`–`05`, `CAPA-M3-01` (`TE-DEF-03`), `CAPA-M3-02` (CI gaps — closed after 6+ green M3 Actions runs), and `SA-06` (bundle size 509 kB → 328.95 kB) are all **CLOSED**.
- **Explicitly Retained Items:** `padel.Service.Checkout` CC 33 (`R-16`), 4-digit check-in code space (`R-14`), and M1/M2 AI-log back-fill (`R-11`).

---

## 6. Final RTM, SCM & Defect Traceability (Rubric: 5%)

- **RTM v3 (`docs/m3-rtm-v3.md`):** Tracks **24 requirements** (9 FR + 15 QR):
  - **20 Verified (auto)** (including `FR-05` closed by PR #16 `e07cacb`, `FR-08` closed by PR #17 `397de9b`, `QR-07` load benchmark `QR-07-load-benchmark.txt`, and `QR-15` 591 ms backup-restore DR drill `QR-15-backup-restore-drill.txt`),
  - **3 Browser auto + manual follow-up** (`QR-09` & `QR-11` headless Chrome verified in `QR-09-QR-11-browser-and-keyboard-check.txt` / Firefox-Safari pending; `QR-08` script ready `[PENDING LIVE WALKTHROUGH]`),
  - **1 Not met with disposition** (`QR-14` CC ≤ 10 criterion revised in SQAP; 52/361 functions > 10 tracked via `R-16`).
- **SCM & Contribution Traceability:**
  - `.mailmap` (`AUD-10`) unifies `Arman Wali`, `Zohaib Malik` (merging `zohaibkhan745`/`zohiabkhan745`), and `Abdullah Zia` (`abdullahx404`).
  - Merge-commit history preserves `[RED]`/`[GREEN]`/`[REFACTOR]` sequences across PRs #9–#19 and incremental M3 commits.

---

## 7. AI Usage Log & Academic Integrity (§9)

Recorded continuously in `docs/ai-usage-log.md` (`M3-01` through `M3-19`), documenting tool/model, purpose, prompt summary, adopted material, team modifications, and independent verification evidence for every significant AI-assisted contribution.

---

## 8. Final Presentation & Individual Q&A Guide (Rubric: 10%)

- **Abdullah Zia (Test Execution & Measurement Lead; SQAP §5–8; `content` & Frontend):**
  - Explains GQM (`G1` → `Q1`–`Q3` → `M1.1`–`M3.4`) and why enabling integration tests in CI raised observed coverage from 41.4% to 73.3%.
  - Explains `PA-M3-01` and why M2 CAPAs had to be re-audited against actual code.
  - Defends black-box EP/BVA execution (`EP-CNT-02` correction, `FE-T1`–`FE-T3` frontend state/Navbar tests raising coverage to 80.96%) and `RTM v3` deltas.
- **Arman Wali (SE431 M3 Lead; SQAP §1–4, §14, §16–17):**
  - Defends IEEE 730 SQAP structure, M3 audit methodology, CI pipeline gates, and `membership` basis-path closure (`AUD-12`).
- **Zohaib Malik (SE423 M3 Lead; SQAP §9–13, §15):**
  - Defends risk register re-scoring (`R-07`, `R-12`, `R-13`–`R-17`), `MUT-01` mutation kill, `TE-DEF-03` race fix, and `AUD-02` check-in disambiguation.
