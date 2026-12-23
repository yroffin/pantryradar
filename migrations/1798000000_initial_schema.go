// Package migrations holds the schema of the collections. A released migration is
// never edited: a schema change is a new file (ADR 0004).
package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/types"
)

// Every rule stays nil: collections are reachable by superusers and by our own code
// only, never through PocketBase's public record API (ADR 0001).
func init() {
	m.Register(func(app core.App) error {
		receipt := core.NewBaseCollection("receipt")
		receipt.Fields.Add(
			&core.TextField{Name: "number", Required: true},
			&core.DateField{Name: "purchased_at", Required: true},
			&core.TextField{Name: "store"},
			&core.NumberField{Name: "total_cents", OnlyInt: true},
			&core.FileField{Name: "pdf", MaxSelect: 1, MaxSize: 5 << 20, Protected: true},
			&core.AutodateField{Name: "created", OnCreate: true},
		)
		receipt.AddIndex("idx_receipt_number", true, "number", "")
		if err := app.Save(receipt); err != nil {
			return err
		}

		line := core.NewBaseCollection("receipt_line")
		line.Fields.Add(
			&core.RelationField{Name: "receipt", CollectionId: receipt.Id, Required: true, MaxSelect: 1, CascadeDelete: true},
			&core.NumberField{Name: "position", OnlyInt: true},
			&core.TextField{Name: "department"},
			&core.TextField{Name: "label", Required: true},
			&core.NumberField{Name: "amount_cents", OnlyInt: true},
			&core.NumberField{Name: "quantity", OnlyInt: true},
			&core.NumberField{Name: "weight_grams", OnlyInt: true},
		)
		line.AddIndex("idx_receipt_line_receipt", false, "receipt", "")
		if err := app.Save(line); err != nil {
			return err
		}

		trace := core.NewBaseCollection("mail_import")
		trace.Fields.Add(
			&core.TextField{Name: "message_id", Required: true, Max: 1000},
			&core.SelectField{Name: "status", Values: []string{"done", "failed"}, Required: true, MaxSelect: 1},
			&core.TextField{Name: "error"},
			&core.TextField{Name: "receipt_number"},
			&core.NumberField{Name: "reader_version", OnlyInt: true},
			&core.DateField{Name: "at"},
		)
		trace.AddIndex("idx_mail_import_message_id", true, "message_id", "")
		if err := app.Save(trace); err != nil {
			return err
		}

		item := core.NewBaseCollection("item")
		item.Fields.Add(
			&core.TextField{Name: "name", Required: true, Max: 60},
			&core.SelectField{Name: "kind", Values: []string{"cyclic", "always", "occasional"}, Required: true, MaxSelect: 1},
			&core.NumberField{Name: "manual_days", OnlyInt: true, Min: types.Pointer(0.0)},
		)
		item.AddIndex("idx_item_name", true, "name COLLATE NOCASE", "")
		if err := app.Save(item); err != nil {
			return err
		}

		// A label without item is an ignored label.
		label := core.NewBaseCollection("label")
		label.Fields.Add(
			&core.TextField{Name: "text", Required: true},
			&core.RelationField{Name: "item", CollectionId: item.Id, MaxSelect: 1},
		)
		label.AddIndex("idx_label_text", true, "text", "")
		if err := app.Save(label); err != nil {
			return err
		}

		signal := core.NewBaseCollection("stock_signal")
		signal.Fields.Add(
			&core.RelationField{Name: "item", CollectionId: item.Id, Required: true, MaxSelect: 1, CascadeDelete: true},
			&core.SelectField{Name: "kind", Values: []string{"still_have", "ran_out", "bought_elsewhere"}, Required: true, MaxSelect: 1},
			&core.DateField{Name: "at", Required: true},
		)
		if err := app.Save(signal); err != nil {
			return err
		}

		entry := core.NewBaseCollection("list_entry")
		entry.Fields.Add(
			&core.RelationField{Name: "item", CollectionId: item.Id, Required: true, MaxSelect: 1, CascadeDelete: true},
			&core.DateField{Name: "added_at", Required: true},
			&core.BoolField{Name: "done"},
		)
		entry.AddIndex("idx_list_entry_item", true, "item", "")
		return app.Save(entry)
	}, func(app core.App) error {
		for _, name := range []string{"list_entry", "stock_signal", "label", "item", "mail_import", "receipt_line", "receipt"} {
			collection, err := app.FindCollectionByNameOrId(name)
			if err != nil {
				return err
			}
			if err := app.Delete(collection); err != nil {
				return err
			}
		}
		return nil
	})
}
