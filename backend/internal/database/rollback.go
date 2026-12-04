package database

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/jackc/pgx/v5"
)

// RollbackTimeout bounds how long a deferred rollback may take. Rollback runs on
// a fresh context so that it still executes after the request context has been
// cancelled (client disconnect, handler timeout).
const RollbackTimeout = 2 * time.Second

// Rollbacker is the minimal transaction surface needed to roll back. pgx.Tx
// satisfies it; tests can supply a fake.
type Rollbacker interface {
	Rollback(ctx context.Context) error
}

// RollbackUnlessCommitted is intended to be deferred immediately after Begin:
//
//	tx, err := pool.Begin(ctx)
//	...
//	defer database.RollbackUnlessCommitted(ctx, tx, "wallet.PostTransaction")
//
// After a successful Commit, pgx returns pgx.ErrTxClosed, which is expected and
// ignored. Any other rollback failure (e.g. a dropped connection) is logged with
// the operation name instead of being silently discarded.
//
// Replaces ~20 copies of `defer tx.Rollback(ctx)` / `_ = tx.Rollback(ctx)` that
// swallowed errors (Fagan DEF-04 / CAPA-04, reopened at the M3 audit, and the
// M3 "duplicated transaction-cleanup" refactoring item RF-02).
func RollbackUnlessCommitted(ctx context.Context, tx Rollbacker, operation string) {
	rollbackUnlessCommitted(ctx, tx, operation, log.Printf)
}

func rollbackUnlessCommitted(ctx context.Context, tx Rollbacker, operation string, logf func(string, ...any)) {
	rbCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), RollbackTimeout)
	defer cancel()

	if err := tx.Rollback(rbCtx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
		logf("[WARN] %s: transaction rollback failed: %v", operation, err)
	}
}
