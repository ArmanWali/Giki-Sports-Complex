//go:build integration

package wallet

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

func seedFundedPersonalWallet(t *testing.T, ctx context.Context, svc *Service, name string, funding *Wallet, amount int64) *Wallet {
	t.Helper()
	uid := uuid.New()
	if _, err := svc.pool.Exec(ctx, `
		INSERT INTO giki_sports.users (id, email, display_name, password_hash, status)
		VALUES ($1, $2, $3, 'h', 'active');
	`, uid, fmt.Sprintf("%s.%s@giki.edu.pk", name, uid.String()[:8]), name); err != nil {
		t.Fatalf("seed user %s: %v", name, err)
	}
	w, err := svc.CreateWallet(ctx, &uid, name+" Personal", WalletTypePersonal, "PKR")
	if err != nil {
		t.Fatalf("create wallet %s: %v", name, err)
	}
	if _, err := svc.PostTransaction(ctx, TransferParams{
		SenderWalletID: funding.ID, ReceiverWalletID: w.ID, Amount: amount,
		Type: "TOPUP", ReferenceID: "TOPUP-" + name + "-" + uid.String(),
	}); err != nil {
		t.Fatalf("fund %s: %v", name, err)
	}
	return w
}

// TestWalletService_BidirectionalTransfers_NoDeadlock_M3 verifies the documented
// thread-safety strategy (lock both wallet rows in sorted-UUID order). 40 goroutines
// transfer A->B and B->A simultaneously. Without stable lock ordering PostgreSQL
// would detect an AB/BA cycle and abort transactions with SQLSTATE 40P01; with it,
// every transfer must commit and money must be conserved.
func TestWalletService_BidirectionalTransfers_NoDeadlock_M3(t *testing.T) {
	svc, cleanup := setupWalletIntegrationTest(t)
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	clearing, err := svc.CreateWallet(ctx, nil, "Clearing M3", WalletTypeLiability, "PKR")
	if err != nil {
		t.Fatalf("create clearing wallet: %v", err)
	}
	const start int64 = 100_000
	a := seedFundedPersonalWallet(t, ctx, svc, "Ayesha", clearing, start)
	b := seedFundedPersonalWallet(t, ctx, svc, "Bilal", clearing, start)

	const perDirection = 20
	const amount int64 = 500
	var wg sync.WaitGroup
	barrier := make(chan struct{})
	errs := make(chan error, 2*perDirection)

	for i := 0; i < perDirection; i++ {
		for dir, pair := range [][2]*Wallet{{a, b}, {b, a}} {
			wg.Add(1)
			go func(i, dir int, from, to *Wallet) {
				defer wg.Done()
				<-barrier
				_, err := svc.PostTransaction(ctx, TransferParams{
					SenderWalletID: from.ID, ReceiverWalletID: to.ID, Amount: amount,
					Type: "P2P_M3", ReferenceID: fmt.Sprintf("BIDIR-%d-%d", dir, i),
				})
				if err != nil {
					errs <- err
				}
			}(i, dir, pair[0], pair[1])
		}
	}

	done := make(chan struct{})
	go func() { close(barrier); wg.Wait(); close(done) }()
	select {
	case <-done:
	case <-time.After(45 * time.Second):
		t.Fatal("transfers did not finish within 45s: suspected deadlock")
	}
	close(errs)
	for err := range errs {
		t.Errorf("transfer failed (deadlock/serialization error?): %v", err)
	}

	balA, err := svc.GetBalance(ctx, a.ID)
	if err != nil {
		t.Fatalf("balance A: %v", err)
	}
	balB, err := svc.GetBalance(ctx, b.ID)
	if err != nil {
		t.Fatalf("balance B: %v", err)
	}
	if balA != start || balB != start {
		t.Fatalf("equal flows in both directions must leave balances unchanged: A=%d B=%d (want %d each)", balA, balB, start)
	}
	if balA+balB != 2*start {
		t.Fatalf("money not conserved: total %d, want %d", balA+balB, 2*start)
	}
}

// TestWalletService_ClientCancellationMidTransaction_RollsBack_M3 is an injected
// failure: the caller's context is cancelled after the ledger rows are written but
// before COMMIT (e.g. the HTTP client disconnects). The service must return an
// error, persist nothing (no header, no entries), leave the balance unchanged, and
// leave the pool usable for the next request.
func TestWalletService_ClientCancellationMidTransaction_RollsBack_M3(t *testing.T) {
	svc, cleanup := setupWalletIntegrationTest(t)
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	clearing, err := svc.CreateWallet(ctx, nil, "Clearing Cancel", WalletTypeLiability, "PKR")
	if err != nil {
		t.Fatalf("create clearing wallet: %v", err)
	}
	revenue, err := svc.CreateWallet(ctx, nil, "Revenue Cancel", WalletTypeRevenue, "PKR")
	if err != nil {
		t.Fatalf("create revenue wallet: %v", err)
	}
	payer := seedFundedPersonalWallet(t, ctx, svc, "Hamza", clearing, 10_000)

	reqCtx, cancelReq := context.WithCancel(ctx)
	svc.SetBeforeCommitHook(func(context.Context) { cancelReq() }) // inject the failure
	_, err = svc.PostTransaction(reqCtx, TransferParams{
		SenderWalletID: payer.ID, ReceiverWalletID: revenue.ID, Amount: 4_000,
		Type: "CANCEL_M3", ReferenceID: "CANCEL-M3-1",
	})
	svc.SetBeforeCommitHook(nil)

	if err == nil {
		t.Fatal("expected an error when the request context is cancelled before commit")
	}
	if !errors.Is(err, context.Canceled) {
		t.Logf("note: error does not wrap context.Canceled: %v", err)
	}

	var headers int
	if err := svc.pool.QueryRow(ctx, `SELECT count(*) FROM giki_sports.wallet_transactions WHERE reference_id = 'CANCEL-M3-1';`).Scan(&headers); err != nil {
		t.Fatalf("count headers: %v", err)
	}
	if headers != 0 {
		t.Fatalf("expected no persisted transaction header after cancellation, found %d", headers)
	}
	if bal, err := svc.GetBalance(ctx, payer.ID); err != nil || bal != 10_000 {
		t.Fatalf("expected payer balance unchanged at 10000, got %d (err=%v)", bal, err)
	}

	// The pool must still serve the retried request.
	if _, err := svc.PostTransaction(ctx, TransferParams{
		SenderWalletID: payer.ID, ReceiverWalletID: revenue.ID, Amount: 4_000,
		Type: "CANCEL_M3", ReferenceID: "CANCEL-M3-1",
	}); err != nil {
		t.Fatalf("retry after cancellation failed: %v", err)
	}
	if bal, _ := svc.GetBalance(ctx, payer.ID); bal != 6_000 {
		t.Fatalf("expected balance 6000 after successful retry, got %d", bal)
	}
}

// TestWalletService_DatabaseUnavailable_FailsCleanly_M3 is an injected failure:
// the connection pool is closed (database outage) before a transfer. The service
// must return a wrapped error, not panic, and must not report success.
// (FI-04; also executes the previously uncovered pool-failure branches of
// PostTransactionWithResult, white-box Unit 2.)
func TestWalletService_DatabaseUnavailable_FailsCleanly_M3(t *testing.T) {
	svc, cleanup := setupWalletIntegrationTest(t)
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	a, err := svc.CreateWallet(ctx, nil, "Outage A", WalletTypeLiability, "PKR")
	if err != nil {
		t.Fatalf("create wallet: %v", err)
	}
	b, err := svc.CreateWallet(ctx, nil, "Outage B", WalletTypeRevenue, "PKR")
	if err != nil {
		t.Fatalf("create wallet: %v", err)
	}

	svc.pool.Close() // inject the outage

	defer func() {
		if r := recover(); r != nil {
			t.Fatalf("service panicked during database outage: %v", r)
		}
	}()
	id, err := svc.PostTransaction(ctx, TransferParams{
		SenderWalletID: a.ID, ReceiverWalletID: b.ID, Amount: 100, Type: "OUTAGE_M3", ReferenceID: "OUTAGE-1",
	})
	if err == nil {
		t.Fatal("expected an error while the database is unavailable")
	}
	if id != uuid.Nil {
		t.Fatalf("expected no transaction id on failure, got %s", id)
	}
	if errors.Is(err, ErrInsufficientFunds) || errors.Is(err, ErrTransactionConflict) {
		t.Fatalf("infrastructure failure must not be reported as a business rule violation: %v", err)
	}
}
