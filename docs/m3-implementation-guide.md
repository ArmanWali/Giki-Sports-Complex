# Milestone 3 — Step-by-Step Implementation & Verification Guide (Abdullah Zia)

**Repository:** `ArmanWali/Giki-Sports-Complex`  
**Contributor:** Abdullah Zia (`abdullahx404`, Reg. No. `2023050`)  
**Scope:** Remaining Milestone 3 work for **SE423 (Software Construction & Development)** and **SE431 (Software Quality Assurance)** under Abdullah's ownership (`content`, `frontend`, Test Execution & Measurement Lead, SQAP §5–8), leaving Arman Wali's and Zohaib Malik's completed work untouched.

---

## 1. Baseline Audit (What Was Already Done vs. What Remained)

Before starting, `main` was pulled at commit `e07cacb` (PR #16 merged).

### Already Completed
- **Arman Wali:** CI/CD pipeline (`.github/workflows/ci.yml`), `gofmt` gate (`SA-07`), `RF-01` facility handler refactor, `membership` basis-path tests (`AUD-12`), route-level `React.lazy` code splitting (`SA-06`), `.mailmap` (`AUD-10`), initial M3 test execution / GQM / RTM v3 / audit & SCM docs.
- **Zohaib Malik:** `RF-02` `database.RollbackUnlessCommitted` across 9 packages (`CAPA-04`), `HoldCleanerWorker` race fix (`TE-DEF-03`/`04`), ambiguous check-in code 409 fix (`AUD-02`), `FI-01`/`FI-02`/`FI-04` wallet concurrency & failure-injection tests, `RF-03` content error mapping refactor, `FR-05` cashier top-up & JazzCash endpoints + `Wallet.tsx` UI (PR #16).
- **Abdullah Zia (prior M3 commits):** `TE-DEF-05` wallet replay test `sync.Once` fix (`15f7eb2`), SQAP §5–8 (`1dc7dea`), `CON-T1`/`CON-T2` content image URL tests & trim fix (`ad630b9`–`4eec460`), `FE-T1` UI state tests (`d29166c`).

### Remaining under Abdullah Zia
1. **Step 1 — Implementation Guide:** Document this step-by-step plan (`docs/m3-implementation-guide.md`).
2. **Step 2 — Frontend Construction & Tests (SE423):**
   - `AnnouncementsSection.tsx` (76.6% stmt coverage) lacks error/retry/empty state tests matching `AchievementsSection.tsx` in `UiStates.test.tsx`.
   - `Navbar.tsx` (68.15% stmt coverage) lacks tests for mobile drawer toggle, navigation links, and logout flow.
   - Add tests following TDD discipline, verify `tsc -b`, `vite build`, and `vitest run --coverage` pass with zero regressions.
3. **Step 3 — SQA Evidence & Closure Updates (SE431):**
   - Update `docs/m3-test-execution-and-coverage.md` (§1, §4.2, §7) with the latest Vitest test count/coverage and all M3 GitHub Actions CI run IDs (`47514961175`, `47515099510`, `47520816159`, `47524176592`, plus new runs).
   - Update `docs/m3-sqap.md` (§7.2, §7.3, §7.5, §8.3) to reflect current frontend numbers, PR #16 merge, and `CAPA-M3-02` closure (≥ 3 green M3 CI runs verified).
   - Update `docs/m3-final-audit-and-capa.md` (`CAPA-M3-02` -> CLOSED) and `docs/m3-rtm-v3.md` (`FR-05` -> merged in `e07cacb`).
   - Append Abdullah's new entries to `docs/ai-usage-log.md`.
4. **Step 4 — Comprehensive SE423 Milestone 3 Report (`docs/SE423_Milestone_3_Report.md`):**
   - Full construction report mapped 1:1 to all 8 SE423 Milestone 3 rubric criteria.
5. **Step 5 — Comprehensive SE431 Milestone 3 Report (`docs/SE431_Milestone_3_Report.md`):**
   - Full SQA report mapped 1:1 to all 7 SE431 Milestone 3 rubric criteria (SQAP integration, test execution & coverage, GQM, risk register, audit & CAPA closure, RTM & SCM traceability, AI usage log, Q&A guide).
6. **Step 6 — Final Verification & CI Check:**
   - Pull/rebase cleanly, run frontend dev server, `tsc -b`, `vite build`, `vitest run --coverage`, push final updates, and verify green GitHub Actions CI run.

---

## 2. Git & Push Protocol
- Commit author: `abdullah zia <63127711+abdullahx404@users.noreply.github.com>`
- Every minor step is committed separately, pulled (`git pull --rebase`), and pushed to `main` so GitHub Actions CI validates every incremental change.

## 3. Final Verification Summary (2026-12-06)
- **Frontend typecheck & build:** `tsc -b` + `vite build` pass cleanly.
- **Frontend tests & coverage:** `vitest run --coverage` — **19/19 files, 267/267 tests pass** (**85.94%** statements, **80.08%** branches, **71.97%** functions). After PR #20: **271/271**, 86.14% / 80.72% / 72.29% (`frontend-final-81c3037-2026-12-06.txt`).
- **Resolved Findings:** `CON-F1` (`adce117`), `FE-F1` (`184fb14` → `adce117`), and GQM Q3 re-measurement (`319690b`).
