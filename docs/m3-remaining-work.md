# Milestone 3 — Status and Remaining Work

Baseline measured on 2026-12-05 from a fresh clone of `main` (commit `4ac6737`).
Scope is Milestone 3 only (SE423 Week 13, SE431 Week 13). Items from M1/M2 are out of scope.

## Measured baseline

| Check | Result |
|---|---|
| Backend build (`go build ./...`) | passes |
| Backend unit tests only | passes, 40.4% statement coverage |
| Backend unit + integration, `-race`, PostgreSQL | 73.4% total after fix below; every package green |
| Frontend `npm run build` | passes, main chunk 328 kB |
| Frontend Vitest | 213 tests / 13 files pass; statements 79.5%, branches 80.3%, functions 58.1% |
| Defect found | `TestWalletService_ConcurrentReplayExhaustedBalance_ExplicitSync` panicked (`close of closed channel`): the before-commit hook also fires for the replaying second request. Fixed with `sync.Once` (TE-DEF-05). |

Per-package backend coverage (integration + race): auth 87.6, authentication 90.5, user 87.5, seed 84.5, session 80.6, content 78.9, padel 76.4, database 69.0, config 69.4, facility 67.2, wallet 67.5, devwallet 67.1, membership 56.7.

## SE423 M3 rubric — status

| # | Criterion (weight) | Status | Remaining |
|---|---|---|---|
| 1 | Final completeness (20) | Mostly there | Confirm all 4+ modules work end-to-end on a clean setup; run the demo script once and record it. |
| 2 | TDD suite and coverage (15) | Evidence exists (RED/GREEN/REFACTOR commits, coverage in CI) | Write a coverage report from real tool output; raise `membership` (56.7%) above 60%. |
| 3 | Refactoring (15) | Three refactors committed: RF-01 facility request helpers, RF-02 rollback helper, RF-03 content error mapping | Write before/after evidence document (code excerpts, tests still green). |
| 4 | Concurrency robustness (10) | Failure-injection tests FI-01..FI-04, worker Start/Stop race fix | Document the scenarios and results; keep the TE-DEF-05 fix. |
| 5 | CI pipeline (10) | Workflow with Postgres, race, gofmt, vet, coverage artifacts | Collect links to several genuine runs (green and one red-then-fixed). |
| 6 | Architecture / SOLID / patterns (10) | Strategy (facility policy), Adapter (JazzCash), Unit of Work present | Short integrity note listing deviations since M1 and why. |
| 7 | Final documentation (10) | README is outdated (describes JSON store, port 8080, no PostgreSQL, no auth/wallet) | Rewrite README to match the real stack, ports, env, migrations, dev-account CLI. |
| 8 | Live demo and Q&A (10) | Not started | Demo script; each member prepares their owned module. |

## SE431 M3 rubric — status

| # | Criterion (weight) | Status | Remaining |
|---|---|---|---|
| 1 | Final IEEE 730 SQAP (25) | No SQAP file in the repo | Write the full SQAP tied to the real repo, tests, risks and SCM. |
| 2 | Test execution and coverage report (20) | Black-box and white-box designs exist from M2 | Execute them, record actual results, failures, CAPA, RTM IDs. |
| 3 | GQM program (15) | Nothing in the repo | One goal, 2–3 questions, metrics from real data (coverage, defects, complexity, CI pass rate). |
| 4 | Final risk register (15) | M2 register exists | Update M1→M3 history, residual risk, mitigation effectiveness. |
| 5 | Final audit and CAPA closure (10) | CAPA-03/04/05 fixed in code | Closure table for every CAPA, static-analysis and test finding. |
| 6 | Final RTM, SCM, defect traceability (5) | RTM v2 exists | RTM v3 with verification status; SCM evidence (branches, PRs, gates). |
| 7 | Presentation and Q&A (10) | Not started | Slides plus per-member talking points. |

Cross-cutting: the guidelines require an **AI Usage Log** with every milestone; no log file exists in the repo yet.

## Order of work (one commit per step)

1. `fix(test)`: TE-DEF-05 double-close panic — done locally.
2. `docs`: this file.
3. `test(membership)`: lift coverage over 60% (RED→GREEN).
4. `docs`: rewrite README to match the real stack.
5. `docs`: AI Usage Log.
6. `docs`: refactoring before/after evidence (RF-01..03).
7. `docs`: concurrency and failure-injection evidence.
8. `docs`: M3 test execution and coverage report.
9. `docs`: GQM program.
10. `docs`: final risk register, CAPA closure, RTM v3.
11. `docs`: final IEEE 730 SQAP.
12. Final PDFs, demo script, presentation.
