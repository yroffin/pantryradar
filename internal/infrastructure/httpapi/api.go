// Package httpapi exposes the use cases to the web app. A handler reads the request,
// calls one use case and shapes the answer: no rule lives here (ADR 0002).
package httpapi

import (
	"context"
	"errors"
	"net/http"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/apis"
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"github.com/yroffin/placard/internal/application"
	"github.com/yroffin/placard/internal/domain"
)

// API holds the use cases behind the routes.
type API struct {
	Pantry   *application.Pantry
	Shopping *application.Shopping
	Sorting  *application.Sorting
	Insights *application.Insights
	Import   *application.ImportReceipts
	Items    domain.Items
	Imports  domain.Imports
	// Users is the auth collection; Allows says who belongs to the household.
	Users  string
	Allows func(email string) bool
}

// Register adds the routes under /api/placard.
func (a API) Register(se *core.ServeEvent) {
	g := se.Router.Group("/api/placard")
	g.Bind(apis.RequireAuth(a.Users))
	// Checked on each request: removing someone from the settings cuts them off at the
	// next restart, even with a valid token.
	g.BindFunc(func(e *core.RequestEvent) error {
		if !a.Allows(e.Auth.Email()) {
			return e.ForbiddenError("This account is not allowed.", nil)
		}
		return e.Next()
	})

	g.GET("/me", a.me)
	g.GET("/pantry", a.pantry)
	g.GET("/items", a.items)
	g.PATCH("/items/{id}", a.updateItem)
	g.GET("/items/{id}/insight", a.itemInsight)
	g.POST("/items/{id}/signals", a.signal)
	g.GET("/list", a.list)
	g.POST("/list", a.addToList)
	g.PATCH("/list/{id}", a.checkEntry)
	g.DELETE("/list/{id}", a.removeFromList)
	g.GET("/labels", a.labels)
	g.POST("/labels", a.sortLabel)
	g.GET("/overview", a.overview)
	g.GET("/imports", a.imports)
	g.POST("/scan", a.scan)
}

type itemJSON struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	ManualDays int    `json:"manualDays"`
}

type shelfJSON struct {
	Item         itemJSON `json:"item"`
	Status       string   `json:"status"`
	UnitDays     float64  `json:"unitDays"`
	DaysLeft     int      `json:"daysLeft"`
	Level        float64  `json:"level"`
	LastPurchase string   `json:"lastPurchase"`
	Purchases    int      `json:"purchases"`
	OnList       bool     `json:"onList"`
	Review       bool     `json:"review"`
}

func toItem(i domain.Item) itemJSON {
	return itemJSON{ID: i.ID, Name: i.Name, Kind: string(i.Kind), ManualDays: i.ManualDays}
}

func toShelf(s application.Shelf) shelfJSON {
	out := shelfJSON{Item: toItem(s.Item), Status: string(s.Status), UnitDays: s.UnitDays, DaysLeft: s.DaysLeft,
		Level: s.Level, Purchases: s.Purchases, OnList: s.OnList, Review: s.Review}
	if s.LastPurchase != nil {
		out.LastPurchase = s.LastPurchase.String()
	}
	return out
}

// answer maps the errors of the domain to HTTP statuses.
func answer(e *core.RequestEvent, body any, err error) error {
	var invalid domain.InvalidError
	switch {
	case err == nil && body == nil:
		return e.NoContent(http.StatusNoContent)
	case err == nil:
		return e.JSON(http.StatusOK, body)
	case errors.As(err, &invalid):
		return e.BadRequestError(invalid.Reason, nil)
	case errors.Is(err, domain.ErrNotFound):
		return e.NotFoundError("", nil)
	case errors.Is(err, domain.ErrBusy), errors.Is(err, domain.ErrNoMailbox):
		return e.Error(http.StatusConflict, err.Error(), nil)
	}
	return e.InternalServerError("", err)
}

func (a API) me(e *core.RequestEvent) error {
	return e.JSON(http.StatusOK, map[string]any{
		"email": e.Auth.Email(), "name": e.Auth.GetString("name"), "canScan": a.Import.HasMailbox(),
	})
}

func (a API) pantry(e *core.RequestEvent) error {
	shelves, err := a.Pantry.Shelves(e.Request.Context())
	out := make([]shelfJSON, 0, len(shelves))
	for _, s := range shelves {
		out = append(out, toShelf(s))
	}
	return answer(e, out, err)
}

func (a API) items(e *core.RequestEvent) error {
	items, err := a.Items.List(e.Request.Context())
	out := make([]itemJSON, 0, len(items))
	for _, i := range items {
		out = append(out, toItem(i))
	}
	return answer(e, out, err)
}

func (a API) updateItem(e *core.RequestEvent) error {
	var in itemJSON
	if err := e.BindBody(&in); err != nil {
		return e.BadRequestError("", err)
	}
	item, err := a.Sorting.Update(e.Request.Context(), domain.Item{
		ID: e.Request.PathValue("id"), Name: in.Name, Kind: domain.Kind(in.Kind), ManualDays: in.ManualDays,
	})
	return answer(e, toItem(item), err)
}

func (a API) signal(e *core.RequestEvent) error {
	var in struct {
		Kind string `json:"kind"`
	}
	if err := e.BindBody(&in); err != nil {
		return e.BadRequestError("", err)
	}
	return answer(e, nil, a.Shopping.Tell(e.Request.Context(), e.Request.PathValue("id"), domain.SignalKind(in.Kind)))
}

func (a API) list(e *core.RequestEvent) error {
	type entry struct {
		Item itemJSON `json:"item"`
		Done bool     `json:"done"`
	}
	entries, err := a.Shopping.List(e.Request.Context())
	out := make([]entry, 0, len(entries))
	for _, l := range entries {
		out = append(out, entry{Item: toItem(l.Item), Done: l.Done})
	}
	return answer(e, out, err)
}

// addToList takes an item ID, or a name for something that has just run out.
func (a API) addToList(e *core.RequestEvent) error {
	var in struct {
		ItemID string `json:"itemId"`
		Name   string `json:"name"`
	}
	if err := e.BindBody(&in); err != nil {
		return e.BadRequestError("", err)
	}
	if in.ItemID != "" {
		return answer(e, nil, a.Shopping.Add(e.Request.Context(), in.ItemID))
	}
	return answer(e, nil, a.Shopping.AddByName(e.Request.Context(), in.Name))
}

func (a API) checkEntry(e *core.RequestEvent) error {
	var in struct {
		Done bool `json:"done"`
	}
	if err := e.BindBody(&in); err != nil {
		return e.BadRequestError("", err)
	}
	return answer(e, nil, a.Shopping.SetDone(e.Request.Context(), e.Request.PathValue("id"), in.Done))
}

func (a API) removeFromList(e *core.RequestEvent) error {
	return answer(e, nil, a.Shopping.Remove(e.Request.Context(), e.Request.PathValue("id")))
}

func (a API) labels(e *core.RequestEvent) error {
	type use struct {
		Label      string `json:"label"`
		Department string `json:"department"`
		Count      int    `json:"count"`
		Last       string `json:"last"`
	}
	uses, err := a.Sorting.Unsorted(e.Request.Context())
	out := make([]use, 0, len(uses))
	for _, u := range uses {
		out = append(out, use{Label: u.Label, Department: u.Department, Count: u.Count, Last: u.Last.Format(time.RFC3339)})
	}
	return answer(e, out, err)
}

func (a API) sortLabel(e *core.RequestEvent) error {
	var in struct {
		Label  string `json:"label"`
		Name   string `json:"name"`
		Ignore bool   `json:"ignore"`
	}
	if err := e.BindBody(&in); err != nil {
		return e.BadRequestError("", err)
	}
	if in.Ignore {
		return answer(e, nil, a.Sorting.Ignore(e.Request.Context(), in.Label))
	}
	item, err := a.Sorting.Assign(e.Request.Context(), in.Label, in.Name)
	return answer(e, toItem(item), err)
}

func (a API) itemInsight(e *core.RequestEvent) error {
	type bought struct {
		On       string `json:"on"`
		Quantity int    `json:"quantity"`
	}
	type price struct {
		On    string `json:"on"`
		Cents int    `json:"cents"`
	}
	i, err := a.Insights.Item(e.Request.Context(), e.Request.PathValue("id"))
	if err != nil {
		return answer(e, nil, err)
	}
	purchases := make([]bought, 0, len(i.Bought))
	for _, p := range i.Bought {
		purchases = append(purchases, bought{On: p.On.String(), Quantity: p.Quantity})
	}
	prices := make([]price, 0, len(i.Prices))
	for _, p := range i.Prices {
		prices = append(prices, price{On: p.On.String(), Cents: p.Cents})
	}
	return e.JSON(http.StatusOK, map[string]any{
		"shelf": toShelf(application.Shelf{Forecast: i.Forecast}), "trend": string(i.Trend), "bought": purchases,
		"priceLabel": i.PriceLabel, "perKilo": i.PerKilo, "prices": prices, "labels": i.Labels,
	})
}

func (a API) overview(e *core.RequestEvent) error {
	type amount struct {
		Name  string `json:"name"`
		Cents int    `json:"cents"`
	}
	o, err := a.Insights.Overview(e.Request.Context())
	if err != nil {
		return answer(e, nil, err)
	}
	months := make([]amount, 0, len(o.Months))
	for _, m := range o.Months {
		months = append(months, amount{Name: m.Month, Cents: m.AmountCents})
	}
	departments := make([]amount, 0, len(o.Departments))
	for _, d := range o.Departments {
		departments = append(departments, amount{Name: d.Department, Cents: d.AmountCents})
	}
	since := ""
	if o.Since != nil {
		since = o.Since.String()
	}
	return e.JSON(http.StatusOK, map[string]any{
		"receipts": o.Receipts, "since": since, "averageBasketCents": o.AverageBasketCents,
		"tripsPerMonth": o.TripsPerMonth, "months": months, "departments": departments,
	})
}

// imports returns the mails that could not be read: a change of format must show.
func (a API) imports(e *core.RequestEvent) error {
	type failure struct {
		MessageID string `json:"messageId"`
		Error     string `json:"error"`
		At        string `json:"at"`
	}
	traces, err := a.Imports.List(e.Request.Context())
	failed, last := []failure{}, ""
	for _, t := range traces {
		last = t.At.Format(time.RFC3339)
		if t.Status == domain.ImportFailed {
			failed = append(failed, failure{MessageID: t.MessageID, Error: t.Error, At: last})
		}
	}
	return answer(e, map[string]any{"last": last, "failed": failed}, err)
}

// scanTimeout bounds a scan started from the app; the first one may read years of mail.
const scanTimeout = 10 * time.Minute

func (a API) scan(e *core.RequestEvent) error {
	// Leaving the page must not cut the import.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(e.Request.Context()), scanTimeout)
	defer cancel()
	r, err := a.Import.Scan(ctx)
	return answer(e, map[string]int{"imported": r.Imported, "known": r.Known, "failed": r.Failed}, err)
}
