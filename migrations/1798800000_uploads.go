package migrations

import (
	"slices"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// The files loaded in the app join the history of the collections (ADR 0027), with the shops of each. A mail
// that could not be read tells its banner.
func init() {
	setOrigins := func(run *core.Collection, change func([]string) []string) {
		if origin, ok := run.Fields.GetByName("origin").(*core.SelectField); ok {
			origin.Values = change(origin.Values)
		}
	}
	m.Register(func(app core.App) error {
		run, err := app.FindCollectionByNameOrId("scan_run")
		if err != nil {
			return err
		}
		setOrigins(run, func(v []string) []string { return append(v, "upload") })
		run.Fields.Add(&core.JSONField{Name: "shops"})
		if err := app.Save(run); err != nil {
			return err
		}
		mails, err := app.FindCollectionByNameOrId("mail_import")
		if err != nil {
			return err
		}
		mails.Fields.Add(&core.TextField{Name: "banner"})
		return app.Save(mails)
	}, func(app core.App) error {
		if err := removeField(app, "mail_import", "banner"); err != nil {
			return err
		}
		if _, err := app.DB().NewQuery("DELETE FROM {{scan_run}} WHERE [[origin]] = 'upload'").Execute(); err != nil {
			return err
		}
		if err := removeField(app, "scan_run", "shops"); err != nil {
			return err
		}
		run, err := app.FindCollectionByNameOrId("scan_run")
		if err != nil {
			return err
		}
		setOrigins(run, func(v []string) []string {
			return slices.DeleteFunc(v, func(o string) bool { return o == "upload" })
		})
		return app.Save(run)
	})
}
