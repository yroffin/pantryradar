package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// The sources of each reading, and the invalidation of receipts (ADR 0012).
func init() {
	const maxText, maxPDF, maxMail = 10 << 20, 5 << 20, 50 << 20
	added := []struct {
		collection string
		fields     []core.Field
	}{
		{"receipt", []core.Field{
			&core.BoolField{Name: "invalidated"},
			&core.TextField{Name: "problem"},
			&core.TextField{Name: "text", Max: maxText},
			&core.NumberField{Name: "reader_version", OnlyInt: true},
			&core.DateField{Name: "read_at"},
		}},
		{"mail_import", []core.Field{
			&core.FileField{Name: "pdf", MaxSelect: 1, MaxSize: maxPDF, Protected: true},
			&core.FileField{Name: "mail", MaxSelect: 1, MaxSize: maxMail, Protected: true},
			&core.TextField{Name: "text", Max: maxText},
		}},
		{"scan_run", []core.Field{
			&core.NumberField{Name: "reread", OnlyInt: true},
			&core.NumberField{Name: "still_invalid", OnlyInt: true},
		}},
	}
	m.Register(func(app core.App) error {
		for _, a := range added {
			collection, err := app.FindCollectionByNameOrId(a.collection)
			if err != nil {
				return err
			}
			collection.Fields.Add(a.fields...)
			if err := app.Save(collection); err != nil {
				return err
			}
		}
		return nil
	}, func(app core.App) error {
		for _, a := range added {
			collection, err := app.FindCollectionByNameOrId(a.collection)
			if err != nil {
				return err
			}
			for _, f := range a.fields {
				collection.Fields.RemoveByName(f.GetName())
			}
			if err := app.Save(collection); err != nil {
				return err
			}
		}
		return nil
	})
}
