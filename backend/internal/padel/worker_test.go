package padel

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestHoldCleanerWorker_Lifecycle(t *testing.T) {
	repo := newMockRepository()
	cfg := CleanerConfig{
		Interval:     50 * time.Millisecond,
		BatchTimeout: 100 * time.Millisecond,
	}
	worker := NewHoldCleanerWorker(repo, cfg)

	if worker.IsRunning() {
		t.Errorf("worker should not be running before Start()")
	}

	// First start
	worker.Start()
	if !worker.IsRunning() {
		t.Errorf("worker should be running after Start()")
	}

	// Idempotent double start
	worker.Start()
	if !worker.IsRunning() {
		t.Errorf("worker should still be running after double Start()")
	}

	// Stop
	worker.Stop()
	if worker.IsRunning() {
		t.Errorf("worker should not be running after Stop()")
	}

	// Idempotent double stop
	worker.Stop()
	if worker.IsRunning() {
		t.Errorf("worker should not be running after double Stop()")
	}
}

func TestHoldCleanerWorker_RunOnce(t *testing.T) {
	repo := newMockRepository()
	facID := uuid.New()
	aliceID := uuid.New()
	bobID := uuid.New()

	now := time.Date(2026, 11, 15, 10, 0, 0, 0, time.UTC)
	pastExpiry := now.Add(-1 * time.Minute)
	futureExpiry := now.Add(4 * time.Minute)

	// Expired slot
	slot1ID := uuid.New()
	repo.slots[slot1ID] = Slot{
		ID:            slot1ID,
		FacilityID:    facID,
		StartTime:     now.Add(1 * time.Hour),
		EndTime:       now.Add(2 * time.Hour),
		Status:        SlotStatusHeld,
		HolderID:      &aliceID,
		HoldExpiresAt: &pastExpiry,
		PricePaisa:    100000,
	}

	// Unexpired slot
	slot2ID := uuid.New()
	repo.slots[slot2ID] = Slot{
		ID:            slot2ID,
		FacilityID:    facID,
		StartTime:     now.Add(2 * time.Hour),
		EndTime:       now.Add(3 * time.Hour),
		Status:        SlotStatusHeld,
		HolderID:      &bobID,
		HoldExpiresAt: &futureExpiry,
		PricePaisa:    100000,
	}

	worker := NewHoldCleanerWorkerWithClock(repo, staticClock{t: now}, CleanerConfig{
		Interval:     10 * time.Second,
		BatchTimeout: 1 * time.Second,
	}, nil)

	cleaned, err := worker.RunOnce(context.Background())
	if err != nil {
		t.Fatalf("unexpected error running cleaner: %v", err)
	}
	if cleaned != 1 {
		t.Fatalf("expected 1 slot cleaned, got %d", cleaned)
	}

	// Verify slot 1 was released to AVAILABLE
	slot1 := repo.slots[slot1ID]
	if slot1.Status != SlotStatusAvailable {
		t.Errorf("expected slot 1 to be AVAILABLE, got %s", slot1.Status)
	}
	if slot1.HolderID != nil || slot1.HoldExpiresAt != nil {
		t.Errorf("expected slot 1 holder and expiry to be nil")
	}

	// Verify slot 2 remains HELD
	slot2 := repo.slots[slot2ID]
	if slot2.Status != SlotStatusHeld {
		t.Errorf("expected slot 2 to remain HELD, got %s", slot2.Status)
	}
	if slot2.HolderID == nil || *slot2.HolderID != bobID {
		t.Errorf("expected slot 2 to remain held by Bob")
	}
}

func TestHoldCleanerWorker_BackgroundTicker(t *testing.T) {
	repo := newMockRepository()
	facID := uuid.New()
	aliceID := uuid.New()

	baseTime := time.Date(2026, 11, 15, 10, 0, 0, 0, time.UTC)
	pastExpiry := baseTime.Add(-1 * time.Minute)

	slotID := uuid.New()
	repo.slots[slotID] = Slot{
		ID:            slotID,
		FacilityID:    facID,
		StartTime:     baseTime.Add(1 * time.Hour),
		EndTime:       baseTime.Add(2 * time.Hour),
		Status:        SlotStatusHeld,
		HolderID:      &aliceID,
		HoldExpiresAt: &pastExpiry,
		PricePaisa:    100000,
	}

	// Start worker with very short 10ms interval
	worker := NewHoldCleanerWorkerWithClock(repo, staticClock{t: baseTime}, CleanerConfig{
		Interval:     10 * time.Millisecond,
		BatchTimeout: 100 * time.Millisecond,
	}, nil)

	worker.Start()
	defer worker.Stop()

	// Wait up to 250ms for ticker to fire
	success := false
	deadline := time.Now().Add(250 * time.Millisecond)
	for time.Now().Before(deadline) {
		s := repo.slot(slotID)
		if s.Status == SlotStatusAvailable {
			success = true
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	if !success {
		t.Errorf("expected background cleaner ticker to release expired hold within deadline")
	}
}

// TestHoldCleanerWorker_ConcurrentStartStopRestart hammers Start/Stop from many
// goroutines across repeated restart cycles. It must be run with -race.
// Regression test for M3 defect TE-DEF-03: Start() reassigned stopCh/doneCh
// without holding stopMu, so a concurrent Stop() could observe a stale,
// already-closed channel (data race / "close of closed channel" panic).
func TestHoldCleanerWorker_ConcurrentStartStopRestart(t *testing.T) {
	repo := newMockRepository()
	worker := NewHoldCleanerWorkerWithClock(repo, staticClock{t: time.Now()}, CleanerConfig{
		Interval:     time.Millisecond,
		BatchTimeout: 10 * time.Millisecond,
	}, nil)

	const cycles = 50
	const goroutines = 8
	for c := 0; c < cycles; c++ {
		var wg sync.WaitGroup
		for g := 0; g < goroutines; g++ {
			wg.Add(1)
			go func(g int) {
				defer wg.Done()
				if g%2 == 0 {
					worker.Start()
				} else {
					worker.Stop()
				}
			}(g)
		}
		wg.Wait()
	}

	worker.Stop()
	if worker.IsRunning() {
		t.Fatalf("expected worker to be stopped after final Stop()")
	}
}

// flakyCleanRepo injects a failure into the first `failures` cleanup sweeps
// (e.g. DB connection reset), then delegates to the real mock.
type flakyCleanRepo struct {
	*mockRepository
	mu       sync.Mutex
	failures int
	calls    int
}

func (f *flakyCleanRepo) CleanExpiredHolds(ctx context.Context, now time.Time) (int64, error) {
	f.mu.Lock()
	f.calls++
	fail := f.calls <= f.failures
	f.mu.Unlock()
	if fail {
		return 0, errors.New("injected: connection reset by peer")
	}
	return f.mockRepository.CleanExpiredHolds(ctx, now)
}

// TestHoldCleanerWorker_SurvivesSweepFailures_InjectedFailure: a transient
// database failure during a background sweep must be logged and must NOT kill
// the worker goroutine; the next tick must still release expired holds.
// (M3 concurrency robustness, injected failure scenario FI-03.)
func TestHoldCleanerWorker_SurvivesSweepFailures_InjectedFailure(t *testing.T) {
	base := newMockRepository()
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	expired := now.Add(-time.Minute)
	holder := uuid.New()
	slotID := uuid.New()
	base.slots[slotID] = Slot{ID: slotID, FacilityID: uuid.New(), StartTime: now.Add(time.Hour), EndTime: now.Add(2 * time.Hour),
		Status: SlotStatusHeld, HolderID: &holder, HoldExpiresAt: &expired, PricePaisa: 100000}

	repo := &flakyCleanRepo{mockRepository: base, failures: 3}

	var logMu sync.Mutex
	var warnings int
	logger := func(format string, args ...any) {
		logMu.Lock()
		defer logMu.Unlock()
		if strings.HasPrefix(format, "[WARN]") {
			warnings++
		}
	}

	worker := NewHoldCleanerWorkerWithClock(repo, staticClock{t: now}, CleanerConfig{Interval: 5 * time.Millisecond, BatchTimeout: 50 * time.Millisecond}, logger)
	worker.Start()
	defer worker.Stop()

	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && base.slot(slotID).Status != SlotStatusAvailable {
		time.Sleep(5 * time.Millisecond)
	}

	if got := base.slot(slotID).Status; got != SlotStatusAvailable {
		t.Fatalf("worker did not recover after injected failures: slot status %s", got)
	}
	if !worker.IsRunning() {
		t.Fatal("worker goroutine stopped after a failed sweep")
	}
	logMu.Lock()
	defer logMu.Unlock()
	if warnings < 3 {
		t.Fatalf("expected each injected failure to be logged as [WARN], got %d warnings", warnings)
	}
}
