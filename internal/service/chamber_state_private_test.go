package service

import (
	"context"
	"example.com/mycelium-incubation-lab/internal/domain"
	"example.com/mycelium-incubation-lab/internal/store"
	"testing"
)

func chamberStateApp(t *testing.T) (*Service, *store.MemoryStore) {
	t.Helper()
	st := store.NewMemoryStore(domain.DefaultChambers())
	return New(st, nil), st
}

func registerFast(t *testing.T, app *Service, id string) {
	t.Helper()
	if _, err := app.RegisterWithID(context.Background(), id, RegisterInput{Species: "shiitake", Protocol: "fast"}); err != nil {
		t.Fatal(err)
	}
}

func TestRejectedAssignmentDoesNotConsumeChamber(t *testing.T) {
	app, st := chamberStateApp(t)
	registerFast(t, app, "culture-assignment")
	if _, err := app.AssignCulture(context.Background(), "culture-assignment", AssignInput{ChamberID: "chamber-c"}); err == nil {
		t.Fatal("maintenance chamber assignment must be rejected")
	}
	culture, err := st.Culture(context.Background(), "culture-assignment")
	if err != nil {
		t.Fatal(err)
	}
	if culture.State != domain.CultureRegistered || culture.ChamberID != "" {
		t.Fatalf("rejected assignment changed culture: %#v", culture)
	}
	chamber, err := st.Chamber(context.Background(), "chamber-c")
	if err != nil {
		t.Fatal(err)
	}
	if chamber.Occupied != 0 {
		t.Fatalf("rejected assignment consumed capacity: %#v", chamber)
	}
}

func TestRejectedMoveRetainsSourceReservation(t *testing.T) {
	app, st := chamberStateApp(t)
	registerFast(t, app, "culture-move")
	ctx := context.Background()
	if _, err := app.AssignCulture(ctx, "culture-move", AssignInput{ChamberID: "chamber-a"}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.MoveCulture(ctx, "culture-move", AssignInput{ChamberID: "chamber-c"}); err == nil {
		t.Fatal("move into maintenance chamber must be rejected")
	}
	culture, err := st.Culture(ctx, "culture-move")
	if err != nil {
		t.Fatal(err)
	}
	if culture.ChamberID != "chamber-a" {
		t.Fatalf("rejected move relocated culture: %#v", culture)
	}
	source, err := st.Chamber(ctx, "chamber-a")
	if err != nil {
		t.Fatal(err)
	}
	destination, err := st.Chamber(ctx, "chamber-c")
	if err != nil {
		t.Fatal(err)
	}
	if source.Occupied != 1 || destination.Occupied != 0 {
		t.Fatalf("rejected move corrupted occupancy: source=%#v destination=%#v", source, destination)
	}
}

func TestRejectedMoveToFullChamberDoesNotFreeSource(t *testing.T) {
	app, st := chamberStateApp(t)
	ctx := context.Background()
	for _, id := range []string{"culture-full-target", "culture-filler-1", "culture-filler-2"} {
		if _, err := app.RegisterWithID(ctx, id, RegisterInput{Species: "shiitake", Protocol: "standard"}); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := app.AssignCulture(ctx, "culture-full-target", AssignInput{ChamberID: "chamber-a"}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.AssignCulture(ctx, "culture-filler-1", AssignInput{ChamberID: "chamber-b"}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.AssignCulture(ctx, "culture-filler-2", AssignInput{ChamberID: "chamber-b"}); err != nil {
		t.Fatal(err)
	}
	if _, err := app.MoveCulture(ctx, "culture-full-target", AssignInput{ChamberID: "chamber-b"}); err == nil {
		t.Fatal("move into full chamber must be rejected")
	}
	culture, err := st.Culture(ctx, "culture-full-target")
	if err != nil {
		t.Fatal(err)
	}
	source, err := st.Chamber(ctx, "chamber-a")
	if err != nil {
		t.Fatal(err)
	}
	target, err := st.Chamber(ctx, "chamber-b")
	if err != nil {
		t.Fatal(err)
	}
	if culture.ChamberID != "chamber-a" || source.Occupied != 1 || target.Occupied != 2 {
		t.Fatalf("rejected full move corrupted state: culture=%#v source=%#v target=%#v", culture, source, target)
	}
}
