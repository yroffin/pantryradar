package migrations

import (
	"cmp"
	"slices"
	"strings"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"

	"github.com/yroffin/placard/internal/domain"
)

// Items become families: labels go to precise products, and products to items (ADR 0013).
func init() {
	m.Register(func(app core.App) error {
		item, err := app.FindCollectionByNameOrId("item")
		if err != nil {
			return err
		}
		product := core.NewBaseCollection("product")
		product.Fields.Add(
			&core.TextField{Name: "name", Required: true, Max: 60},
			&core.RelationField{Name: "item", CollectionId: item.Id, Required: true, MaxSelect: 1},
		)
		product.AddIndex("idx_product_name", true, "name COLLATE NOCASE", "")
		if err := app.Save(product); err != nil {
			return err
		}
		for _, name := range []string{"label", "list_entry"} {
			if err := addRelation(app, name, "product", product.Id); err != nil {
				return err
			}
		}
		if err := lowerItems(app); err != nil {
			return err
		}
		if err := nameProducts(app, product); err != nil {
			return err
		}
		return removeField(app, "label", "item")
	}, func(app core.App) error {
		item, err := app.FindCollectionByNameOrId("item")
		if err != nil {
			return err
		}
		if err := addRelation(app, "label", "item", item.Id); err != nil {
			return err
		}
		labels, err := app.FindRecordsByFilter("label", "product != ''", "text", 0, 0)
		if err != nil {
			return err
		}
		for _, l := range labels {
			product, err := app.FindRecordById("product", l.GetString("product"))
			if err != nil {
				return err
			}
			l.Set("item", product.GetString("item"))
			if err := app.Save(l); err != nil {
				return err
			}
		}
		for _, name := range []string{"label", "list_entry"} {
			if err := removeField(app, name, "product"); err != nil {
				return err
			}
		}
		product, err := app.FindCollectionByNameOrId("product")
		if err != nil {
			return err
		}
		return app.Delete(product)
	})
}

func addRelation(app core.App, collection, field, target string) error {
	c, err := app.FindCollectionByNameOrId(collection)
	if err != nil {
		return err
	}
	c.Fields.Add(&core.RelationField{Name: field, CollectionId: target, MaxSelect: 1})
	return app.Save(c)
}

func removeField(app core.App, collection, field string) error {
	c, err := app.FindCollectionByNameOrId(collection)
	if err != nil {
		return err
	}
	c.Fields.RemoveByName(field)
	return app.Save(c)
}

// lowerItems puts the names in lower case. One already taken stays as it is.
func lowerItems(app core.App) error {
	items, err := app.FindRecordsByFilter("item", "id != ''", "name", 0, 0)
	if err != nil {
		return err
	}
	taken := map[string]bool{}
	for _, i := range items {
		taken[i.GetString("name")] = true
	}
	for _, i := range items {
		name := i.GetString("name")
		lower := strings.ToLower(name)
		if lower == name || taken[lower] {
			continue
		}
		taken[lower] = true
		i.Set("name", lower)
		if err := app.Save(i); err != nil {
			return err
		}
	}
	return nil
}

// nameProducts gives a product to each sorted label. Labels giving the same name share the
// product, in the family of the most bought one.
func nameProducts(app core.App, product *core.Collection) error {
	labels, err := app.FindRecordsByFilter("label", "item != ''", "text", 0, 0)
	if err != nil {
		return err
	}
	var lines []struct {
		Label      string `db:"label"`
		Department string `db:"department"`
	}
	if err := app.DB().NewQuery("SELECT label, department FROM receipt_line").All(&lines); err != nil {
		return err
	}
	count, department := map[string]int{}, map[string]string{}
	for _, l := range lines {
		count[l.Label]++
		department[l.Label] = l.Department
	}
	slices.SortStableFunc(labels, func(a, b *core.Record) int {
		return cmp.Compare(count[b.GetString("text")], count[a.GetString("text")])
	})
	ids := map[string]string{}
	for _, l := range labels {
		text := l.GetString("text")
		name := domain.ReadLabel(text, department[text]).String()
		if name == "" { // nothing but sizes: the label itself, cut to fit
			name = strings.ToLower(strings.Join(strings.Fields(text), " "))
			name = strings.TrimSpace(string([]rune(name)[:min(domain.MaxNameLength, len([]rune(name)))]))
		}
		key := domain.Fold(name)
		if ids[key] == "" {
			record := core.NewRecord(product)
			record.Set("name", name)
			record.Set("item", l.GetString("item"))
			if err := app.Save(record); err != nil {
				return err
			}
			ids[key] = record.Id
		}
		l.Set("product", ids[key])
		if err := app.Save(l); err != nil {
			return err
		}
	}
	return nil
}
