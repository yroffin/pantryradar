package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// The aisles of the map, and the families placed in them (ADR 0021).
func init() {
	m.Register(func(app core.App) error {
		aisle := core.NewBaseCollection("aisle")
		aisle.Fields.Add(
			&core.TextField{Name: "name", Required: true, Max: 60},
			&core.NumberField{Name: "map_column", OnlyInt: true},
			&core.NumberField{Name: "map_rank", OnlyInt: true},
		)
		aisle.AddIndex("idx_aisle_name", true, "name COLLATE NOCASE", "")
		if err := app.Save(aisle); err != nil {
			return err
		}
		return addRelation(app, "item", "aisle", aisle.Id)
	}, func(app core.App) error {
		if err := removeField(app, "item", "aisle"); err != nil {
			return err
		}
		aisle, err := app.FindCollectionByNameOrId("aisle")
		if err != nil {
			return err
		}
		return app.Delete(aisle)
	})
}
