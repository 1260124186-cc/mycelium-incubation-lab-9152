package service

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
	"example.com/mycelium-incubation-lab/internal/store"
	"testing"
)

func schedulerApp(t *testing.T) (*Service, *store.MemoryStore) {
	t.Helper()
	st := store.NewMemoryStore(domain.DefaultChambers())
	return New(st, nil), st
}

func prepareCycleOne(t *testing.T, app *Service, id string) {
	t.Helper()
	ctx := context.Background()
	if _, err := app.RegisterWithID(ctx, id, RegisterInput{Species: "shiitake", Protocol: "fast"}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.AssignCulture(ctx, id, AssignInput{ChamberID: "chamber-a"}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.RecordObservation(ctx, id, ObserveInput{Cycle: 1, Coverage: 84, Moisture: domain.MoistureBalanced, Note: "stable"}); err != nil {
		t.Fatal(err)
	}
}

func finishCycleTwo(t *testing.T, app *Service, id string) {
	t.Helper()
	ctx := context.Background()
	if _, err := app.RecordObservation(ctx, id, ObserveInput{Cycle: 2, Coverage: 84, Moisture: domain.MoistureBalanced, Note: "stable"}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.AdvanceCycle(ctx, id); err != nil {
		t.Fatal(err)
	}
}

func TestRepeatedAdvanceRequestsCoalesce(t *testing.T) {
	app, st := schedulerApp(t)
	ctx := context.Background()
	prepareCycleOne(t, app, "culture-queue")
	if err := app.RequestAdvance(ctx, "culture-queue"); err != nil {
		t.Fatal(err)
	}
	if err := app.RequestAdvance(ctx, "culture-queue"); err != nil {
		t.Fatal(err)
	}
	if err := app.FlushAdvanceRequests(ctx); err != nil {
		t.Fatalf("duplicate queued requests must be harmless: %v", err)
	}
	culture, err := st.Culture(ctx, "culture-queue")
	if err != nil {
		t.Fatal(err)
	}
	if culture.CurrentCycle != 1 || culture.State != domain.CultureIncubating {
		t.Fatalf("duplicate request advanced more than once: %#v", culture)
	}
}

func TestManualAdvanceClearsQueuedRequest(t *testing.T) {
	app, st := schedulerApp(t)
	ctx := context.Background()
	prepareCycleOne(t, app, "culture-manual")
	if err := app.RequestAdvance(ctx, "culture-manual"); err != nil {
		t.Fatal(err)
	}
	if _, err := app.AdvanceCycle(ctx, "culture-manual"); err != nil {
		t.Fatal(err)
	}
	if _, err := app.RecordObservation(ctx, "culture-manual", ObserveInput{Cycle: 2, Coverage: 84, Moisture: domain.MoistureBalanced, Note: "stable"}); err != nil {
		t.Fatal(err)
	}
	if err := app.FlushAdvanceRequests(ctx); err != nil {
		t.Fatalf("manual advance must cancel stale request: %v", err)
	}
	culture, err := st.Culture(ctx, "culture-manual")
	if err != nil {
		t.Fatal(err)
	}
	if culture.CurrentCycle != 1 || culture.State != domain.CultureIncubating {
		t.Fatalf("stale request caused an unexpected second advance: %#v", culture)
	}
}

func TestTerminalCultureCannotQueueAdvance(t *testing.T) {
	app, st := schedulerApp(t)
	ctx := context.Background()
	prepareCycleOne(t, app, "culture-terminal")
	if _, err := app.AdvanceCycle(ctx, "culture-terminal"); err != nil {
		t.Fatal(err)
	}
	finishCycleTwo(t, app, "culture-terminal")
	culture, err := st.Culture(ctx, "culture-terminal")
	if err != nil {
		t.Fatal(err)
	}
	if culture.State != domain.CultureReady {
		t.Fatalf("setup did not reach terminal state: %#v", culture)
	}
	if err := app.RequestAdvance(ctx, "culture-terminal"); err == nil {
		t.Fatal("terminal culture must not accept another advance request")
	}
	if app.SchedulerPending("culture-terminal") {
		t.Fatal("rejected terminal request must not remain pending")
	}
}
