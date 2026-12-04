//go:build integration

package seed_test

import (
	"context"
	"testing"
	"time"

	"giki-sports-backend/internal/seed"
)

func TestSeedCampus_FirstAndRepeatedExecution(t *testing.T) {
	pool, cleanup := setupDisposableDB(t, true)
	defer cleanup()

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	// Expected counts are derived from the fixture catalogue itself rather than
	// hard-coded literals, so adding a facility or schedule does not silently
	// invalidate this test (M3 defect TE-DEF-02: stale magic numbers 8/50).
	fixtures := seed.CampusFacilityFixtures()
	wantFacilities := len(fixtures)
	wantSchedules := 0
	for _, f := range fixtures {
		wantSchedules += len(f.Schedules)
	}

	// Initial execution: must insert every campus facility and its schedules
	summary1, err := seed.ApplyCampus(ctx, pool)
	if err != nil {
		t.Fatalf("first ApplyCampus failed: %v", err)
	}

	if summary1.FacilitiesInserted != wantFacilities {
		t.Errorf("expected %d facilities inserted, got %d", wantFacilities, summary1.FacilitiesInserted)
	}
	if summary1.FacilitiesSkipped != 0 {
		t.Errorf("expected 0 facilities skipped on first run, got %d", summary1.FacilitiesSkipped)
	}
	if summary1.SchedulesInserted != wantSchedules {
		t.Errorf("expected %d schedules inserted, got %d", wantSchedules, summary1.SchedulesInserted)
	}

	// Repeated execution: idempotency check (all skipped, 0 inserted)
	summary2, err := seed.ApplyCampus(ctx, pool)
	if err != nil {
		t.Fatalf("repeated ApplyCampus failed: %v", err)
	}

	if summary2.FacilitiesInserted != 0 {
		t.Errorf("expected 0 facilities inserted on second run, got %d", summary2.FacilitiesInserted)
	}
	if summary2.FacilitiesSkipped != wantFacilities {
		t.Errorf("expected %d facilities skipped on second run, got %d", wantFacilities, summary2.FacilitiesSkipped)
	}
	if summary2.SchedulesInserted != 0 {
		t.Errorf("expected 0 schedules inserted on second run, got %d", summary2.SchedulesInserted)
	}
	if summary2.SchedulesSkipped != wantSchedules {
		t.Errorf("expected %d schedules skipped on second run, got %d", wantSchedules, summary2.SchedulesSkipped)
	}
}
