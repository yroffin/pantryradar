// Package demo fills an empty database with an invented household, to try the app
// without sign-in provider nor mailbox.
package demo

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"github.com/yroffin/placard/internal/domain"
	"github.com/yroffin/placard/internal/infrastructure/pocketbase"
)

type product struct {
	name, label, department string
	cents, every, quantity  int
	unsorted                bool
}

var products = []product{
	{"Beurre", "BEURRE DX PLAQ.250G", "LAITS ET DERIVES", 265, 18, 1, false},
	{"Café", "CAFE MOULU ARABICA 250G", "EPICERIE SUCREE", 389, 24, 2, false},
	{"Crème liquide", "CR.UHT ENT.30% 2X25CL", "LAITS ET DERIVES", 280, 20, 1, false},
	{"Lait", "LAIT 1/2 ECR.UHT 6X1L", "LAITS ET DERIVES", 594, 13, 1, false},
	{"Roquefort", "ROQ.AOP PART 100G", "FROMAGE LS", 239, 27, 1, false},
	{"Lessive", "LESSIVE LIQ.30 LAV.1,5L", "ENTRETIEN", 352, 62, 1, false},
	{"Pâtes", "PENNE RIGATE 500G", "EPICERIE SALEE", 119, 16, 2, false},
	{"Salade", "JEUNE POUSSE SACH.145G", "LEGUMES", 229, 12, 1, false},
	{"Frites", "FRITES FOUR 650G", "SURGELE SALE", 268, 33, 1, false},
	{"Éponges", "EPONGES GRATT.X3", "ENTRETIEN", 175, 58, 1, false},
	{"", "MOUTARDE DIJON 370G", "EPICERIE SALEE", 185, 70, 1, true},
	{"", "OEUFS PL.AIR X12", "OEUFS", 389, 17, 1, true},
	{"", "SAC CABAS REUTILISABLE", "DIVERS", 100, 90, 1, true},
}

// Email is the account of the demo.
const Email = "demo@example.com"

// Fill writes ten months of receipts and returns the password of the demo account.
func Fill(ctx context.Context, app core.App, now time.Time, loc *time.Location) (string, error) {
	receipts := pocketbase.Receipts{App: app}
	existing, err := receipts.List(ctx)
	if err != nil {
		return "", err
	}
	if len(existing) > 0 {
		return "", errors.New("the database is not empty: use another --dir")
	}
	items, labels := pocketbase.Items{App: app}, pocketbase.Labels{App: app}
	for _, p := range products {
		if p.unsorted {
			continue
		}
		item, err := items.Save(ctx, domain.Item{Name: p.name, Kind: domain.KindCyclic})
		if err != nil {
			return "", err
		}
		if err := labels.Assign(ctx, p.label, item.ID); err != nil {
			return "", err
		}
	}

	// Same data at each run. #nosec: nothing secret here.
	random := rand.New(rand.NewPCG(7, 11))
	const days = 300
	y, m, d := now.In(loc).Date()
	due := make([]int, len(products))
	for i, p := range products {
		due[i] = random.IntN(p.every)
	}
	for day, trip := 0, 1; day < days-2; day, trip = day+6+random.IntN(4), trip+1 {
		r := domain.Receipt{
			Number:      fmt.Sprintf("demo-%04d", trip),
			PurchasedAt: time.Date(y, m, d-days+day, 18, 10, 0, 0, loc),
			Store:       "demo",
		}
		for i, p := range products {
			if due[i] > day+3 {
				continue
			}
			cents := p.cents * (1000 + day/5) / 1000 // prices drift upwards
			r.Lines = append(r.Lines, domain.Line{Department: p.department, Label: p.label,
				AmountCents: cents * p.quantity, Quantity: p.quantity})
			r.TotalCents += cents * p.quantity
			due[i] = day + p.every*p.quantity + random.IntN(5) - 2
		}
		if len(r.Lines) == 0 {
			continue
		}
		if _, err := receipts.Save(ctx, domain.Reading{Receipt: r}); err != nil {
			return "", err
		}
	}

	users, err := app.FindCollectionByNameOrId(pocketbase.UsersCollection)
	if err != nil {
		return "", err
	}
	user := core.NewRecord(users)
	user.SetEmail(Email)
	user.Set("name", "Démo")
	user.SetVerified(true)
	password := user.SetRandomPassword()
	return password, app.Save(user)
}
