# Milestone 3 — Status and Remaining Work

Re-measured 2026-12-05 against `main` after the M3 evidence, risk, audit and SCM documents landed
(PRs #12–#14). Scope is Milestone 3 only.

## Measured baseline

| Check | Result |
|---|---|
| Backend build / `go vet` | pass |
| Backend unit + integration, `-race`, PostgreSQL | all packages pass; 73.4% total, 73.3% core business logic |
| Frontend build | pass; main chunk 328 kB |
| Frontend Vitest | 213 tests / 13 files pass; statements 79.5% |
| Defect found this session | `TestWalletService_ConcurrentReplayExhaustedBalance_ExplicitSync` panicked (`close of closed channel`) because the before-commit hook fires for the replaying second request too. Fixed with `sync.Once` (TE-DEF-05). |

## Already in the repo

Test execution and coverage report, GQM program, RTM v3, final risk register, refactoring report
(RF-01..03), final audit and CAPA closure, SCM and contribution plan, AI usage log, CI workflow,
updated README, failure-injection tests FI-01..FI-04.

## Still open

| ID | Item | Owner (per SCM plan) | Notes |
|---|---|---|---|
| M3-01 | Final IEEE 730 SQAP (`docs/m3-sqap.md`) does not exist yet; worth 25 SE431 marks | Arman, Abdullah, Zohaib by section | Abdullah: standards/practices/metrics (incl. GQM summary), reviews and audits, test section, problem reporting and CAPA |
| OPEN-01 | FR-05 cashier top-up has no endpoint or UI | Zohaib | **Closed (verified in CI run `47520130660`, commits `94b925b`–`0b39d5b`; awaiting peer review on PR #16):** added `00014_create_user_permissions.sql`, `RequirePermission(cashier)`, `POST /api/wallet/top-up/cash` + audit log, `POST /api/wallet/top-up/initiate`, `POST /api/wallet/webhook/jazzcash`, `Wallet.tsx` UI, `topup_test.go`, `topup_integration_test.go`, and `Wallet.test.tsx` |
| OPEN-02 | `membership` coverage 56.7% (below 60%) | Arman | **Closed:** added `backend/internal/membership/handler_test.go` (`TestHandler_GetPlan`, `TestHandler_UpdatePlan_ValidationAndAuth`, `TestHandler_SummaryPurchaseAndAdminList`), raising `membership` coverage from **56.7% → 69.9%** |
| M3-02 | CI evidence table (§7 of test execution report) has runs 1–2 only | whoever pushes | Add one row per M3 run, including the red-then-green runs |
| M3-03 | TE-DEF-05 not yet in defect log, risk register or AI log | Abdullah | Record the wallet test fix |
| M3-04 | Final PDFs for both courses, demo script, slides | all | Each member rehearses the modules listed in the SCM plan §5 |
