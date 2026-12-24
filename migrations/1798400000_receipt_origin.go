package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// The shop of a receipt and the way it came, for receipts and mails (ADR 0017).
func init() {
	collections := []string{"receipt", "mail_import"}
	m.Register(func(app core.App) error {
		for _, name := range collections {
			collection, err := app.FindCollectionByNameOrId(name)
			if err != nil {
				return err
			}
			collection.Fields.Add(&core.TextField{Name: "retailer"}, &core.TextField{Name: "channel"})
			if err := app.Save(collection); err != nil {
				return err
			}
			// Until now, only the mails of Magasins U were accepted.
			if _, err := app.DB().NewQuery("UPDATE {{" + name + "}} SET [[retailer]] = 'u', [[channel]] = 'shop_mail'").Execute(); err != nil {
				return err
			}
		}
		return nil
	}, func(app core.App) error {
		for _, name := range collections {
			collection, err := app.FindCollectionByNameOrId(name)
			if err != nil {
				return err
			}
			collection.Fields.RemoveByName("retailer")
			collection.Fields.RemoveByName("channel")
			if err := app.Save(collection); err != nil {
				return err
			}
		}
		return nil
	})
}
