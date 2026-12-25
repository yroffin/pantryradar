package application

import (
	"context"
	"slices"

	"github.com/yroffin/placard/internal/domain"
)

// Stocking puts the families of the reserve in the aisles of the map, from a reference layout (ADR 0028).
type Stocking struct {
	pantry *Pantry
	// sorting knows the needs of the families.
	sorting *Sorting
	aisles  domain.Aisles
	layout  domain.Layout
}

// NewStocking builds the use case.
func NewStocking(pantry *Pantry, sorting *Sorting, aisles domain.Aisles, layout domain.Layout) *Stocking {
	return &Stocking{pantry: pantry, sorting: sorting, aisles: aisles, layout: layout}
}

// Propose tells where the families of the reserve could stand. It writes nothing.
func (u *Stocking) Propose(ctx context.Context) (domain.StockProposal, error) {
	shelves, err := u.pantry.Shelves(ctx)
	if err != nil {
		return domain.StockProposal{}, err
	}
	needs, err := u.sorting.familyNeeds(ctx)
	if err != nil {
		return domain.StockProposal{}, err
	}
	aisles, err := u.aisles.List(ctx)
	if err != nil {
		return domain.StockProposal{}, err
	}
	families := make([]domain.StandingFamily, 0, len(shelves))
	for _, s := range shelves {
		families = append(families, domain.StandingFamily{Item: s.Item, Department: s.Department, Need: needs[s.Item.ID]})
	}
	return u.layout.Propose(aisles, families), nil
}

// ChosenAisle is an aisle, created when it has no ID, with the families to place in it.
type ChosenAisle struct {
	Aisle   domain.Aisle
	ItemIDs []string
}

// Stock places families of the reserve in several aisles, all or nothing. It returns the IDs of the aisles created.
func (u *Stocking) Stock(ctx context.Context, chosen []ChosenAisle) ([]string, error) {
	if len(chosen) == 0 {
		return nil, domain.Invalid("no aisle given")
	}
	shelves, err := u.pantry.Shelves(ctx)
	if err != nil {
		return nil, err
	}
	aisles, err := u.aisles.List(ctx)
	if err != nil {
		return nil, err
	}
	var added []domain.Aisle
	var change domain.AisleChange
	given := map[string]bool{}
	for _, c := range chosen {
		if len(c.ItemIDs) == 0 {
			return nil, domain.Invalid("an aisle has no family")
		}
		for _, id := range c.ItemIDs {
			i := slices.IndexFunc(shelves, func(s Shelf) bool { return s.Item.ID == id })
			if i < 0 {
				return nil, domain.ErrNotFound
			}
			if given[id] {
				return nil, domain.Invalid("a family is given twice")
			}
			if shelves[i].Aisle.ID != "" {
				return nil, domain.MovedError{Name: shelves[i].Item.Name}
			}
			given[id] = true
		}
		aisle := c.Aisle
		if aisle.ID != "" {
			i := slices.IndexFunc(aisles, func(a domain.Aisle) bool { return a.ID == aisle.ID })
			if i < 0 {
				return nil, domain.ErrNotFound
			}
			aisle = aisles[i]
		} else {
			if aisle, err = checkedAisle(aisle, slices.Concat(aisles, added)); err != nil {
				return nil, err
			}
			added = append(added, aisle)
		}
		change.Stock = append(change.Stock, domain.AisleStock{Aisle: aisle.Name, ItemIDs: c.ItemIDs})
	}
	change.Save = domain.AddAisles(aisles, added)
	if err := u.aisles.Change(ctx, change); err != nil {
		return nil, err
	}
	after, err := u.aisles.List(ctx)
	created := []string{}
	for _, a := range after {
		if slices.ContainsFunc(added, func(n domain.Aisle) bool { return n.Name == a.Name }) {
			created = append(created, a.ID)
		}
	}
	return created, err
}
