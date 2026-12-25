package pocketbase

import (
	"testing"

	"github.com/yroffin/placard/internal/domain"
)

func TestTheMapIsStored(t *testing.T) {
	app := newApp(t)
	aisles, items, products := Aisles{App: app}, Items{App: app}, Products{App: app}
	butter, err := items.Save(ctx, domain.Item{Name: "beurre", Kind: domain.KindCyclic})
	must(t, err)
	must(t, aisles.Change(ctx, domain.AisleChange{Save: []domain.Aisle{{Name: "eaux", Column: 1}}}))
	must(t, aisles.Change(ctx, domain.AisleChange{Save: []domain.Aisle{{Name: "frais"}}, ItemIDs: []string{butter.ID}}))
	drawn, err := aisles.List(ctx)
	must(t, err)
	if len(drawn) != 2 || drawn[0].Name != "frais" || drawn[1].Column != 1 {
		t.Fatalf("got %+v", drawn)
	}
	fresh, water := drawn[0], drawn[1]
	placed := func() string {
		t.Helper()
		all, err := items.List(ctx)
		must(t, err)
		return all[0].AisleID
	}
	if placed() != fresh.ID {
		t.Error("the family goes in the aisle created with it")
	}

	// All or nothing: the name is taken, so the family does not move.
	fresh.Name = "eaux"
	if err := aisles.Change(ctx, domain.AisleChange{Save: []domain.Aisle{fresh}, ItemIDs: []string{butter.ID}, Into: water.ID}); err == nil {
		t.Error("two aisles cannot share a name")
	}
	if err := aisles.Change(ctx, domain.AisleChange{ItemIDs: []string{butter.ID, "ghost"}, Into: water.ID}); err == nil || placed() != fresh.ID {
		t.Error("half a move was kept")
	}
	must(t, aisles.Change(ctx, domain.AisleChange{Delete: fresh.ID}))
	if placed() != "" {
		t.Error("the family outlives its aisle")
	}

	soft, err := products.Save(ctx, domain.Product{Name: "beurre doux", ItemID: butter.ID})
	must(t, err)
	spread, err := products.Move(ctx, domain.ProductMove{Product: soft, Emptied: butter.ID,
		Family: domain.Item{Name: "à tartiner", Kind: domain.KindCyclic, AisleID: water.ID}})
	must(t, err)
	all, err := items.List(ctx)
	must(t, err)
	moved, err := products.List(ctx)
	must(t, err)
	if len(all) != 1 || all[0].ID != spread.ID || placed() != water.ID || moved[0].ItemID != spread.ID {
		t.Errorf("got %+v, %+v", all, moved)
	}
}
