package database

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

type fakeTx struct {
	err         error
	gotCtxErr   error
	hasDeadline bool
	calls       int
}

func (f *fakeTx) Rollback(ctx context.Context) error {
	f.calls++
	f.gotCtxErr = ctx.Err()
	_, f.hasDeadline = ctx.Deadline()
	return f.err
}

func captureLogger() (*[]string, func(string, ...any)) {
	lines := []string{}
	return &lines, func(format string, args ...any) {
		lines = append(lines, fmt.Sprintf(format, args...))
	}
}

// CAPA-04 (reopened at M3 audit): rollback errors must not be silently discarded.
func TestRollbackUnlessCommitted(t *testing.T) {
	t.Run("already committed transaction (ErrTxClosed) is silent", func(t *testing.T) {
		lines, logf := captureLogger()
		tx := &fakeTx{err: pgx.ErrTxClosed}
		rollbackUnlessCommitted(context.Background(), tx, "wallet.post", logf)
		if tx.calls != 1 {
			t.Fatalf("expected 1 rollback call, got %d", tx.calls)
		}
		if len(*lines) != 0 {
			t.Fatalf("expected no log output for ErrTxClosed, got %v", *lines)
		}
	})

	t.Run("successful rollback is silent", func(t *testing.T) {
		lines, logf := captureLogger()
		rollbackUnlessCommitted(context.Background(), &fakeTx{}, "wallet.post", logf)
		if len(*lines) != 0 {
			t.Fatalf("expected no log output, got %v", *lines)
		}
	})

	t.Run("unexpected rollback failure is logged with operation name", func(t *testing.T) {
		lines, logf := captureLogger()
		rollbackUnlessCommitted(context.Background(), &fakeTx{err: errors.New("conn reset by peer")}, "wallet.post", logf)
		if len(*lines) != 1 {
			t.Fatalf("expected exactly 1 log line, got %v", *lines)
		}
		if got := (*lines)[0]; !strings.Contains(got, "wallet.post") || !strings.Contains(got, "conn reset by peer") {
			t.Fatalf("log line missing operation or cause: %q", got)
		}
	})

	t.Run("rollback runs on a fresh bounded context even if request context is cancelled", func(t *testing.T) {
		_, logf := captureLogger()
		reqCtx, cancel := context.WithCancel(context.Background())
		cancel() // simulate client disconnect / request timeout before rollback
		tx := &fakeTx{}
		rollbackUnlessCommitted(reqCtx, tx, "padel.checkout", logf)
		if tx.gotCtxErr != nil {
			t.Fatalf("rollback received an already-cancelled context: %v", tx.gotCtxErr)
		}
		if !tx.hasDeadline {
			t.Fatalf("rollback context must carry a deadline so it cannot hang")
		}
	})
}

func TestRollbackTimeoutIsBounded(t *testing.T) {
	if RollbackTimeout <= 0 || RollbackTimeout > 10*time.Second {
		t.Fatalf("RollbackTimeout must be positive and small, got %v", RollbackTimeout)
	}
}
