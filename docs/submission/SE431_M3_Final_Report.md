---
title: "SE431 Software Quality Assurance — Milestone 3 Final Report"
subtitle: "GIKI Sports Complex Management System"
---

::: {.cover-meta}

| | |
|---|---|
| **Course** | SE431 Software Quality Assurance (joint project with SE423) |
| **Milestone** | M3 (Week 13): final SQAP, test execution, GQM, risk register, audit |
| **Team** | Arman Wali (2023129), Zohaib Malik (2023787), Abdullah Zia (2023050) |
| **Repository** | https://github.com/ArmanWali/Giki-Sports-Complex |
| **Baseline measured** | 2026-12-05, `main` at commit `11a90e2` |
| **Prepared by** | Abdullah Zia, test execution and measurement lead |

:::

# 1. Executive summary

This report brings the Milestone 3 quality work into one document. It states what was done, what the
evidence shows, what is still open, and where our own earlier records were wrong. Every figure comes from
tool output; the commands are listed in Appendix B and the raw output is stored in `docs/evidence/m3/`.

| Question | Answer at M3 |
|---|---|
| Does the final build pass its automated tests? | Yes. Backend: **772** tests (315 test functions and 457 subtests) in **15** packages, race detector on, PostgreSQL integration included. Frontend: **271** tests in 19 files. |
| How much core logic do the tests cover? | Backend core business logic (10 domain packages): **75.5%** (3077 of 4074 statements); requirement is 60%. All backend packages together: 75.3%. Frontend statements: 86.14%. |
| Is every requirement verified? | 24 requirements (9 FR, 15 QR): 20 verified automatically, 3 verified in a browser or manually with a follow-up still pending (QR-08, QR-09, QR-11), 1 not met as originally worded (QR-14, revised with justification). |
| Are all inspection and audit findings closed? | Yes, every CAPA is closed with verification. Three items are retained on purpose, each with an owner and a risk ID. |
| What did M3 teach us? | Records can be wrong while tests pass. The M3 audit found that 4 of 5 M2 CAPA closures did not match the code and that CI had never run the integration suites. The preventive rule **PA-M3-01** now ties every closure to a commit and a re-run test. |
| What is still not matched by evidence? | Branch protection on `main` is documented but not enabled on GitHub (finding SCM-F1, §14). The `v3.0-m3` tag now exists. |

Three Major defects were found *after* M2 had marked the area verified: the hold-cleaner race (TE-DEF-03), the
check-in ambiguity (AUD-02) and the missing integration tests in CI (AUD-05). They came from running the full suite with
the race detector, from independently re-checking M2 claims, and from reading the CI workflow. §10 lists every defect.

# 2. Scope and context

The system is a modular monolith: a Go (Fiber) REST API over PostgreSQL 17 with 15 goose migrations, and a
React 19 + TypeScript + Tailwind v4 frontend. Seven domain modules are in scope: authentication and RBAC,
facilities and schedules, padel booking, wallet ledger (including cashier top-up and JazzCash), gym
memberships, announcements and achievements (content), and event reservations with facility blockouts. The
highest-impact risks sit in the concurrency and money paths (double booking, partial checkout, wrong
check-in, refunds), so the measurement goal in §12 targets the ability to detect those defects.

| SE431 rubric criterion (M3) | Weight | Where answered | Primary artefact |
|---|---|---|---|
| Final IEEE 730 SQAP | 25 | §5, §17 | `docs/m3-sqap.md` |
| Final test execution and coverage | 20 | §8, §9 | `docs/m3-test-execution-and-coverage.md` |
| GQM measurement program | 15 | §12 | `docs/m3-gqm-measurement-program.md` |
| Final risk register | 15 | §13 | `docs/m3-final-risk-register.md` |
| Final audit and CAPA closure | 10 | §6, §11 | `docs/m3-final-audit-and-capa.md` |
| Final RTM, SCM and defect traceability | 5 | §4, §14 | `docs/m3-rtm-v3.md`, `docs/m3-scm-and-contribution-plan.md` |
| Final presentation and individual Q&A | 10 | §16 | owner defence topics |

# 3. SQA organisation and roles

| Role | M2 | M3 |
|---|---|---|
| SE423 lead / integrator | Arman Wali | Zohaib Malik |
| SE431 lead (final SQAP, final audit) | Abdullah Zia | Arman Wali |
| Test execution and measurement lead | Abdullah Zia | Abdullah Zia |

Module ownership: Arman — facilities, memberships, migrations, CI. Zohaib — authentication, padel booking,
hold-cleaner worker, wallet ledger, events. Abdullah — announcements and achievements, React frontend.
Across M1 to M3 every member has led at least one SQA deliverable, as the guidelines require.

SQAP authorship (IEEE 730 order): §1–4, 14, 16, 17 Arman; §5–8 Abdullah; §9–13, 15 Zohaib. All 17 sections are
now written in `docs/m3-sqap.md`.

# 4. Quality requirements and the final RTM

Quality characteristics follow ISO/IEC 25010. `docs/m3-rtm-v3.md` is authoritative; this is the summary.

| Characteristic | Requirement | Final status |
|---|---|---|
| Reliability | QR-01 at most one booking among 50 simultaneous contenders | Verified (auto) |
| Security | QR-02 unauthorized roles get 403; QR-13 Argon2id and 30 min idle / 8 h absolute sessions | Verified (auto) |
| Functional suitability | QR-03 ledger balance equals credits minus debits, no partial charge; QR-05 timetable and eligibility rules; QR-06 pass valid on [T, T+30d) | Verified (auto) |
| Reliability | QR-04 replays give one charge and one booking; QR-15 migrations apply, revert and restore cleanly | Verified (auto), backup and restore drill in `QR-15-backup-restore-drill.txt` |
| Performance | QR-07 p95 ≤ 2 s reads, ≤ 3 s checkout | Verified (auto, local load harness): 2,000 requests across 100 goroutines; read p95 142.3 ms, hold p95 89.5 ms, checkout p95 291.8 ms; 0 unexpected 5xx; ledger net sum 0 |
| Usability | QR-08 first booking within 3 minutes | Pending a timed live walkthrough by someone other than the author |
| Usability / Compatibility | QR-09 no keyboard traps; QR-11 usable at 390 px and 1366 px | Chrome verified; Firefox and Safari follow-up pending |
| Maintainability | QR-10 regression suite passes on all core packages | Verified (auto) |
| Maintainability | QR-14 `go vet` and `tsc` clean and cyclomatic complexity ≤ 10 | Not met as worded: 52 of 361 functions exceed 10. Criterion revised to "no new function above 15 without justification; existing hotspots tracked as R-16". |
| Compatibility | QR-12 JazzCash callback verification | Verified (auto) against the mock gateway; live sandbox not exercised |

Functional requirements FR-01 to FR-09 are all verified automatically. FR-05 (wallet, cashier top-up, JazzCash)
was partial at M3 start because no HTTP cashier top-up existed; it was implemented test-first (RED `976a1b0`,
GREEN `0b39d5b`) and closed in PR #16. FR-08 (event reservations and blockouts) was added as a seventh module
and closed in PR #17.

RTM corrections from v2 to v3: three rows pointed at test files that do not exist and were repointed to real
tests; two PASSED claims without evidence (QR-07, QR-14) were audited and re-evidenced or re-dispositioned; FR-08's
owner was corrected.

# 5. Standards and process

| Standard | Use on this project |
|---|---|
| IEEE 730 | Structure of the SQAP |
| IEEE 1012 | V&V plan from M2; verification and validation tracked separately |
| IEEE 1028 | Fagan-style inspection (M2) and the internal audit (M3) |
| ISO/IEC 25010 | Quality requirements QR-01 to QR-15 |
| ISO/IEC 12207, 29110, CMMI | Awareness for a three-person project (M1); not claimed |

Practices enforced by tooling rather than intention:

| Practice | Enforcement |
|---|---|
| Go formatting | `gofmt -l` is a blocking CI step |
| Static checks | `go vet -tags integration ./...`; TypeScript check inside `npm run build` |
| Test-first commits | Messages end in `[RED]`, `[GREEN]` or `[REFACTOR]`; merge commits, no squash |
| Concurrency | `-race` and the `integration` build tag are mandatory in CI |
| Closure rule PA-M3-01 | A CAPA or RTM row is CLOSED or PASSED only with a commit SHA and a named test that a second member re-ran, or a CI run link |

# 6. Reviews, inspection and audit

## 6.1 Fagan-style inspection (M2)

Target: padel checkout, unit-of-work and wallet row-locking code (318 executable lines). Roles: moderator Arman
Wali, author Zohaib Malik, reader Abdullah Zia, and an external inspector from the paired team. Preparation 2 h
per inspector, meeting 90 min, inspection rate 212 lines per hour (guideline 250). Five defects were logged:
1 Critical (idempotency window), 2 Major (hold-expiry boundary, check-in codes), 2 Minor (swallowed rollback
errors, factory documentation).

## 6.2 M3 internal audit (2026-12-03)

Method: every quality claim recorded at M1 and M2 was checked against repository evidence instead of the M2
report. The full suite was also run for the first time with the integration tag against a real PostgreSQL and
with the race detector.

| Finding | What the audit found | Severity | Outcome |
|---|---|---|---|
| AUD-01 | CAPA-02 text described normalization code that does not exist (behaviour was correct) | Minor | Record corrected |
| AUD-02 | Code-only check-in with a shared 4-digit code silently checked in an arbitrary booking | **Major** | RED test, fix, HTTP 409 on ambiguity, closed |
| AUD-03 | 20 swallowed rollback calls although CAPA-04 said fixed | Minor | Shared `RollbackUnlessCommitted` helper |
| AUD-04 | 3 RTM rows cited non-existent test files | Minor | RTM v3 |
| AUD-05 | CI ran no integration tests, no race detector, no frontend tests | **Major** (process) | CI rebuilt |
| AUD-06 | Integration suites had never run cleanly | Minor | Closed |
| AUD-07 | Race detector found a production race in the hold-cleaner worker | **Major** | Fixed test-first |
| AUD-08 | Frontend bundle 509 kB over the 500 kB budget | Low | Route code splitting |
| AUD-09 | 27 files failed gofmt | Low | Formatted, gate added |
| AUD-10 | One member committed under two identities | Low | `.mailmap` |
| AUD-11 | Factory documentation lacked the shared-transaction contract | Minor | Documented |
| AUD-12 | One basis path of the renewal function had never executed | Minor | Test added |

Root cause shared by AUD-01 to AUD-05: records described the intended fix and were marked closed without a
second person re-running a named test. This is risk R-13 and the reason for PA-M3-01.

## 6.3 Pull-request review

M3 change sets were merged through pull requests #1 to #19 with CI. §14 states what the repository settings
actually enforce.

# 7. Static analysis

| ID | Component | Severity | Finding | Disposition |
|---|---|---|---|---|
| SA-01 | `FacilityCard.tsx` | Critical | Unchecked icon lookup could crash the client | Fixed: union type plus fallback icon |
| SA-02 | `wallet/service.go` | High | Possible AB/BA deadlock | Fixed: UUIDs sorted before `SELECT … FOR UPDATE`; later proven by mutation test MUT-01 |
| SA-03 | migration `00002` | Medium | Dead `location` column | Fixed: migration `00011` |
| SA-04 | padel checkout | High | Duplicate debit on retry | Fixed: idempotency keys with a unique constraint |
| SA-05 | auth hasher | Low | Startup CPU spike | Justified false positive (dummy hash defeats a timing side channel) |
| SA-06 | frontend bundle | Low | 509 kB chunk | Fixed: route-level `React.lazy` splitting; main chunk now about 332 kB |
| SA-07 | 27 Go files | Low | Not gofmt-formatted | Fixed; gofmt now blocks CI |

Complexity scan (Go AST, McCabe): 361 functions, average cyclomatic complexity 4.87, 52 above 10 (before
refactoring: 349 functions, average 5.09, 54 above 10).

# 8. Verification and validation, test design and execution

## 8.1 Design (from M2)

Black-box: equivalence partitioning and boundary value analysis on real inputs, 56 designed cases (36 EP, 20 BVA)
across authentication, sessions, padel holds, gym passes, wallet amounts and content drafts. White-box: control-flow
graphs, cyclomatic complexity and basis paths for the renewal-term function, the wallet posting function and the
hold-cleaner loop.

## 8.2 Execution on the final build

| Suite | Executed | Passed | Failed | Skipped |
|---|---|---|---|---|
| Backend, 15 packages, unit + integration, `-race` | 772 (315 functions + 457 subtests) | 772 | 0 | 0 |
| Frontend, 19 files | 271 | 271 | 0 | 0 |

Black-box outcome: all 56 designed cases are now executable. EP-CNT-02 was wrong in the design and corrected
(FR-07 allows incomplete drafts and rejects at publish). EP-WAL-07 and EP-WAL-08 (cashier top-up role checks)
became executable after the endpoint was built and pass.

White-box outcome:

| Unit | V(G) | Paths required / executed | Function coverage | Note |
|---|---|---|---|---|
| `membership.CalculateRenewalTermWithDuration` | 4 | 4 / 4 | 100% | Path 1 never executed before M3 (AUD-12) |
| `wallet.Service.PostTransactionWithResult` | 14 | 14 / 13 | 96.8% | Remaining path needs a fault-injecting driver; accepted |
| `padel.HoldCleanerWorker.loop` | 6 | 6 / 6 | 100% | Sweep-failure branch now executed (FI-03) |
| `padel.resolveUniqueBookingByCode` (new) | 7 | 3 of 4 behavioural | 81.2% | Database-error path untested; accepted |
| `database.RollbackUnlessCommitted` (new) | 3 | 3 / 3 | 100% | |

## 8.3 Concurrency and injected-failure scenarios

| ID | Scenario | Result |
|---|---|---|
| C-01 | 50 users check out the same slot | Exactly 1 booking and 1 debit |
| C-02 | 10 concurrent debits of the full balance | 1 succeeds, 9 insufficient funds, balance 0 |
| C-03 | 40 opposite-direction transfers | No deadlock (40P01), money conserved |
| C-04 | Worker Start/Stop from 8 goroutines, 50 cycles each | No race, panic or hang |
| C-05 | Concurrent replay of same or conflicting reference | One posting; conflicts rejected |
| FI-01 | Forced failure on second ledger entry | Full rollback |
| FI-02 | Client cancels before COMMIT | Nothing persisted, retry succeeds (see TE-F2 for an intermittent failure under load) |
| FI-03 | Database error in 3 background sweeps | Logged, worker continues |
| FI-04 | Database unavailable | Wrapped infrastructure error, no panic |
| FI-05 | Audit insert fails during publish | Publish rolled back |
| TC-FR-08 | Forced refund failure during event blockout | Whole cascade rolled back |

# 9. Coverage and test effectiveness

## 9.1 Backend (statement coverage, race and integration included)

| Package | At M3 audit | Final |
|---|---|---|
| auth | 87.6% | 87.6% |
| authentication | 90.5% | 88.8% |
| content | 78.9% | **88.0%** |
| event (new module) | n/a | 71.6% |
| facility | 67.2% | 67.2% |
| membership | 56.7% | **69.9%** |
| padel | 76.4% | 76.5% |
| session | 80.6% | 80.6% |
| user | 87.5% | 76.2% |
| wallet | 67.2% | 72.3% |
| **Core (10 packages)** | 73.3% over 9 packages | **75.5%** (3077 of 4074) |
| All internal packages | 73.4% | 75.3% |

`authentication` (90.5% to 88.8%) and `user` (87.5% to 76.2%) moved down after new code was added to those packages
between the audit and the final run; the cause was not investigated, and both remain well above 60%.

## 9.2 Frontend

Statements 86.14% (7789 of 9042), branches 80.72% (1470 of 1821), functions 72.29% (227 of 314), measured on `81c3037` after PR #20 (`frontend-final-81c3037-2026-12-06.txt`). The weakest files are `api.ts` (the client wrapper;
tests mock it), `App.tsx` and `main.tsx` (entry points).

## 9.3 Effectiveness beyond percentage

| Check | Result |
|---|---|
| Mutation MUT-01: lock ordering disabled in `PostTransactionTx` | Killed: `deadlock detected (SQLSTATE 40P01)`; passes when restored |
| Race detector on the full suite | Found 1 production race (TE-DEF-03) and 2 test defects (TE-DEF-04, TE-DEF-05) |
| Regression tests written failing first | TE-DEF-03, AUD-02, CON-T2, CON-F1, FE-F1, RF-01 to RF-03, FR-05, FR-08 |
| New tests that exposed a real defect | CON-T2 (whitespace-only image URLs stored), CON-F1 (unreachable 10 MB rule) |

# 10. Consolidated defect log

| ID | Severity | Found by | Description | Status |
|---|---|---|---|---|
| DEF-01 | Critical | Fagan (M2) | Idempotency window allowed duplicate processing | Closed (CAPA-01), 50-contender test |
| DEF-02 | Major | Fagan | Hold-expiry boundary | Closed, record corrected (AUD-01) |
| DEF-03 | Major | Fagan | Check-in codes | Reopened as AUD-02, closed |
| DEF-04 | Minor | Fagan | Swallowed rollback errors | Reopened as AUD-03, closed |
| DEF-05 | Minor | Fagan | Factory documentation | Reopened as AUD-11, closed |
| TE-DEF-01 | Minor | First integration run | Suites assumed a migrated database | Closed |
| TE-DEF-02 | Minor | First integration run | Stale seed counts | Closed |
| TE-DEF-03 | Major (production) | First `-race` run | Hold-cleaner Start/Stop race, panic, hang | Closed, `-race -count=5` green |
| TE-DEF-04 | Minor | First `-race` run | Unsynchronised test double | Closed |
| TE-DEF-05 | Minor (test) | Clean-environment run | `close of closed channel` in the wallet replay test | Closed (`sync.Once`) |
| CON-T2 | Minor (production) | New characterization test | `SanitizeImageURLs` kept whitespace-only entries | Closed: RED `aa82715`, GREEN `dc80a23` |
| CON-F1 | Minor (production) | New test of server configuration | Fiber's 4 MB default body limit made the handler's 10 MB per-file rule unreachable | Closed: RED `ce67b08`, GREEN `8ef4ae7`, server limit now 25 MB |
| FE-F1 | Low | Review of unused code | `StatsStrip` was imported nowhere | Closed: RED `184fb14`, GREEN `adce117`, mounted on the home page |
| BB-EP-CNT-02 | Design error | Black-box execution | Design contradicted FR-07 | Design corrected |
| TE-F2 | Low (intermittent) | Full run under CPU load | See below | Open, recorded |

**TE-F2 (new, open).** `TestWalletService_ClientCancellationMidTransaction_RollsBack_M3` failed once in one full run
(`count headers: … i/o timeout`). The next two full runs and 30 isolated runs passed. Running the test as six parallel
processes on one machine reproduced the failure in 3 of 240 runs (about 1.3%). The follow-up query in the test is issued
with a live context, so the timeout points at a pooled connection that kept an expired read deadline after the
request context was cancelled before COMMIT. This is the situation the test simulates, and a real client disconnect
could cause one failed request in the same way. CI has been green on every recorded run so far, so the rate is low.
Suggested follow-up for the wallet owner: discard the connection after a cancelled commit, or retry the follow-up
query once. No code was changed for this finding; raw output is in `docs/evidence/m3/final-run-11a90e2-2026-12-05.txt`.

# 11. CAPA closure

| CAPA | Subject | Final status | Evidence |
|---|---|---|---|
| CAPA-01 | Idempotency window | Closed, verified | `TestCheckout_Concurrency_50Contenders_Integration` |
| CAPA-02 | Hold-expiry boundary | Closed, record corrected | boundary cases in `model_test.go` |
| CAPA-03 | Check-in codes | Closed after rework | AUD-02 logs |
| CAPA-04 | Swallowed rollback | Closed after rework | `rollback_test.go` |
| CAPA-05 | Factory documentation | Closed after rework | `padel/unit_of_work.go` |
| CAPA-M3-01 | Worker race | Closed | TE-DEF-03 logs |
| CAPA-M3-02 | CI gaps | Closed (three or more green runs recorded, §14.2) | GitHub Actions |
| SA-06 | Bundle size | Closed | build output |

Retained by decision: `padel.Service.Checkout` complexity 33 (R-16, Low); 4-digit check-in code space (R-14, Low);
AI-log back-fill for M1 and M2 (R-11). Preventive action PA-M3-01 applies to every future closure.

# 12. GQM measurement program

**Goal G1.** Analyse the backend verification process for the purpose of evaluating and improving it with respect to its
ability to detect concurrency and data-integrity defects before release, from the viewpoint of the SQA team, in the
M2 to M3 cycle.

| Question | Metric | M2 | M3 |
|---|---|---|---|
| Q1: coverage of what CI runs | Core coverage seen by CI | 41.4% | 75.5% |
| | Share of test functions CI executes | 60.1% (167 of 278) | 100% |
| | Frontend tests in CI | 0 of 213 | 271 of 271 |
| Q2: defect-finding effectiveness | Major or worse defects found after an M2 "closed" claim | n/a | 3 |
| | Mutation score, lock-ordering invariant | not measured | 1 of 1 killed |
| | CAPA records matching the code | 1 of 5 (20%) | 5 of 5 |
| Q3: test-first discipline and pipeline stability | TDD-tagged commit share | 12 of 31 = 38.7% | 24 of 99 = 24.2% (explicit RED/GREEN/REFACTOR cycles; the rest are docs, SQA and unit-test commits) |
| | CI pass rate (non-cancelled runs) | 1 of 2 = 50% | 63 of 83 = 75.9%, including intentional RED-then-GREEN runs |
| | Commit concentration on two busiest days | 27 of 31 = 87% | 71 of 99 = 71.7% (2026-12-05 and 2026-12-04) |
| | Defect fixes preceded by a failing test | not recorded | 4 of 4 code-defect fixes with saved RED logs (TE-DEF-03, AUD-02, CON-T2, CON-F1) |

Interpretation. The largest improvement came from running tests that already existed: integration and race execution
raised observed core coverage by about 34 points. The weakest step was verifying closure, not finding defects. Decisions:
integration tests and `-race` are mandatory CI gates; PA-M3-01 governs closure. Q3 shows that TDD-tagged commits are a smaller share than at M2 because M3 added many documentation and
unit-test commits, and that work is still concentrated near the deadline (risk R-07). The values are reported as measured,
not adjusted.

# 13. Risk register summary

Scale: probability 1–3 times impact 1–3; High is 6 or more, Medium 3–4, Low 2 or less. Authoritative file:
`docs/m3-final-risk-register.md`.

| ID | Risk | M1 | M3 score | M3 status |
|---|---|---|---|---|
| R-01 | Same padel slot confirmed twice | 9 | 2 | Closed |
| R-02 | Partial checkout | 6 | 2 | Closed |
| R-03 | Missing role checks | 6 | 2 | Closed |
| R-04 | Wrong facility eligibility | 6 | 2 | Closed |
| R-05 | Migration failure | 6 | 2 | Closed |
| R-06 | JazzCash sandbox unavailable | 6 | 2 | Accepted (mock gateway for the demo) |
| R-07 | Late integration | 9 | 4 | Open, monitored |
| R-08 | Event blockout races a booking | 6 | 2 | Closed (atomic refund cascade, FR-08) |
| R-09 | Gym pass expiry miscalculation | 4 | 1 | Closed |
| R-10 | Broken mobile layout | 4 | 1 | Closed |
| R-11 | Unverifiable AI-generated logic | 6 | 4 | Open, monitored |
| R-12 | CI and environment drift | 4 | 2 | Realised at M2, closed after correction |
| R-13 | QA records diverge from code | new | 2 | Closed for M3, rule retained |
| R-14 | Check-in code collision | new | 2 | Mitigated, accepted residual |
| R-15 | Background worker failure | new | 2 | Closed |
| R-16 | Checkout function complexity | new | 4 | Accepted |

Two M2 mitigation assessments (R-07, R-12) did not survive evidence-based review and were re-scored. Mitigation
effectiveness is judged by tests and measurements that can be re-run, not by "implemented".

# 14. Software configuration management evidence

## 14.1 Documented gates against repository settings

| Documented gate | Repository evidence (re-checked 2026-12-06) |
|---|---|
| One short-lived branch per work item (`ci/`, `fix/`, `refactor/`, `test/`, `docs/`) | Present: pull requests #1 to #20 |
| Merge commits, no squash, so RED/GREEN/REFACTOR stays visible | Present in history |
| CI on every push and pull request | Present: 126 runs (GitHub Actions API, 2026-12-06) |
| `main` protected (pull request, status checks, review, no force-push) | **Not enforced.** The GitHub API still reports `protected: false` on 2026-12-06, and collaborator pushes to `main` succeed |
| Tag `v3.0-m3` on the final baseline | **Present** since 2026-12-06 (on `81c3037`) |

**SCM-F1 (partly closed).** The tag exists. Before submission the repository owner should enable branch protection with required checks and review, move the tag if later commits land on `main`, and keep a screenshot as evidence. Until then the SQAP and SCM plan should say
"planned" rather than "enforced", because the rubric checks that repository evidence matches the documented gates.

## 14.2 CI run evidence (GitHub Actions)

| Run | Branch | Commit | Backend | Frontend | Note |
|---|---|---|---|---|---|
| 1 | `main` | `e3f5d1b` | failure | success | M2: cookie max-age jitter |
| 2 | `main` | `977953c` | success | success | M2 |
| 3 | PR #15 | `5f76df9` | failure | success | `Truncate(time.Second)` broke a constraint |
| 4 | PR #15 | `dc8ef03` | success | success | Fixed by reverting the truncation |
| 5 | PR #16 | `0b39d5b` | success | success | Cashier top-up GREEN |
| 12 | `main` | `397de9b` | success | success | Event module merged |
| 13 | `main` | `c2813bb` | success | success | Membership coverage |
| 97 | `fix/upload-body-limit` | `ce67b08` | **failure** | failure | CON-F1 RED (backend failed as intended) |
| 98 | `fix/upload-body-limit` | `8ef4ae7` | success | failure | CON-F1 GREEN; frontend failed only because the branch carried an unrelated FE-F1 RED commit |
| 101 | `main` | `e0a8b4c` | success | success | Both fixes and FE-F1 GREEN |

Runs 61 and 62 (characterization-test commit and the CON-T2 RED commit) were cancelled by the workflow's concurrency
rule when the next push arrived. The RED result for CON-T2 is therefore evidenced by its saved log, not by a red CI run.

## 14.3 Contribution traceability

`.mailmap` merges mistyped identities. Commit counts alone are not proof of contribution (guidelines §7); each member's
owned module, tests and documents are listed in the SCM plan. Abdullah's M3 commits (all authored as Abdullah Zia):
`15f7eb2` (TE-DEF-05), `1dc7dea` (SQAP §5–8), `ad630b9`, `aa82715`, `dc80a23` (content tests and fix, merged in `4eec460`),
`d29166c`, `2b0ec9c`, `a96135c` (frontend tests), `ce67b08`, `8ef4ae7` (CON-F1, merged in `85758b3`), `adce117` (FE-F1).
Process note: several of these were pushed to `main` or merged with a merge commit without a second reviewer, because
branch protection was not enabled. A teammate should review them before the tag.

# 15. AI use and academic integrity

`docs/ai-usage-log.md` records each significant use with tool, purpose, adopted material, modifications and verification,
as guidelines §9 requires. Abdullah's rows are M3-12, M3-13 and M3-20 (Claude Sonnet 5.5) and M3-15, M3-16, M3-21, M3-22 (Antigravity IDE).
Each row states what the assistant produced and what was verified by test or by cross-checking against source documents.
Gap carried forward: M1 and M2 entries must still be back-filled by their owners (R-11). The rule applied by every member:
nothing is claimed that its owner cannot explain.

# 16. Individual contribution and defence topics (Abdullah Zia)

| Area | Evidence | Can explain |
|---|---|---|
| Content module | Draft to published state machine, `respondDraftError` table (RF-03), image-URL validation, CON-T2, CON-F1 | Why incomplete drafts are allowed and rejected at publish; why the 422 rule must precede the generic 400 rule; why the server body limit had to change |
| Frontend | Route splitting (SA-06), tests for admin content, drafts, home feeds, UI states, navbar; FE-F1 | Chunk size before and after; loading, error, retry and empty states |
| SQA | Fagan reader role at M2; SQAP §5–8; this report | Each metric's source and command |
| Measurement | GQM interpretation; black-box execution; RTM v3 changes; independent re-measurement | What the data says and which values are still to re-measure |

# 17. Limitations, open items and conclusion

| Item | Owner | Effect if left |
|---|---|---|
| SCM-F1 branch protection (tag done) | Arman (repo owner) / Zohaib (integrator) | Documented gates not matched by repository settings |
| QR-08 timed walkthrough | Team | Usability requirement unverified |
| QR-09 and QR-11 on Firefox and Safari | Team | Browser coverage limited to Chrome |
| M1 and M2 AI-log back-fill | All | Integrity risk R-11 stays Medium |
| TE-F2 intermittent cancellation failure | Zohaib (wallet) | Small chance of a red CI run |
| DOC-F1 documentation accuracy (below) | Report authors | Closed in `81c3037` |

**DOC-F1.** `docs/SE423_Milestone_3_Report.md` states that the padel repositories are split into `SlotRepository`,
`BookingRepository` and `HoldRepository`. The code defines `BookingRepository` and `LedgerRepository`, supplied together by
`TransactionRepositoryFactory`. It also cited 14 migrations instead of 15 (`00015_create_events_and_blockouts`), and its
test counts pre-dated the event module. `README.md` said cashier top-up was command-line only, although `POST /api/wallet/top-up/cash` exists (`wallet/handler.go`). **Closed in `81c3037`:** both documents were corrected, and the older short reports in `docs/` are marked as superseded by the submission reports.

Limitations: the performance test is a local harness, not a production-like environment; the JazzCash adapter was tested
against a mock gateway only; one wallet path needs a fault-injecting driver; figures were measured on PostgreSQL 16
locally while CI uses PostgreSQL 17, so small timing differences are expected.

Conclusion. The system is in a stronger verified state than at M2: integration and race tests gate every push, three
Major defects that were hidden behind closed records were found and fixed test-first, and every number here can be
reproduced with the commands in Appendix B. The remaining risk is mostly procedural: documented controls (branch
protection and the AI-log back-fill) are not yet matched by evidence.

# Appendix A — Evidence index

| File in `docs/evidence/m3/` | Shows |
|---|---|
| `backend-test-summary.txt`, `backend-coverage-func.txt`, `backend-coverage.out` | Backend results and coverage at the M3 evidence run |
| `frontend-test-and-coverage.txt` | Frontend results at the M3 evidence run |
| `abdullah-remeasure-c320ded-2026-12-05.txt` | Independent re-measurement after PRs #15 to #19 |
| `final-run-11a90e2-2026-12-05.txt` | Final-run totals used in this report, including TE-F2 |
| `frontend-final-81c3037-2026-12-06.txt` | Frontend re-measure after PR #20 (271 tests, 86.14% statements) and production build |
| `AUD-02-red-before-fix.txt` | RED output for the check-in ambiguity |
| `TE-DEF-03-red-before-fix.txt`, `TE-DEF-03-green-after-fix.txt` | Race before and after |
| `MUT-01-lock-ordering-disabled.txt` | Mutation killed |
| `CON-T2-*.txt`, `CON-F1-*.txt` | Content defects before and after |
| `QR-07-load-benchmark.txt`, `QR-08-usability-checklist.md`, `QR-09-QR-11-browser-and-keyboard-check.txt`, `QR-15-backup-restore-drill.txt` | Non-functional evidence |
| `complexity-before.txt`, `complexity-after.txt` | Complexity measurement |

# Appendix B — Commands used

```
go run ./cmd/migrate up
go test -tags integration -race -count=1 -p 1 -json -coverprofile=cover.out -covermode=atomic ./internal/...
go tool cover -func=cover.out
gofmt -l backend/internal backend/cmd
go vet -tags integration ./...
npm run build
npx vitest run --coverage
```
