# Milestone 3 — Status and Remaining Work

Reconciled **2026-12-06** on `main` (`81c3037`, tag `v3.0-m3`) after PRs #15–#20 and M3 evidence additions (`QR-07`, `QR-09`/`QR-11`, `QR-15`, full IEEE 730 SQAP). Scope is Milestone 3 only.

## Measured baseline

| Check | Result |
|---|---|
| Backend build / `go vet` | pass (`15` internal packages including Module 7 `event`, 15 migrations `00001`–`00015`) |
| Backend unit + integration, `-race`, PostgreSQL | **772/772** (15 pkgs, 75.3% total / **75.5% core**; `final-run-11a90e2-2026-12-05.txt`, backend unchanged since); audit baseline was 696. Latest CI green: `47651606785`, `47671874199` |
| Frontend build | pass; `vite build` clean with lazy routes (`SA-06`) |
| Frontend Vitest | **271 tests / 19 files** pass, 86.14% statements (`frontend-final-81c3037-2026-12-06.txt`) |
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
| M3-04 | Final PDFs, README sync, audit sign-off, `v3.0-m3` tag | all | **Mostly closed:** PDFs in `docs/submission/`, README synced (DOC-F1, `81c3037`), tag on `81c3037`, Arman signed audit §6. **Still open:** Zohaib and Abdullah audit sign-off rows |
| M3-05 | Live `QR-08` 5-user timed trial; Firefox/Safari check for `QR-09`/`QR-11` | all | **Open**, retained in SQAP §8.4 and audit §4 (R-10). Record real times in `QR-08-usability-checklist.md` |
| M3-06 | `main` branch protection (SCM-F1) | Arman (repo owner) | **Open:** GitHub API reports `protected: false` (2026-12-06) |
| M3-07 | M1/M2 AI-usage-log back-fill (§9) | each member | **Open:** log has only M3 entries |
| M3-08 | `TE-F2` intermittent FI-02 timeout | Zohaib | **Retained open** (R-12), recorded in SQAP §8.4, audit §4, test report §1.1 |
