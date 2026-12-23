package application

import (
	"cmp"
	"context"
	"slices"

	"github.com/yroffin/placard/internal/domain"
)

// Sorting links the labels printed on receipts to the items of the household.
type Sorting struct {
	receipts domain.Receipts
	items    domain.Items
	labels   domain.Labels
	settle   *SettleList
}

// NewSorting builds the use case.
func NewSorting(receipts domain.Receipts, items domain.Items, labels domain.Labels, settle *SettleList) *Sorting {
	return &Sorting{receipts: receipts, items: items, labels: labels, settle: settle}
}

// Unsorted returns the labels linked to no item yet, the most bought first.
func (u *Sorting) Unsorted(ctx context.Context) ([]domain.LabelUse, error) {
	h, err := loadHistory(ctx, u.receipts, u.labels)
	if err != nil {
		return nil, err
	}
	uses := map[string]*domain.LabelUse{}
	for _, r := range h.receipts {
		for _, l := range r.Lines {
			if _, sorted := h.labels[l.Label]; sorted {
				continue
			}
			use, ok := uses[l.Label]
			if !ok {
				use = &domain.LabelUse{Label: l.Label}
				uses[l.Label] = use
			}
			use.Count++
			use.Department, use.Last = l.Department, r.PurchasedAt
		}
	}
	out := []domain.LabelUse{}
	for _, use := range uses {
		out = append(out, *use)
	}
	slices.SortFunc(out, func(a, b domain.LabelUse) int {
		return cmp.Or(cmp.Compare(b.Count, a.Count), cmp.Compare(a.Label, b.Label))
	})
	return out, nil
}

// Assign links a label to the item of this name, created when needed. It may correct
// an earlier choice.
func (u *Sorting) Assign(ctx context.Context, label, itemName string) (domain.Item, error) {
	if err := u.checkLabel(ctx, label); err != nil {
		return domain.Item{}, err
	}
	item, err := itemNamed(ctx, u.items, itemName)
	if err != nil {
		return domain.Item{}, err
	}
	if err := u.labels.Assign(ctx, label, item.ID); err != nil {
		return domain.Item{}, err
	}
	_, err = u.settle.Run(ctx)
	return item, err
}

// Ignore sets a label aside: a carrier bag, a one-off gift...
func (u *Sorting) Ignore(ctx context.Context, label string) error {
	if err := u.checkLabel(ctx, label); err != nil {
		return err
	}
	return u.labels.Assign(ctx, label, "")
}

// Update changes the name, the kind or the manual duration of an item.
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
	if _, err := findItem(ctx, u.items, item.ID); err != nil {
		return domain.Item{}, err
	}
	return u.items.Save(ctx, item)
}

func (u *Sorting) checkLabel(ctx context.Context, label string) error {
	receipts, err := u.receipts.List(ctx)
	if err != nil {
		return err
	}
	for _, r := range receipts {
		if slices.ContainsFunc(r.Lines, func(l domain.Line) bool { return l.Label == label }) {
			return nil
		}
	}
	return domain.ErrNotFound
}
