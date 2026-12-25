package application

import (
	"context"
	"slices"

	"github.com/yroffin/placard/internal/domain"
)

// Arranging draws the map of the shop: its aisles, the families in them, the products in those.
type Arranging struct {
	aisles   domain.Aisles
	items    domain.Items
	products domain.Products
	all      domain.Arrangement
	// sorting knows which families nothing uses any more.
	sorting *Sorting
	settle  *SettleList
}

// NewArranging builds the use case.
func NewArranging(aisles domain.Aisles, items domain.Items, products domain.Products, all domain.Arrangement,
	sorting *Sorting, settle *SettleList) *Arranging {
	return &Arranging{aisles: aisles, items: items, products: products, all: all, sorting: sorting, settle: settle}
}

// Reset forgets every link made on the receipts, to start again: all their labels are to sort.
func (u *Arranging) Reset(ctx context.Context) error { return u.all.Clear(ctx) }

// Aisles returns the aisles, by column then rank.
func (u *Arranging) Aisles(ctx context.Context) ([]domain.Aisle, error) { return u.aisles.List(ctx) }

// Place puts families in an aisle, or back in the reserve when its ID is "".
func (u *Arranging) Place(ctx context.Context, itemIDs []string, aisleID string) error {
	if len(itemIDs) == 0 {
		return domain.Invalid("no family given")
	}
	if aisleID != "" {
		if _, err := u.aisle(ctx, aisleID); err != nil {
			return err
		}
	}
	if err := u.checkItems(ctx, itemIDs); err != nil {
		return err
	}
	return u.aisles.Change(ctx, domain.AisleChange{ItemIDs: itemIDs, Into: aisleID})
}

// Create adds an aisle at its place, with these families, if any. It returns the aisle.
func (u *Arranging) Create(ctx context.Context, aisle domain.Aisle, itemIDs []string) (domain.Aisle, error) {
	aisle.ID = ""
	if err := u.checkItems(ctx, itemIDs); err != nil {
		return aisle, err
	}
	all, name, err := u.arranged(ctx, aisle)
	if err != nil {
		return aisle, err
	}
	if err := u.aisles.Change(ctx, domain.AisleChange{Save: all, ItemIDs: itemIDs}); err != nil {
		return aisle, err
	}
	all, err = u.aisles.List(ctx)
	if err != nil {
		return aisle, err
	}
	for _, a := range all {
		if a.Name == name {
			return a, nil
		}
	}
	return aisle, domain.ErrNotFound
}

// Update renames an aisle and puts it at its place.
func (u *Arranging) Update(ctx context.Context, aisle domain.Aisle) error {
	if _, err := u.aisle(ctx, aisle.ID); err != nil {
		return err
	}
	all, _, err := u.arranged(ctx, aisle)
	if err != nil {
		return err
	}
	return u.aisles.Change(ctx, domain.AisleChange{Save: all})
}

// Delete removes an aisle where nobody placed a family. Those only there by the name of their
// department go back to the reserve.
func (u *Arranging) Delete(ctx context.Context, id string) error {
	if _, err := u.aisle(ctx, id); err != nil {
		return err
	}
	items, err := u.items.List(ctx)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(items, func(i domain.Item) bool { return i.AisleID == id }) {
		return domain.Invalid("the aisle is not empty")
	}
	all, err := u.aisles.List(ctx)
	if err != nil {
		return err
	}
	return u.aisles.Change(ctx, domain.AisleChange{Save: domain.RemoveAisle(all, id), Delete: id})
}

// Join puts a product in a family already there.
func (u *Arranging) Join(ctx context.Context, productID, itemID string) (domain.Item, error) {
	item, err := findItem(ctx, u.items, itemID)
	if err != nil {
		return item, err
	}
	return u.move(ctx, productID, item)
}

// Split puts a product in a new family, standing in this aisle, or in the reserve when it is "".
func (u *Arranging) Split(ctx context.Context, productID, family, aisleID string) (domain.Item, error) {
	name, err := domain.CleanName(family)
	if err != nil {
		return domain.Item{}, err
	}
	if aisleID != "" {
		if _, err := u.aisle(ctx, aisleID); err != nil {
			return domain.Item{}, err
		}
	}
	items, err := u.items.List(ctx)
	if err != nil {
		return domain.Item{}, err
	}
	for _, i := range items {
		if domain.SameName(i.Name, name) {
			return domain.Item{}, domain.TakenError{Name: i.Name}
		}
	}
	return u.move(ctx, productID, domain.Item{Name: name, Kind: domain.KindCyclic, AisleID: aisleID})
}

// RenameProduct changes the name of a product. Everything else stays with it: only its quantity, read
// in the name, may change the stock.
func (u *Arranging) RenameProduct(ctx context.Context, id, name string) error {
	name, err := domain.CleanName(name)
	if err != nil {
		return err
	}
	products, err := u.products.List(ctx)
	if err != nil {
		return err
	}
	at := slices.IndexFunc(products, func(p domain.Product) bool { return p.ID == id })
	if at < 0 {
		return domain.ErrNotFound
	}
	for _, p := range products {
		if p.ID != id && domain.SameName(p.Name, name) {
			return domain.TakenError{Name: p.Name}
		}
	}
	product := products[at]
	product.Name = name
	_, err = u.products.Save(ctx, product)
	return err
}

func (u *Arranging) move(ctx context.Context, productID string, family domain.Item) (domain.Item, error) {
	products, err := u.products.List(ctx)
	if err != nil {
		return family, err
	}
	i := slices.IndexFunc(products, func(p domain.Product) bool { return p.ID == productID })
	if i < 0 {
		return family, domain.ErrNotFound
	}
	if products[i].ItemID == family.ID {
		return family, nil
	}
	emptied, err := u.sorting.emptied(ctx, []string{productID})
	if err != nil {
		return family, err
	}
	move := domain.ProductMove{Product: products[i], Family: family}
	if len(emptied) > 0 {
		move.Emptied = emptied[0]
	}
	if family, err = u.products.Move(ctx, move); err != nil {
		return family, err
	}
	// The family may be on the list, and the product bought since.
	_, err = u.settle.Run(ctx)
	return family, err
}

// arranged checks an aisle and returns every aisle with this one at its place, and its clean name.
func (u *Arranging) arranged(ctx context.Context, aisle domain.Aisle) ([]domain.Aisle, string, error) {
	all, err := u.aisles.List(ctx)
	if err != nil {
		return nil, "", err
	}
	if aisle, err = checkedAisle(aisle, all); err != nil {
		return nil, "", err
	}
	return domain.PlaceAisle(all, aisle), aisle.Name, nil
}

// checkedAisle cleans the name of an aisle. It refuses that of another one, and a place out of the map.
func checkedAisle(aisle domain.Aisle, all []domain.Aisle) (domain.Aisle, error) {
	name, err := domain.CleanName(aisle.Name)
	if err != nil {
		return aisle, err
	}
	aisle.Name = name
	if aisle.Column < 0 || aisle.Column > domain.MaxColumn {
		return aisle, domain.Invalid("the column must be between 0 and 99")
	}
	for _, a := range all {
		if (a.ID == "" || a.ID != aisle.ID) && domain.SameName(a.Name, name) {
			return aisle, domain.TakenError{Name: a.Name}
		}
	}
	return aisle, nil
}

func (u *Arranging) aisle(ctx context.Context, id string) (domain.Aisle, error) {
	all, err := u.aisles.List(ctx)
	if err != nil {
		return domain.Aisle{}, err
	}
	i := slices.IndexFunc(all, func(a domain.Aisle) bool { return a.ID == id })
	if i < 0 {
		return domain.Aisle{}, domain.ErrNotFound
	}
	return all[i], nil
}

func (u *Arranging) checkItems(ctx context.Context, ids []string) error {
	items, err := u.items.List(ctx)
	if err != nil {
		return err
	}
	for _, id := range ids {
		if !slices.ContainsFunc(items, func(i domain.Item) bool { return i.ID == id }) {
			return domain.ErrNotFound
		}
	}
	return nil
}
