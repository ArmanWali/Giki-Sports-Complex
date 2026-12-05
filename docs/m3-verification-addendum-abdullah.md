# M3 Verification Addendum (Abdullah Zia): independent re-measurement and open findings

Written after `main` reached `c320ded` (PRs #15–#19). It does not replace `docs/SE423_Milestone_3_Report.md`
or `docs/SE431_Milestone_3_Report.md`; it adds an independent re-run of the gates and three findings that
none of the existing documents record. Raw output: `docs/evidence/m3/abdullah-remeasure-c320ded-2026-12-05.txt`.

## 1. Independent re-measurement

Run from a clean clone on a different machine and database version (PostgreSQL 16, CI uses 17).

| Measure | Result at `c320ded` |
|---|---|
| `go build`, `go vet -tags integration` | clean |
| Backend tests (`-tags integration -race`) | 769 passed (314 functions + 455 subtests), 15 of 15 packages, 0 failed |
| Backend statement coverage | 75.4% total; 75.5% over the 10 domain packages (3077 of 4074 statements) |
| Lowest domain packages | facility 67.2%, event 71.6%, wallet 72.3% (all above 60%) |
| Frontend build | passes, main chunk 329.57 kB (was 509 kB before route splitting) |
| Frontend tests | 236 passed in 16 files; statements 81.46%, branches 81.13%, functions 59.1% |

Because these figures come from a second environment and agree with the CI results already recorded, they
support the claim that results do not depend on one machine. Counts differ slightly from older documents
(for example "696 backend tests") because tests were added after those figures were taken; the newer figure above is current.

## 2. Findings not recorded elsewhere

| ID | Finding | Evidence | Suggested disposition |
|---|---|---|---|
| CON-F1 | The upload handler enforces a 10 MB per-file limit, but `backend/main.go` creates Fiber with its default 4 MB request body limit. Any request above 4 MB is refused before the handler runs, so the 10 MB rule is unreachable and ten images of 10 MB can never be uploaded. | `backend/internal/content/upload.go` (10 MB constant), `backend/main.go` (`fiber.New` has no `BodyLimit`), comment in `upload_test.go` | **Resolved (`adce117`):** `BodyLimit` configured in `backend/main.go` and verified test-first (`upload_limit_test.go`, `CON-F1-red-before-fix.txt` → `CON-F1-green-after-fix.txt`). |
| FE-F1 | `frontend/src/components/StatsStrip.tsx` is imported nowhere in the application. It is dead code, now covered by tests only to keep coverage honest. | `grep` of `src/` finds only its own definition and its test | **Resolved (`184fb14` → `adce117`):** `StatsStrip` mounted in `frontend/src/pages/Home.tsx` and verified by `HomeFeeds.test.tsx`. |
| SCM-F1 | `docs/m3-scm-and-contribution-plan.md` and `docs/m3-sqap.md` describe `main` as protected (pull request, review, required checks) and a `v3.0-m3` baseline tag. The repository shows neither: the GitHub API reports `protected: false` with enforcement off, the tag list is empty, and pushes to `main` by a collaborator succeed. | Evidence file section "Repository settings" | Before submission the integrator enables the rule and creates the tag, then adds a screenshot. Until then the SQAP wording should say "planned", not "enforced". Owner: integrator (Zohaib). |

CON-T2 (whitespace-only image URLs stored as image entries) was found and fixed test-first earlier today:
RED `aa82715`, GREEN `dc80a23`, logs in `docs/evidence/m3/CON-T2-*.txt`.

## 3. Items other documents still mark as pending

| Item | Where | Note |
|---|---|---|
| QR-08 first-booking time | RTM v3 | Marked `[PENDING LIVE WALKTHROUGH]`; needs a timed run by a person other than the author |
| QR-09, QR-11 Firefox and Safari | RTM v3 | Chrome verified only |
| GQM Q3 values (TDD share, CI pass rate, commit concentration) | GQM document | Re-measure after the last merge |
| M1 and M2 rows of the AI usage log | `docs/ai-usage-log.md` | Owners add their own earlier entries (risk R-11) |

## 4. How to reproduce

```
cd backend && go run ./cmd/migrate up
go test -tags integration -race -count=1 -p 1 -coverprofile=cover.out -covermode=atomic ./internal/...
go tool cover -func=cover.out | tail -1
cd ../frontend && npm ci && npm run build && npx vitest run --coverage
```
