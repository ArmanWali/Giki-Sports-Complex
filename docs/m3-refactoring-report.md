# M3 Refactoring & Code-Smell Remediation Report (SE423)

**Rubric target:** "Before/after evidence of at least three identified code smells or structural
problems being corrected; refactoring preserves behaviour and does not break the existing
automated test suite."

## 1. How smells were found

Smells were selected from measurement, not by inspection alone:

| Tool | What it found |
|---|---|
| McCabe cyclomatic-complexity scan over `backend/internal` (Go AST, stdlib only; script and output in `docs/evidence/m3/complexity-*.txt`) | 349 functions, average CC 5.09, **54 functions with CC > 10** (after M3: 361 functions, average CC 4.87, 52 with CC > 10). Hotspots in every member's module: `facility.Handler.UpdateFacility` (CC 33, 175 lines), `content.Handler.UpdateDraft` (CC 21, 113 lines), `padel.Service.Checkout` (CC 33, 202 lines). |
| `grep` for copy-paste signatures | 4 identical 35-line JSON-decode blocks in facility; 4 identical error-mapping chains in content; 20 copies of `defer tx.Rollback(ctx)` / `_ = tx.Rollback(ctx)` across 9 packages. |
| Fagan defect DEF-04 / CAPA-04 (M2) | Rollback errors swallowed. Marked CLOSED in M2, but the M3 audit found the code unchanged (see `m3-final-audit-and-capa.md`, AUD-03). |

The rule for every refactor: write or confirm tests that pin current behaviour **first**, refactor,
then re-run the unit **and** PostgreSQL integration suites under `-race`. A refactor that changed an
HTTP status, message or persisted row counts as failed.

---

## RF-01: Duplicated request-handling code and Arrow Code in the facility handler
**Owner:** Arman Wali · **Files:** `backend/internal/facility/handler.go`, new `request.go`, new `request_test.go`

**Smells:** *Duplicated Code* (Content-Type check, body size limit, strict JSON decode and
trailing-token check copy-pasted into `CreateFacility`, `UpdateFacility`, `CreateSchedule` and
`UpdateSchedule`; slug extraction copied 3×), *Arrow Code* (three-level nested `time.Parse`
fallbacks), *Duplicated Code* (the same "trim, or clear if blank" logic 3× in `UpdateFacility`),
*Magic Numbers* (`8192`, `4096`).

**Before** (repeated four times, with only the limit changing):
```go
ct := c.Get("Content-Type")
mediaType, _, _ := mime.ParseMediaType(ct)
if mediaType != "application/json" { return c.Status(415).JSON(...) }
body := c.Body()
if len(body) == 0 { return c.Status(400).JSON(...) }
if len(body) > 8192 { return c.Status(413).JSON(...) }
dec := json.NewDecoder(bytes.NewReader(body)); dec.DisallowUnknownFields()
var req UpdateFacilityRequest
if err := dec.Decode(&req); err != nil { return c.Status(400).JSON(...) }
if dec.More() { return c.Status(400).JSON(...) }
```
```go
parsed, err := time.Parse(time.RFC3339, raw)
if err != nil {
    parsed, err = time.Parse("2006-01-02T15:04", raw)
    if err != nil {
        parsed, err = time.Parse("2006-01-02T15:04:05", raw)
        if err != nil { return ... }
    }
}
```
**After:**
```go
var req UpdateFacilityRequest
if rerr := decodeStrictJSON(c, maxFacilityBodyBytes, &req); rerr != nil {
    return rerr.send(c)
}
...
parsed, err := parseFlexibleTimestamp(raw)          // loops over acceptedTimestampLayouts
statusNote, clearStatusNote := optionalClearable(req.StatusNote)
```

| Metric | Before | After |
|---|---|---|
| `handler.go` lines | 852 | 679 |
| `UpdateFacility` CC / lines | 33 / 175 | 22 / 113 |
| `CreateFacility` CC / lines | 26 / 136 | 22 / 105 |
| `UpdateSchedule` CC / lines | 23 / 133 | 18 / 95 |
| `CreateSchedule` CC / lines | 21 / 124 | 16 / 86 |

**Behaviour preserved:** new `TestDecodeStrictJSON` (10 cases incl. exact-limit / one-over BVA),
`TestSlugParam`, `TestParseFlexibleTimestamp`, `TestOptionalClearable`; the existing
`handler_test.go` (415/413/400 cases) and the four `TestFacility*HTTP_Integration` suites ran
unchanged and green.

---

## RF-02: Duplicated, error-swallowing transaction cleanup across 9 packages
**Owner:** Zohaib Malik · **Files:** new `backend/internal/database/rollback.go` + test; call sites in
`wallet`, `padel` (2 files), `facility`, `content`, `membership`, `session`, `seed`, `devuser`

**Smells:** *Duplicated Code* (20 hand-written cleanup idioms in 4 different styles), *Swallowed
Exception* (`_ = tx.Rollback(ctx)` discards the error), and an inconsistency: only `session` used a
fresh context, so everywhere else a cancelled request context made the rollback itself fail.

**Before** (four variants found):
```go
defer tx.Rollback(ctx)
defer func() { _ = tx.Rollback(ctx) }()
defer func() { rbCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second); defer cancel(); _ = tx.Rollback(rbCtx) }()
_ = tx.Rollback(ctx)
```
**After** (one tested policy everywhere):
```go
defer database.RollbackUnlessCommitted(ctx, tx, "wallet.Service.PostTransactionWithResult")
```
`RollbackUnlessCommitted` runs on `context.WithoutCancel(ctx)` with a 2 s bound, ignores
`pgx.ErrTxClosed` (the expected result after a successful commit), and logs any other failure with
the operation name.

**Behaviour preserved:** `TestRollbackUnlessCommitted` (4 cases: committed tx is silent, success
is silent, failure is logged with operation + cause, cancelled request context still rolls back on a
bounded context). The full backend suite (unit + integration, `-race`) is green, including the
atomic-rollback failure-injection tests in wallet and padel.

---

## RF-03: Duplicated conditional error mapping in the content handler
**Owner:** Zohaib Malik · **Files:** `backend/internal/content/handler.go`, new `errors_http.go` + test

**Smells:** *Duplicated Code / Shotgun Surgery* (the error → HTTP status `if`-chain was written four
times, so adding one error type meant editing four places), *Redundant Conditionals*
(`errors.As(err,&typed) || errors.Is(err, sentinel)` even though every typed error implements
`Is()`), and the principal → audit extraction copied 3×.

**Before** (in each of 4 handlers):
```go
var notFoundErr *DraftNotFoundError
if errors.As(err, &notFoundErr) || errors.Is(err, ErrDraftNotFound) { return c.Status(404)... }
var notDraftErr *NotADraftError
if errors.As(err, &notDraftErr) || errors.Is(err, ErrNotADraft) { return c.Status(409)... }
var valErr *DraftValidationError
if errors.As(err, &valErr) || errors.Is(err, ErrInvalidInput) { return c.Status(400)... }
if errors.Is(err, context.DeadlineExceeded) { log...; return c.Status(503)... }
log...; return c.Status(500)...
```
**After:**
```go
if err != nil {
    return respondDraftError(c, err, "Draft update", id, h.queryTimeout)
}
```
`respondDraftError` walks an ordered rule table (`draftErrorRules`). The one ordering constraint
(`IncompleteDraftError` also matches `ErrInvalidInput`, so the 422 rule must come first) is now
documented once instead of being implied by statement order in one handler.

| Metric | Before | After |
|---|---|---|
| `handler.go` lines | 522 | 393 |
| `UpdateDraft` CC / lines | 21 / 113 | 11 / 78 |
| `PublishDraft` CC / lines | 18 / 85 | < 9 (left the hotspot list) |
| `CreateDraft` CC / lines | 16 / 94 | 9 / 71 |
| Content package functions with CC > 10 | 7 | 5 |

**Behaviour preserved:** `TestRespondDraftError_Mapping` (9 cases incl. wrapped errors) and
`TestRespondDraftError_DoesNotLeakInternalDetails`; existing `handler_test.go` and
`http_integration_test.go` suites green, unchanged.

---

## Supporting structural corrections (found by tests, fixed test-first)

| ID | Owner | Problem | Fix |
|---|---|---|---|
| TE-DEF-03 | Zohaib | `HoldCleanerWorker.Start` rewrote `stopCh`/`doneCh` without holding `stopMu`; a concurrent `Stop` could close a stale channel (data race, panic, or hang). | `Start` takes `stopMu`; the loop goroutine receives its own channel copies. |
| AUD-02 | Zohaib | Code-only ticket verification used `QueryRow` on a non-unique 4-digit code. | `resolveUniqueBookingByCode` (LIMIT 2) → `ErrAmbiguousCheckInCode` / 409; unreachable duplicate SQL branch deleted. |
| TE-DEF-02 | Arman | Seed test hard-coded `8`/`50` while the catalogue grew to 11/77 (*Magic Number*). | Expected counts derived from `CampusFacilityFixtures()`. |
| SA-07 | Arman | 27 Go files not `gofmt`-clean. | Formatted; CI now fails on unformatted code. |

## Not refactored (justified)

`padel.Service.Checkout` (CC 33, 202 lines) is still the largest function. It is a single
Unit-of-Work transaction script whose steps (double-checked idempotency, row lock, hold-ownership
check, debit, code, insert) must happen in one `pgx.Tx`. Splitting it is planned as extract-method
into private step functions that share the factory. We deferred it at M3 because it is the most
concurrency-sensitive path, and the 50-contender and failure-injection tests are its only safety net.
Recorded as risk **R-16** in the final risk register.
