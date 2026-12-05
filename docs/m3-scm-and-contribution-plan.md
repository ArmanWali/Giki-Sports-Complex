# M3 SCM Workflow & Contribution Plan

Covers SE431 "Final RTM, SCM & defect traceability" (repository evidence must match the
documented quality gates) and SE423/SE431 §7 individual evidence (each member's own commits/PRs).

## 1. M3 roles (rotated from M2)

| Role | M2 | **M3** |
|---|---|---|
| SE423 Lead / Integrator (merges PRs, tags baseline) | Arman Wali | **Zohaib Malik** |
| SE431 Lead (owns final SQAP, runs final audit) | Abdullah Zia | **Arman Wali** |
| Test execution & measurement lead | (Abdullah: black-box) | **Abdullah Zia** |

Every member has now led at least one SQA deliverable across M1–M3, as §2 of the guidelines asks.

## 2. Branching and merge gates (what the repo must show)

- `main` is protected: **require a pull request**, **require status checks** (`Backend - vet, race-checked…` and `Frontend - typecheck, build, Vitest…`), **require 1 approving review**, **block force-push**.
  *GitHub → Settings → Branches → Add rule for `main`.* Take a screenshot for the SCM evidence.
- One short-lived branch per work item: `ci/…`, `fix/…`, `refactor/…`, `test/…`, `docs/…`.
- Merge with **"Create a merge commit"**, not squash, so the `[RED]` / `[GREEN]` / `[REFACTOR]` commits stay visible (guidelines §3.1).
- The reviewer must be a different member from the author. Review comments are SCM evidence; leave at least one real comment per PR.
- Baseline: after the last PR, the integrator tags `v3.0-m3` on `main` and pushes the tag. The SQAP's
  configuration baseline section cites this tag and its CI run.

## 3. Who commits what

Patches live in `Milestone 3/m3-patches/` (outside the repo) and **must be applied in numeric
order**. Each depends on the ones before it. For each one:

```bash
git checkout main && git pull
git checkout -b <branch>
git apply --index "<path>/NN-name.patch"
git commit -m "<message from table>"
git push -u origin <branch>
# open PR → wait for green CI → reviewer approves → merge commit → next patch
```
Where a row has several patches (RED → GREEN → REFACTOR), apply and commit them **one at a time on
the same branch**, so the PR shows the TDD sequence and CI runs once per push.

Read every patch before committing it. In the demo you must be able to explain each line you
committed (guidelines §9). Add your row to `docs/ai-usage-log.md`.

| # | Owner | Branch | Commit message | What it is |
|---|---|---|---|---|
| 01 | **Arman** | `ci/m3-pipeline` | `style(go): gofmt 27 unformatted files (SA-07)` | Whitespace only, so later diffs stay readable |
| 02 | **Arman** | same | `ci: run integration+race suites on Postgres, gofmt gate, Vitest coverage, artifacts (AUD-05)` | `.github/workflows/ci.yml`, `.gitignore`, `@vitest/coverage-v8` |
| 03 | **Arman** | `fix/seed-test-counts` | `test(seed): derive expected counts from fixture catalogue (TE-DEF-02)` | |
| 04 | **Zohaib** | `refactor/rollback-helper` | `test(database): specify RollbackUnlessCommitted behaviour [RED]` | |
| 05 | **Zohaib** | same | `feat(database): add RollbackUnlessCommitted helper [GREEN]` | |
| 06 | **Zohaib** | same | `refactor: replace 20 swallowed tx.Rollback calls with shared helper (RF-02, CAPA-04) [REFACTOR]` | Touches 9 packages |
| 07 | **Zohaib** | `fix/hold-cleaner-race` | `test(padel): concurrent Start/Stop restart regression test [RED]` | Fails with `-race` (data races + hang) |
| 08 | **Zohaib** | same | `fix(padel): serialise worker Start/Stop and make test double thread-safe (TE-DEF-03/04) [GREEN]` | |
| 09 | **Zohaib** | same | `test(padel): worker survives injected sweep failures (FI-03)` | |
| 10 | **Zohaib** | `fix/checkin-code-ambiguity` | `test(padel): duplicate check-in code must not check in arbitrary booking [RED]` | Integration test fails: `got <nil>` |
| 11 | **Zohaib** | same | `fix(padel): reject ambiguous code-only check-in with 409 (AUD-02, CAPA-03) [GREEN]` | |
| 12 | **Zohaib** | same | `docs(padel): document shared-transaction contract of repository factory (CAPA-05)` | |
| 13 | **Zohaib** | `test/wallet-concurrency` | `test(wallet): AB/BA deadlock, client-cancel and DB-outage failure injection (FI-01, FI-02, FI-04)` | |
| 14 | **Arman** | `refactor/facility-request-helpers` | `test(facility): pin strict JSON decoding, slug and timestamp parsing [RED]` | |
| 15 | **Arman** | same | `feat(facility): extract request helpers [GREEN]` | |
| 16 | **Arman** | same | `refactor(facility): remove 4 duplicated decode blocks and nested parsing (RF-01) [REFACTOR]` | |
| 17 | **Arman** | `test/membership-basis-paths` | `test(membership): execute all basis paths of renewal term (AUD-12)` | |
| 18 | **Zohaib** | `refactor/content-error-mapping` | `test(content): pin domain-error to HTTP mapping [RED]` | |
| 19 | **Zohaib** | same | `feat(content): table-driven respondDraftError and auditFromPrincipal [GREEN]` | |
| 20 | **Zohaib** | same | `refactor(content): replace 4 duplicated error chains (RF-03) [REFACTOR]` | |
| 21 | **Arman** | `perf/route-code-splitting` | `perf(ui): lazy-load routes, main chunk 509→328 kB (SA-06)` | |
| 22 | **Arman** | `chore/mailmap` | `chore: add .mailmap to unify author identities (AUD-10)` | |
| 23 | **Arman** | `docs/m3-test-evidence` | `docs(sqa): M3 test execution, coverage, GQM and RTM v3 with evidence logs` | test-execution report, GQM, `docs/evidence/m3/` |
| 24 | **Zohaib** | `docs/m3-risk-and-refactoring` | `docs: M3 final risk register and refactoring report` | Each member then edits their own RF section in a follow-up commit |
| 25 | **Arman** | `docs/m3-audit-scm` | `docs(sqa): M3 final audit, CAPA closure, SCM plan and AI usage log` | |

**Resulting balance (M3 only):** Arman 13 commits (CI, facility refactor, membership tests, route code-splitting, `.mailmap`, test-execution/GQM/RTM docs, audit/SCM), Zohaib 13 (concurrency and correctness fixes, rollback refactor, wallet tests, content refactor, risk register). **Abdullah also writes the final SQAP sections he owns (§4 below) as his own commits** to close the gap from M2 (15 / 9 / 7).

## 4. Final SQAP authoring split (IEEE 730, owned as commits to `docs/m3-sqap.md` or the LaTeX report)

| SQAP section | Author | Reviewer |
|---|---|---|
| Purpose/scope, reference documents, management & organisation, roles | Arman | Zohaib |
| Standards, practices & metrics (incl. GQM summary), software reviews & audits | Abdullah | Arman |
| Test (V&V summary, execution results, coverage), problem reporting & CAPA (incl. PA-M3-01) | Abdullah | Zohaib |
| SCM & baselines, tools/techniques, supplier control (JazzCash adapter), records, risk management | Zohaib | Abdullah |
| Training, AI-usage policy, SQAP change history | Arman | Abdullah |

## 5. Demo / Q&A ownership (SE423 & SE431, 10 marks each)

| Member | Must be able to defend without notes |
|---|---|
| Arman | Facility Strategy pattern; RF-01 before/after and why behaviour is unchanged; CI pipeline steps and why integration tests need Postgres; membership half-open interval and AUD-12 basis paths; final audit findings and PA-M3-01 |
| Zohaib | Abstract Factory/UoW and shared `pgx.Tx`; sorted-UUID lock ordering and the 40P01 mutation result; TE-DEF-03 race (why Start must hold `stopMu`, why the loop gets channel copies); AUD-02 birthday-bound reasoning; RF-02 `context.WithoutCancel`; risk register scoring |
| Abdullah | Content state machine; RF-03 rule ordering (why 422 before 400); `React.lazy` + `Suspense`; black-box EP/BVA cases and their final execution status; GQM goal → questions → metrics and what the data says; RTM v3 changes |
