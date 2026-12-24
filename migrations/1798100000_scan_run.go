package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// The history of the collections of receipt mails.
func init() {
	m.Register(func(app core.App) error {
		run := core.NewBaseCollection("scan_run")
		run.Fields.Add(
			&core.SelectField{Name: "origin", Values: []string{"app", "schedule"}, Required: true, MaxSelect: 1},
			&core.SelectField{Name: "status", Values: []string{"running", "done", "incomplete", "failed"}, Required: true, MaxSelect: 1},
			&core.DateField{Name: "started_at", Required: true},
			&core.DateField{Name: "ended_at"},
			&core.TextField{Name: "error"},
			&core.JSONField{Name: "steps"},
			&core.NumberField{Name: "found", OnlyInt: true},
			&core.NumberField{Name: "new", OnlyInt: true},
			&core.NumberField{Name: "read", OnlyInt: true},
			&core.NumberField{Name: "unreadable", OnlyInt: true},
			&core.NumberField{Name: "imported", OnlyInt: true},
			&core.NumberField{Name: "known", OnlyInt: true},
			&core.NumberField{Name: "removed", OnlyInt: true},
		)
		run.AddIndex("idx_scan_run_started_at", false, "started_at", "")
		return app.Save(run)
	}, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("scan_run")
		if err != nil {
			return err
		}
		return app.Delete(collection)
	})
}
