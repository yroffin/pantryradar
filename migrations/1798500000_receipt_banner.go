package migrations

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	m "ganigeorgiev.com/pocketbase/pocketbase/migrations"
)

// The banner of a receipt: Contact, Market or Express at Carrefour.
func init() {
	m.Register(func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("receipt")
		if err != nil {
			return err
		}
		collection.Fields.Add(&core.TextField{Name: "banner"})
		if err := app.Save(collection); err != nil {
			return err
		}
		// Until now, only the receipts of Contact were read.
		_, err = app.DB().NewQuery("UPDATE {{receipt}} SET [[banner]] = 'contact' WHERE [[retailer]] = 'carrefour'").Execute()
		return err
	}, func(app core.App) error {
		collection, err := app.FindCollectionByNameOrId("receipt")
		if err != nil {
			return err
		}
		collection.Fields.RemoveByName("banner")
		return app.Save(collection)
	})
}
