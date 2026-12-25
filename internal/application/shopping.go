package application

import (
	"cmp"
	"context"
	"slices"

	"github.com/yroffin/placard/internal/domain"
)

// SettleList removes from the list what was bought since it was added.
type SettleList struct {
	list      domain.ShoppingList
	purchases Purchases
}

// NewSettleList builds the use case.
func NewSettleList(list domain.ShoppingList, purchases Purchases) *SettleList {
	return &SettleList{list: list, purchases: purchases}
}

// Run settles the list and returns the number of entries removed.
func (u *SettleList) Run(ctx context.Context) (int, error) {
	entries, err := u.list.List(ctx)
	if err != nil || len(entries) == 0 {
		return 0, err
	}
	h, err := u.purchases.load(ctx)
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, e := range entries {
		if slices.ContainsFunc(h.byItem[e.ItemID], func(l boughtLine) bool { return e.BoughtBy(l.At) }) {
			if err := u.list.Remove(ctx, e.ItemID); err != nil {
				return removed, err
			}
			removed++
		}
	}
	return removed, nil
}

// ListedItem is an entry of the list with its item.
type ListedItem struct {
	Item domain.Item
	// Product is the name of the product asked for, else of the usual one. It may be "".
	Product string
	Done    bool
}

// Shopping manages the shopping list and what people say about the stock.
type Shopping struct {
	purchases Purchases
	items     domain.Items
	list      domain.ShoppingList
	signals   domain.Signals
	clock     domain.Clock
}

// NewShopping builds the use case.
func NewShopping(purchases Purchases, items domain.Items, list domain.ShoppingList, signals domain.Signals,
	clock domain.Clock) *Shopping {
	return &Shopping{purchases: purchases, items: items, list: list, signals: signals, clock: clock}
}

// List returns the shopping list: to buy first, then by name.
func (u *Shopping) List(ctx context.Context) ([]ListedItem, error) {
	entries, err := u.list.List(ctx)
	if err != nil {
		return nil, err
	}
	items, err := u.items.List(ctx)
	if err != nil {
		return nil, err
	}
	h, err := u.purchases.load(ctx)
	if err != nil {
		return nil, err
	}
	out := []ListedItem{}
	for _, e := range entries {
		if i := slices.IndexFunc(items, func(i domain.Item) bool { return i.ID == e.ItemID }); i >= 0 {
			// A product moved to another family is no longer the one to buy here.
			product := h.productOf(e.ItemID, e.ProductID)
			if product == "" {
				product = h.productName(domain.UsualProduct(h.lines(e.ItemID, u.clock.Location())))
			}
			out = append(out, ListedItem{Item: items[i], Product: product, Done: e.Done})
		}
	}
	slices.SortFunc(out, func(a, b ListedItem) int {
		if a.Done != b.Done {
			if a.Done {
				return 1
			}
			return -1
		}
		return cmp.Compare(domain.Fold(a.Item.Name), domain.Fold(b.Item.Name))
	})
	return out, nil
}

// Add puts an item on the list, asking for one of its products, or for the usual one when
// productID is "". An item already there keeps its entry: only the product asked for changes,
// when one is given.
func (u *Shopping) Add(ctx context.Context, itemID, productID string) error {
	if _, err := findItem(ctx, u.items, itemID); err != nil {
		return err
	}
	if productID != "" {
		products, err := u.purchases.Products.List(ctx)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(products, func(p domain.Product) bool { return p.ID == productID })
		if i < 0 {
			return domain.ErrNotFound
		}
		if products[i].ItemID != itemID {
			return domain.Invalid("the product belongs to another item")
		}
	}
	entries, err := u.list.List(ctx)
	if err != nil {
		return err
	}
	entry := domain.ListEntry{ItemID: itemID, AddedAt: u.clock.Now()}
	if i := slices.IndexFunc(entries, func(e domain.ListEntry) bool { return e.ItemID == itemID }); i >= 0 {
		if productID == "" || productID == entries[i].ProductID {
			return nil
		}
		entry = entries[i]
	}
	entry.ProductID = productID
	return u.list.Put(ctx, entry)
}

// AddByName puts an item on the list from its name, and says there is none left. The name
// may be that of a product: its item goes on the list, which remembers the product. The item
// is created when nobody has this name yet.
func (u *Shopping) AddByName(ctx context.Context, name string) error {
	itemID, productID, err := u.named(ctx, name)
	if err != nil {
		return err
	}
	if err := u.Tell(ctx, itemID, domain.SignalRanOut); err != nil {
		return err
	}
	return u.Add(ctx, itemID, productID)
}

// named finds an item, else a product, else creates an item.
func (u *Shopping) named(ctx context.Context, name string) (itemID, productID string, err error) {
	items, err := u.items.List(ctx)
	if err != nil {
		return "", "", err
	}
	if !slices.ContainsFunc(items, func(i domain.Item) bool { return domain.SameName(i.Name, name) }) {
		products, err := u.purchases.Products.List(ctx)
		if err != nil {
			return "", "", err
		}
		if i := slices.IndexFunc(products, func(p domain.Product) bool { return domain.SameName(p.Name, name) }); i >= 0 {
			return products[i].ItemID, products[i].ID, nil
		}
	}
	item, err := itemNamed(ctx, u.items, name)
	return item.ID, "", err
}

// SetDone checks or unchecks an entry.
func (u *Shopping) SetDone(ctx context.Context, itemID string, done bool) error {
	entries, err := u.list.List(ctx)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(entries, func(e domain.ListEntry) bool { return e.ItemID == itemID })
	if i < 0 {
		return domain.ErrNotFound
	}
	entries[i].Done = done
	return u.list.Put(ctx, entries[i])
}

// Remove takes an item off the list.
func (u *Shopping) Remove(ctx context.Context, itemID string) error {
	return u.list.Remove(ctx, itemID)
}

// Tell records what a person says about the stock of an item. An item bought
// elsewhere leaves the list.
func (u *Shopping) Tell(ctx context.Context, itemID string, kind domain.SignalKind) error {
	if !kind.Valid() {
		return domain.Invalid("unknown signal")
	}
	if _, err := findItem(ctx, u.items, itemID); err != nil {
		return err
	}
	if err := u.signals.Add(ctx, domain.Signal{ItemID: itemID, Kind: kind, At: u.clock.Now()}); err != nil {
		return err
	}
	if kind == domain.SignalBoughtElsewhere {
		return u.list.Remove(ctx, itemID)
	}
	return nil
}

func findItem(ctx context.Context, items domain.Items, id string) (domain.Item, error) {
	all, err := items.List(ctx)
	if err != nil {
		return domain.Item{}, err
	}
	i := slices.IndexFunc(all, func(i domain.Item) bool { return i.ID == id })
	if i < 0 {
		return domain.Item{}, domain.ErrNotFound
	}
	return all[i], nil
}

// itemNamed finds an item by its name, whatever the case and the accents, or creates it.
func itemNamed(ctx context.Context, items domain.Items, name string) (domain.Item, error) {
	name, err := domain.CleanName(name)
	if err != nil {
		return domain.Item{}, err
	}
	all, err := items.List(ctx)
	if err != nil {
		return domain.Item{}, err
	}
	if i := slices.IndexFunc(all, func(i domain.Item) bool { return domain.SameName(i.Name, name) }); i >= 0 {
		return all[i], nil
	}
	return items.Save(ctx, domain.Item{Name: name, Kind: domain.KindCyclic})
}
