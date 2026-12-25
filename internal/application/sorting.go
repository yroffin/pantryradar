package application

import (
	"cmp"
	"context"
	"maps"
	"slices"

	"github.com/yroffin/placard/internal/domain"
)

// Sorting links the labels printed on receipts to the products of the household, and the
// products to its items.
type Sorting struct {
	purchases Purchases
	items     domain.Items
	signals   domain.Signals
	list      domain.ShoppingList
	settle    *SettleList
	needs     domain.Needs
}

// NewSorting builds the use case.
func NewSorting(purchases Purchases, items domain.Items, signals domain.Signals, list domain.ShoppingList,
	settle *SettleList, needs domain.Needs) *Sorting {
	return &Sorting{purchases: purchases, items: items, signals: signals, list: list, settle: settle, needs: needs}
}

// Unsorted is a label waiting for its names, with those proposed.
type Unsorted struct {
	domain.LabelUse
	domain.Suggestion
}

// Unsorted returns the labels linked to no product yet, the most bought first.
func (u *Sorting) Unsorted(ctx context.Context) ([]Unsorted, error) {
	h, err := u.purchases.load(ctx)
	if err != nil {
		return nil, err
	}
	items, err := u.items.List(ctx)
	if err != nil {
		return nil, err
	}
	uses := labelUses(h)
	catalog := u.catalog(h, items, uses)
	out := []Unsorted{}
	for _, use := range uses {
		if _, done := h.labels[use.Label]; !done {
			slices.Sort(use.Retailers)
			mayBeCut := slices.ContainsFunc(use.Retailers, func(r domain.Retailer) bool { return r.MayCut(use.Label) })
			out = append(out, Unsorted{LabelUse: *use, Suggestion: catalog.Suggest(domain.WithoutBrand(use.Label, use.Retailers), use.Department, mayBeCut)})
		}
	}
	slices.SortFunc(out, func(a, b Unsorted) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Label, b.Label))
	})
	// The department may give two needs to one new product, sold by two shops: a batch gives it one family.
	families := map[string]domain.Suggestion{}
	for i, l := range out {
		product := domain.Fold(l.Product)
		if first, twin := families[product]; twin {
			out[i].Family, out[i].FamilyToCheck = first.Family, first.FamilyToCheck
		} else if l.Product != "" && l.Family != "" {
			families[product] = l.Suggestion
		}
	}
	return out, nil
}

// labelUses gathers the lines of the receipts by label.
func labelUses(h *history) map[string]*domain.LabelUse {
	uses := map[string]*domain.LabelUse{}
	for _, r := range h.receipts {
		for _, l := range r.Lines {
			use, ok := uses[l.Label]
			if !ok {
				use = &domain.LabelUse{Label: l.Label}
				uses[l.Label] = use
			}
			use.Count++
			use.Department, use.Last = l.Department, r.PurchasedAt
			if r.Retailer != "" && !slices.Contains(use.Retailers, r.Retailer) {
				use.Retailers = append(use.Retailers, r.Retailer)
			}
		}
	}
	return uses
}

// catalog is what the household has named so far.
func (u *Sorting) catalog(h *history, items []domain.Item, uses map[string]*domain.LabelUse) domain.Catalog {
	var sorted []domain.SortedLabel
	for _, label := range slices.Sorted(maps.Keys(h.labels)) {
		if id := h.labels[label]; id != "" {
			department, text := "", label
			if use, ok := uses[label]; ok {
				department, text = use.Department, domain.WithoutBrand(label, use.Retailers)
			}
			sorted = append(sorted, domain.SortedLabel{Label: text, Department: department, ProductID: id})
		}
	}
	return domain.NewCatalog(h.products, items, sorted, u.needs)
}

// familyNeeds gives the need of each family, by its ID, "" when it is not known.
func (u *Sorting) familyNeeds(ctx context.Context) (map[string]string, error) {
	h, err := u.purchases.load(ctx)
	if err != nil {
		return nil, err
	}
	items, err := u.items.List(ctx)
	if err != nil {
		return nil, err
	}
	catalog, out := u.catalog(h, items, labelUses(h)), map[string]string{}
	for _, i := range items {
		out[i.ID] = catalog.NeedOf(i)
	}
	return out, nil
}

// Ignored returns the labels set aside, by name.
func (u *Sorting) Ignored(ctx context.Context) ([]string, error) {
	links, err := u.purchases.Labels.List(ctx)
	out := []string{}
	for label, productID := range links {
		if productID == "" {
			out = append(out, label)
		}
	}
	slices.Sort(out)
	return out, err
}

// Assign links a label to the product of this name, created when needed in the item of this
// name. A product already there keeps its item. It may correct an earlier choice.
func (u *Sorting) Assign(ctx context.Context, label, productName, itemName string) (domain.Product, error) {
	if err := u.checkLabels(ctx, label); err != nil {
		return domain.Product{}, err
	}
	product, err := u.productNamed(ctx, productName, itemName)
	if err != nil {
		return domain.Product{}, err
	}
	if err := u.link(ctx, label, product.ID); err != nil {
		return domain.Product{}, err
	}
	_, err = u.settle.Run(ctx)
	return product, err
}

// LabelNames is a label with the names chosen for it.
type LabelNames struct{ Label, Product, Family string }

// AssignAll sorts labels at once, all or nothing. Unlike Assign, it never corrects an earlier
// choice. A refusal is a LabelError.
func (u *Sorting) AssignAll(ctx context.Context, batch []LabelNames) error {
	if len(batch) == 0 {
		return domain.Invalid("no label to sort")
	}
	placements, err := u.place(ctx, batch)
	if err != nil {
		return err
	}
	if err := u.purchases.Labels.AssignAll(ctx, placements); err != nil {
		return err
	}
	_, err = u.settle.Run(ctx)
	return err
}

// place finds the products and families already there, and refuses what cannot be sorted.
func (u *Sorting) place(ctx context.Context, batch []LabelNames) ([]domain.Placement, error) {
	h, err := u.purchases.load(ctx)
	if err != nil {
		return nil, err
	}
	items, err := u.items.List(ctx)
	if err != nil {
		return nil, err
	}
	printed, given := map[string]bool{}, map[string]bool{}
	for _, r := range h.receipts {
		for _, l := range r.Lines {
			printed[l.Label] = true
		}
	}
	created := map[string]string{} // the family of each new product
	var out []domain.Placement
	for _, row := range batch {
		refused := func(why domain.Refusal) error { return domain.LabelError{Label: row.Label, Reason: why} }
		if _, sorted := h.labels[row.Label]; sorted || given[row.Label] {
			return nil, refused(domain.RefusedSorted)
		}
		if !printed[row.Label] {
			return nil, refused(domain.RefusedUnknown)
		}
		given[row.Label] = true
		name, err := domain.CleanName(row.Product)
		if err != nil {
			return nil, refused(domain.RefusedName)
		}
		if i := slices.IndexFunc(h.products, func(p domain.Product) bool { return domain.SameName(p.Name, name) }); i >= 0 {
			out = append(out, domain.Placement{Label: row.Label, Product: h.products[i]})
			continue
		}
		family, err := domain.CleanName(row.Family)
		if err != nil {
			return nil, refused(domain.RefusedName)
		}
		key := domain.Fold(name)
		if before, twin := created[key]; twin && !domain.SameName(before, family) {
			return nil, refused(domain.RefusedFamily)
		}
		created[key] = family
		p := domain.Placement{Label: row.Label, Product: domain.Product{Name: name}, Family: family}
		if i := slices.IndexFunc(items, func(i domain.Item) bool { return domain.SameName(i.Name, family) }); i >= 0 {
			p.Product.ItemID = items[i].ID
		}
		out = append(out, p)
	}
	return out, nil
}

// Ignore sets a label aside: a carrier bag, a one-off gift...
func (u *Sorting) Ignore(ctx context.Context, label string) error {
	if err := u.checkLabels(ctx, label); err != nil {
		return err
	}
	return u.link(ctx, label, "")
}

// Forget sends labels back to those to sort, with what nothing uses any more. No receipt
// changes: sorting them again gives everything back.
func (u *Sorting) Forget(ctx context.Context, labels []string) error {
	if len(labels) == 0 {
		return domain.Invalid("no label given")
	}
	if err := u.checkLabels(ctx, labels...); err != nil {
		return err
	}
	links, err := u.purchases.Labels.List(ctx)
	if err != nil {
		return err
	}
	removal, err := u.unused(ctx, links, labels)
	if err != nil {
		return err
	}
	removal.Labels = labels
	return u.purchases.Labels.Forget(ctx, removal)
}

// link writes a link, then removes the product it leaves without label.
func (u *Sorting) link(ctx context.Context, label, productID string) error {
	links, err := u.purchases.Labels.List(ctx)
	if err != nil {
		return err
	}
	var removal domain.Removal
	if before := links[label]; before != "" && before != productID {
		if removal, err = u.unused(ctx, links, []string{label}); err != nil {
			return err
		}
	}
	if err := u.purchases.Labels.Assign(ctx, label, productID); err != nil || len(removal.ProductIDs) == 0 {
		return err
	}
	return u.purchases.Labels.Forget(ctx, removal)
}

// unused finds the products that only have these labels, and the items that only have these
// products and in which nobody put anything.
func (u *Sorting) unused(ctx context.Context, links map[string]string, labels []string) (domain.Removal, error) {
	var removal domain.Removal
	for _, label := range labels {
		id := links[label]
		if id == "" || slices.Contains(removal.ProductIDs, id) {
			continue
		}
		kept := false
		for other, productID := range links {
			kept = kept || productID == id && !slices.Contains(labels, other)
		}
		if !kept {
			removal.ProductIDs = append(removal.ProductIDs, id)
		}
	}
	var err error
	removal.ItemIDs, err = u.emptied(ctx, removal.ProductIDs)
	return removal, err
}

// emptied finds the items that only have these products and in which nobody put anything.
func (u *Sorting) emptied(ctx context.Context, productIDs []string) ([]string, error) {
	products, err := u.purchases.Products.List(ctx)
	if err != nil {
		return nil, err
	}
	used, left := map[string]bool{}, map[string]bool{}
	for _, p := range products {
		if slices.Contains(productIDs, p.ID) {
			left[p.ItemID] = true
		} else {
			used[p.ItemID] = true
		}
	}
	entries, err := u.list.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		used[e.ItemID] = true
	}
	signals, err := u.signals.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, s := range signals {
		used[s.ItemID] = true
	}
	var out []string
	items, err := u.items.List(ctx)
	if err != nil {
		return nil, err
	}
	for _, i := range items {
		if left[i.ID] && !used[i.ID] && i.Untouched() {
			out = append(out, i.ID)
		}
	}
	return out, nil
}

func (u *Sorting) productNamed(ctx context.Context, name, itemName string) (domain.Product, error) {
	name, err := domain.CleanName(name)
	if err != nil {
		return domain.Product{}, err
	}
	all, err := u.purchases.Products.List(ctx)
	if err != nil {
		return domain.Product{}, err
	}
	if i := slices.IndexFunc(all, func(p domain.Product) bool { return domain.SameName(p.Name, name) }); i >= 0 {
		return all[i], nil
	}
	item, err := itemNamed(ctx, u.items, itemName)
	if err != nil {
		return domain.Product{}, err
	}
	return u.purchases.Products.Save(ctx, domain.Product{Name: name, ItemID: item.ID})
}

// Update changes the name, the kind or the manual duration of an item. The name of another one is refused.
func (u *Sorting) Update(ctx context.Context, item domain.Item) (domain.Item, error) {
	name, err := domain.CleanName(item.Name)
	if err != nil {
		return domain.Item{}, err
	}
	item.Name = name
	if !item.Kind.Valid() {
		return domain.Item{}, domain.Invalid("unknown kind")
	}
	if item.ManualDays < 0 || item.ManualDays > 730 {
		return domain.Item{}, domain.Invalid("manual days must be between 0 and 730")
	}
	before, err := findItem(ctx, u.items, item.ID)
	if err != nil {
		return domain.Item{}, err
	}
	all, err := u.items.List(ctx)
	if err != nil {
		return domain.Item{}, err
	}
	for _, i := range all {
		if i.ID != item.ID && domain.SameName(i.Name, name) {
			return domain.Item{}, domain.TakenError{Name: i.Name}
		}
	}
	item.AisleID = before.AisleID // moved on the map only
	return u.items.Save(ctx, item)
}

// checkLabels refuses a label that was never printed. One already sorted is known, even when
// its receipts are invalidated.
func (u *Sorting) checkLabels(ctx context.Context, labels ...string) error {
	links, err := u.purchases.Labels.List(ctx)
	if err != nil {
		return err
	}
	receipts, err := u.purchases.Receipts.List(ctx)
	if err != nil {
		return err
	}
	printed := map[string]bool{}
	for _, r := range receipts {
		for _, l := range r.Lines {
			printed[l.Label] = true
		}
	}
	for _, label := range labels {
		if _, sorted := links[label]; !sorted && !printed[label] {
			return domain.ErrNotFound
		}
	}
	return nil
}
