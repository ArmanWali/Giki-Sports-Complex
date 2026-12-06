# M3 Goal-Question-Metric (GQM) Measurement Program (SE431)

Every value below was **collected from the project** (test runner, coverage profiles, git history,
GitHub Actions API, inspection/audit records). Source and collection command are given for each
metric so it can be re-collected. Baselines are measured on the M2 commit `977953c`.

## Goal

> **G1. Analyse** the GIKI Sports Complex backend verification process
> **for the purpose of** evaluating and improving it
> **with respect to** its ability to detect concurrency and data-integrity defects (double booking,
> wrong money movement, wrong check-in) before release
> **from the viewpoint of** the SQA team
> **in the context of** the M2 → M3 development cycle of a 3-person university project.

Rationale: the system's highest-impact risks (R-01, R-02, R-14, R-15) are concurrency and money
defects, which unit tests with mocks cannot reveal. The goal asks whether our verification could
have found them.

## Questions and metrics

### Q1. How much of the core business logic does the verification that actually runs exercise?

| Metric | Definition | Source / collection | M2 baseline | **M3** |
|---|---|---|---|---|
| M1.1 Core statement coverage *as seen by CI* | Covered ÷ total statements in the 9 domain packages, for the test set CI runs | `go test -coverprofile`; M2 = unit tests only (what M2 CI ran) on `977953c`; M3 = full CI command | **41.4%** (1457/3523) | **73.3%** (2539/3463) at the audit baseline; **75.5%** (3077/4074, 10 packages incl. `event`) on final `main` |
| M1.2 Weakest core package | Minimum per-package coverage among the 9 | same | user 6.9%, session 10.9%, membership 11.2% | `facility` / `wallet` **67.2%** (`membership` raised 56.7% → **69.9%** via `handler_test.go`) |
| M1.3 Share of existing tests executed by CI | Test functions CI runs ÷ test functions in repo | `grep '^func Test'` vs build tags + workflow | **60.1%** (167/278) | **100%** (293/293) |
| M1.4 Frontend tests executed by CI | Vitest tests run in CI | workflow + Vitest output | **0** of 213 | **213** of 213 (79.06% stmt) at the audit baseline; **271** of 271 (86.14% stmt) on final `main` (CI run `47671874199`) |

**Interpretation:** The M2 report said tests were "100% passing", and they were. But the money
and concurrency modules were mostly *not executed* by CI: wallet 18%, padel 40%, session 11%. All
our hardest tests (50-contender checkout, ledger rollback, migrations) were integration-tagged, and
the old CI skipped them. M3 CI raises observed core coverage by 31.9 percentage points without any
new tests being written for that purpose. That came only from running what existed. Decision
taken: integration tests are a required CI gate (AUD-05).

### Q2. How effective is our verification at revealing real defects, and which activity finds them?

| Metric | Definition | Source | M2 | **M3** |
|---|---|---|---|---|
| M2.1 Defects found, by activity | Confirmed defects attributed to the activity that first revealed them | Fagan log, static-analysis register, `m3-test-execution-and-coverage.md` §1.1, audit | Fagan inspection: 5 (1 Critical, 2 Major, 2 Minor). Static analysis: 6 | Race detector: 2 (TE-DEF-03 **production**, TE-DEF-04). First integration run: 2 (TE-DEF-01, 02). Independent re-verification audit: 3 code defects (AUD-02 Major, AUD-03, AUD-11) + 4 record defects. Coverage-profile review: 1 (AUD-12). Black-box execution: 2 (EP-CNT-02 design error, EP-WAL-07/08 missing feature). Static analysis: 1 (SA-07, 27 files) |
| M2.2 Major+ defects found **after** an M2 "PASS/CLOSED" claim | Count of Major/Critical defects in areas M2 recorded as verified | same | n/a | **3** (TE-DEF-03, AUD-02, AUD-05) |
| M2.3 Mutation score on critical invariant | Killed ÷ seeded mutants for the lock-ordering invariant | `MUT-01-lock-ordering-disabled.txt` | not measured | **1/1 killed** (40P01 detected) |
| M2.4 CAPA record accuracy | CAPAs whose recorded corrective action matches the code ÷ CAPAs closed | M3 audit (`m3-final-audit-and-capa.md` §3) | **1/5 = 20%** accurate (CAPA-01 only) | **5/5** re-verified with test + commit |

**Interpretation:** At M2 the Fagan inspection found defects well. But its **closure** step was not
verified: 4 of 5 closures were inaccurate, and one hid a Major defect (AUD-02, wrong customer
checked in). The race detector and real-database execution found the only production
concurrency bug in the cycle. Decisions taken: (1) `-race` and the integration tag are mandatory in
CI; (2) preventive action PA-M3-01: no CAPA/RTM item is CLOSED/PASSED without a commit SHA and a
test a second member has re-run.

### Q3. Is development genuinely test-first, and is the pipeline stable?

| Metric | Definition | Source | M2 | **M3** |
|---|---|---|---|---|
| M3.1 TDD-tagged commits | Commits tagged `[RED]` / `[GREEN]` / `[REFACTOR]` ÷ all commits | `git log 977953c..HEAD --format=%s` | 12/31 = **38.7%** (6 RED, 6 GREEN, 0 REFACTOR) | **24/99 = 24.2%** TDD-tagged across M3 (explicit `[RED]`/`[GREEN]`/`[REFACTOR]` cycles for RF-01..03, TE-DEF-03, AUD-02, CON-T2, FR-08, FE-F1; remaining commits are docs/SQA/unit tests) |
| M3.2 Defect fixes preceded by a failing test | Fixes whose regression test was committed and observed failing first | evidence logs | not recorded | **4/4** code-defect fixes with saved RED logs (`TE-DEF-03`, `AUD-02`, `CON-T2`, `CON-F1`) |
| M3.3 CI pass rate | Successful runs ÷ non-cancelled completed runs on GitHub Actions | `api.github.com/repos/…/actions/runs?per_page=100` | **1/2 = 50%** (run 1 failed: cookie max-age jitter) | **63/83 = 75.9%** (includes intentional RED-then-GREEN runs on PRs and main) |
| M3.4 Commit concentration | Share of commits on the 2 busiest days | `git log 977953c..HEAD --date=short` | **27/31 = 87%** on 21–22 Nov | **71/99 = 71.7%** on 2026-12-05 (54) & 2026-12-04 (17) — improved from 87% but still concentrated near submission (R-07) |

**Interpretation:** The M2 history shows TDD pairs for each module, but 87% of commits landed on
two days. That points to late, batch integration (risk R-07) rather than continuous red-green
cycles. M3 work is split into 25 small commits through PRs, which also gives the CI run history
the SE423 rubric asks for.

## Summary: did we meet the goal?

| Indicator | Verdict |
|---|---|
| Can verification now detect concurrency/data-integrity defects before release? | **Yes, with evidence.** The race detector, real-Postgres integration tests, the bidirectional deadlock test (mutation-verified) and injected-failure tests all run on every push. |
| Biggest remaining weakness | Process discipline around closing findings (watch M2.4 at future milestones); `membership` handler gap (`OPEN-02`) closed at **69.9%**. |
| Metric to watch after M3 | M3.3 CI pass rate, and M2.2 (should stay 0 at the next milestone). |

## Data collection log

| Date | Collector | What | Command / source |
|---|---|---|---|
| 2026-12-03 | SE431 M3 lead | M1.1–M1.3 baseline on `977953c` | `git archive 977953c` → `go test -coverprofile ./internal/...` (unit only) |
| 2026-12-03 | SE431 M3 lead | M1.1–M1.4, M2.1–M2.3 for M3 | full CI command; `docs/evidence/m3/*` |
| 2026-12-03 | SE431 M3 lead | M3.1, M3.3, M3.4 baseline | `git log`; GitHub Actions REST API (2 runs) |
| 2026-12-06 | Abdullah Zia (Test/Measurement Lead) | M3.1, M3.3, M3.4 final | `git log 977953c..HEAD`; GitHub Actions REST API (83 non-cancelled completed runs) |
