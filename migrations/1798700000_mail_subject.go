package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// The subject and the date of each mail read, to recognise those that were refused.
func init() {
	m.Register(func(app core.App) error {
		c, err := app.FindCollectionByNameOrId("mail_import")
		if err != nil {
			return err
		}
		c.Fields.Add(&core.TextField{Name: "subject"}, &core.DateField{Name: "sent_at"})
		return app.Save(c)
	}, func(app core.App) error {
		if err := removeField(app, "mail_import", "subject"); err != nil {
			return err
		}
		return removeField(app, "mail_import", "sent_at")
	})
}
