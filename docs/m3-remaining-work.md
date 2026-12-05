# Milestone 3 — Status and Remaining Work

Reconciled **2026-12-05** on `main` after PRs #15–#18 and M3 evidence additions (`QR-07`, `QR-09`/`QR-11`, `QR-15`, full IEEE 730 SQAP). Scope is Milestone 3 only.

## Measured baseline

| Check | Result |
|---|---|
| Backend build / `go vet` | pass (`15` internal packages including Module 7 `event`, 15 migrations `00001`–`00015`) |
| Backend unit + integration, `-race`, PostgreSQL | M3 audit baseline: 696 cases (14 pkgs, 73.4% total / 73.3% core); subsequent PRs #16–#18 green in CI (`47524176592`, `47534935744`, `47535826800`) |
| Frontend build | pass; `vite build` clean with lazy routes (`SA-06`) |
| Frontend Vitest | **236 tests / 16 files** pass (expanded from 231/15 via Padel PR #15 & `Events.test.tsx` PR #17) |
| Defect fixed in M3 cleanup | `TestWalletService_ConcurrentReplayExhaustedBalance_ExplicitSync` double-close panic (`TE-DEF-05`) fixed with `sync.Once` |

## Already in the repo

Full IEEE 730 SQAP (`docs/m3-sqap.md` §1–§17), Module 7 `event` & blockouts (`FR-08`/`R-08`), Cashier + JazzCash (`OPEN-01`/`FR-05`), `membership` coverage (`OPEN-02`: 69.9%), Test execution & coverage report, GQM program, RTM v3, final risk register, refactoring report (`RF-01`..`03`), final audit and CAPA closure, SCM and contribution plan, AI usage log, CI workflow, failure-injection tests `FI-01`..`05`, and `QR-07`/`QR-09`/`QR-11`/`QR-15` evidence logs in `docs/evidence/m3/`.

## Status tracker

| ID | Item | Owner (per SCM plan) | Notes |
|---|---|---|---|
| M3-01 | Final IEEE 730 SQAP (`docs/m3-sqap.md`); worth 25 SE431 marks | Arman, Abdullah, Zohaib | **Closed:** All §1–§17 completed cleanly and reconciled against `main` (`>= c2813bb`), `QR-07`/`QR-09`/`QR-11`/`QR-15` evidence, and joint guidelines §9 |
| OPEN-01 | FR-05 cashier top-up endpoint & UI | Zohaib | **Closed (merged in PR #16 `e07cacb`, CI run `47524176592`)** |
| OPEN-02 | `membership` coverage 56.7% (below 60%) | Arman / Zohaib | **Closed (merged in PR #18 `c2813bb`, CI run `47535826800`):** `handler_test.go` raised `membership` to **69.9%** |
| M3-02 | CI evidence table (§7 of test execution report) | whoever pushes | **Closed:** Updated in `docs/m3-test-execution-and-coverage.md` §7 with M3 CI runs including red->green trails and PRs #15–#18 |
| M3-03 | `TE-DEF-05` in defect log, risk register, and AI log | Abdullah | **Closed:** Recorded in `docs/m3-sqap.md` §8.2, `docs/m3-test-execution-and-coverage.md` §1.1, and `docs/ai-usage-log.md` (`M3-12`) |
| M3-04 | Final PDFs/LaTeX exports, live `QR-08` 5-user trial, Safari/Firefox spot check, M3 audit §6 sign-off, `README.md` sync, and final `v3.0-m3` git tag | all | Active final submission wrap-up (`docs/evidence/m3/QR-08-usability-checklist.md` prepared cleanly without fabricated numbers) |
