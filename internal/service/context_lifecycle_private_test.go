package service

import (
	"context"
	"errors"
	"example.com/mycelium-incubation-lab/internal/domain"
	"example.com/mycelium-incubation-lab/internal/store"
	"testing"
)

func contextApp(t *testing.T) (*Service, *store.MemoryStore) {
	t.Helper()
	st := store.NewMemoryStore(domain.DefaultChambers())
	return New(st, nil), st
}

func assignedWithObservation(t *testing.T, app *Service, id string) {
	t.Helper()
	ctx := context.Background()
	if _, err := app.RegisterWithID(ctx, id, RegisterInput{Species: "oyster", Protocol: "fast"}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.AssignCulture(ctx, id, AssignInput{ChamberID: "chamber-a"}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.RecordObservation(ctx, id, ObserveInput{Cycle: 1, Coverage: 80, Moisture: domain.MoistureBalanced, Note: "ready"}); err != nil {
		t.Fatal(err)
	}
}

func cancelledContext() context.Context {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	return ctx
}

func TestCancelledAdvanceRequestDoesNotEnterScheduler(t *testing.T) {
	app, _ := contextApp(t)
	assignedWithObservation(t, app, "cancel-request")
	err := app.RequestAdvance(cancelledContext(), "cancel-request")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled request returned %v, want context.Canceled", err)
	}
	if app.SchedulerPending("cancel-request") {
		t.Fatal("cancelled request was retained by scheduler")
	}
}

func TestCancelledFlushDoesNotConsumeOrAdvanceQueuedWork(t *testing.T) {
	app, st := contextApp(t)
	assignedWithObservation(t, app, "cancel-flush")
	if err := app.RequestAdvance(context.Background(), "cancel-flush"); err != nil {
		t.Fatal(err)
	}
	err := app.FlushAdvanceRequests(cancelledContext())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled flush returned %v, want context.Canceled", err)
	}
	if !app.SchedulerPending("cancel-flush") {
		t.Fatal("cancelled flush consumed queued work")
	}
	culture, err := st.Culture(context.Background(), "cancel-flush")
	if err != nil {
		t.Fatal(err)
	}
	if culture.CurrentCycle != 0 {
		t.Fatalf("cancelled flush advanced culture: %#v", culture)
	}
}

func TestCancelledDirectAdvanceDoesNotCommitLifecycleState(t *testing.T) {
	app, st := contextApp(t)
	assignedWithObservation(t, app, "cancel-direct")
	_, err := app.AdvanceCycle(cancelledContext(), "cancel-direct")
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled advance returned %v, want context.Canceled", err)
	}
	culture, err := st.Culture(context.Background(), "cancel-direct")
	if err != nil {
		t.Fatal(err)
	}
	if culture.CurrentCycle != 0 || culture.State != domain.CultureIncubating {
		t.Fatalf("cancelled advance committed lifecycle state: %#v", culture)
	}
}
