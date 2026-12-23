package application

import (
	"cmp"
	"context"
	"slices"
	"strings"

	"github.com/yroffin/placard/internal/domain"
)

// SettleList removes from the list what was bought since it was added.
type SettleList struct {
	list     domain.ShoppingList
	receipts domain.Receipts
	labels   domain.Labels
}

// NewSettleList builds the use case.
func NewSettleList(list domain.ShoppingList, receipts domain.Receipts, labels domain.Labels) *SettleList {
	return &SettleList{list: list, receipts: receipts, labels: labels}
}

// Run settles the list and returns the number of entries removed.
func (u *SettleList) Run(ctx context.Context) (int, error) {
	entries, err := u.list.List(ctx)
	if err != nil || len(entries) == 0 {
		return 0, err
	}
	h, err := loadHistory(ctx, u.receipts, u.labels)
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
	Done bool
}

// Shopping manages the shopping list and what people say about the stock.
type Shopping struct {
	items   domain.Items
	list    domain.ShoppingList
	signals domain.Signals
	clock   domain.Clock
}

// NewShopping builds the use case.
func NewShopping(items domain.Items, list domain.ShoppingList, signals domain.Signals, clock domain.Clock) *Shopping {
	return &Shopping{items: items, list: list, signals: signals, clock: clock}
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
	out := []ListedItem{}
	for _, e := range entries {
		if i := slices.IndexFunc(items, func(i domain.Item) bool { return i.ID == e.ItemID }); i >= 0 {
			out = append(out, ListedItem{Item: items[i], Done: e.Done})
		}
	}
	slices.SortFunc(out, func(a, b ListedItem) int {
		if a.Done != b.Done {
			if a.Done {
				return 1
			}
			return -1
		}
		return cmp.Compare(strings.ToLower(a.Item.Name), strings.ToLower(b.Item.Name))
	})
	return out, nil
}

// Add puts an item on the list. Adding it twice changes nothing.
func (u *Shopping) Add(ctx context.Context, itemID string) error {
	if _, err := findItem(ctx, u.items, itemID); err != nil {
		return err
	}
	entries, err := u.list.List(ctx)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(entries, func(e domain.ListEntry) bool { return e.ItemID == itemID }) {
		return nil
	}
	return u.list.Put(ctx, domain.ListEntry{ItemID: itemID, AddedAt: u.clock.Now()})
}

// AddByName puts an item on the list from its name, and says there is none left. The
// item is created when nobody has this name yet.
func (u *Shopping) AddByName(ctx context.Context, name string) error {
	item, err := itemNamed(ctx, u.items, name)
	if err != nil {
		return err
	}
	if err := u.Tell(ctx, item.ID, domain.SignalRanOut); err != nil {
		return err
	}
	return u.Add(ctx, item.ID)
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

// itemNamed finds an item by its name, whatever the case, or creates it.
func itemNamed(ctx context.Context, items domain.Items, name string) (domain.Item, error) {
	name, err := domain.CleanName(name)
	if err != nil {
		return domain.Item{}, err
	}
	all, err := items.List(ctx)
	if err != nil {
		return domain.Item{}, err
	}
	if i := slices.IndexFunc(all, func(i domain.Item) bool { return strings.EqualFold(i.Name, name) }); i >= 0 {
		return all[i], nil
	}
	return items.Save(ctx, domain.Item{Name: name, Kind: domain.KindCyclic})
}
