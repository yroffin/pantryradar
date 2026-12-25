// Package httpapi exposes the use cases to the web app. A handler reads the request,
// calls one use case and shapes the answer: no rule lives here (ADR 0002).
package httpapi

import (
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
	Pantry    *application.Pantry
	Shopping  *application.Shopping
	Sorting   *application.Sorting
	Arranging *application.Arranging
	Stocking  *application.Stocking
	Insights  *application.Insights
	Import    *application.ImportReceipts
	Collect   *application.Collect
	Upload    *application.Upload
	Archive   *application.Archive
	Search    *application.Search
	Items     domain.Items
	Products  domain.Products
	Imports   domain.Imports
	// ScanMaxDays is told on screen: older mails are not collected. 0: no limit.
	ScanMaxDays int
	// AcceptWithoutDMARC is told on screen: every collection then accepts these mails.
	AcceptWithoutDMARC bool
	// ForwardTo is where the household sends the receipts of the shops that send no mail, "" without mailbox.
	ForwardTo string
	// Ended receives the result of the collections started from the app.
	Ended func(domain.ScanRun, error)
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
	g.POST("/items/place", a.placeItems)
	g.GET("/aisles", a.aisles)
	g.POST("/aisles", a.createAisle)
	g.GET("/aisles/proposal", a.stockProposal)
	g.POST("/aisles/stock", a.stockAisles)
	g.PATCH("/aisles/{id}", a.updateAisle)
	g.DELETE("/aisles/{id}", a.deleteAisle)
	g.PATCH("/products/{id}", a.renameProduct)
	g.POST("/products/{id}/move", a.moveProduct)
	g.GET("/list", a.list)
	g.POST("/list", a.addToList)
	g.PATCH("/list/{id}", a.checkEntry)
	g.DELETE("/list/{id}", a.removeFromList)
	g.GET("/products", a.products)
	g.GET("/labels", a.labels)
	g.GET("/labels/ignored", a.ignoredLabels)
	g.POST("/labels/forget", a.forgetLabels)
	g.POST("/labels", a.sortLabel)
	g.POST("/labels/batch", a.sortLabels)
	g.POST("/reset", a.reset)
	g.GET("/overview", a.overview)
	g.GET("/imports", a.imports)
	g.POST("/scan", a.scan)
	g.GET("/scans", a.scans)
	g.POST("/uploads/analyse", a.analyseFiles).Bind(apis.BodyLimit(maxUploadBody))
	g.POST("/uploads", a.loadFiles).Bind(apis.BodyLimit(maxUploadBody))
	g.GET("/scans/{id}", a.scanRun)
	g.GET("/receipts", a.receipts)
	g.GET("/receipts/search", a.searchReceipts)
	g.POST("/receipts/reread", a.rereadReceipts)
	g.GET("/receipts/{number}", a.receipt)
	g.GET("/receipts/{number}/pdf", a.receiptPDF)
	g.POST("/receipts/{number}/invalidate", a.invalidateReceipt)
	g.GET("/imports/{id}/{kind}", a.importSource)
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
	var refused domain.LabelError
	var taken domain.TakenError
	var moved domain.MovedError
	switch {
	case err == nil && body == nil:
		return e.NoContent(http.StatusNoContent)
	case err == nil:
		return e.JSON(http.StatusOK, body)
	case errors.As(err, &refused):
		status := http.StatusBadRequest
		switch refused.Reason {
		case domain.RefusedUnknown:
			status = http.StatusNotFound
		case domain.RefusedSorted:
			status = http.StatusConflict
		}
		return e.JSON(status, map[string]any{"status": status, "message": refused.Error(), "label": refused.Label, "reason": refused.Reason})
	case errors.As(err, &taken):
		return e.JSON(http.StatusConflict, map[string]any{"status": http.StatusConflict, "message": taken.Error(), "taken": taken.Name})
	case errors.As(err, &moved):
		return e.JSON(http.StatusConflict, map[string]any{"status": http.StatusConflict, "message": moved.Error(), "moved": moved.Name})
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
		"email": e.Auth.Email(), "name": e.Auth.GetString("name"), "canScan": a.Collect.HasMailbox(),
		"scanMaxDays": a.ScanMaxDays, "acceptWithoutDmarc": a.AcceptWithoutDMARC,
		"forwardTo": a.ForwardTo,
	})
}

func (a API) pantry(e *core.RequestEvent) error {
	shelves, err := a.Pantry.Shelves(e.Request.Context())
	type product struct {
		ID   string `json:"id"`
		Name string `json:"name"`
		// Family is the name suggested for a family of its own.
		Family string `json:"family"`
	}
	type jar struct {
		shelfJSON
		// Products has the usual one first.
		Products   []product `json:"products"`
		Department string    `json:"department"`
		// AisleID and Aisle tell where it stands on the map, empty in the reserve. Placed tells that
		// someone put it there.
		AisleID string `json:"aisleId"`
		Aisle   string `json:"aisle"`
		Placed  bool   `json:"placed"`
	}
	out := make([]jar, 0, len(shelves))
	for _, s := range shelves {
		products := make([]product, 0, len(s.Products))
		for _, p := range s.Products {
			products = append(products, product{ID: p.ID, Name: p.Name, Family: domain.FamilyName(p.Name)})
		}
		out = append(out, jar{toShelf(s), products, s.Department, s.Aisle.ID, s.Aisle.Name,
			s.Aisle.ID != "" && s.Item.AisleID == s.Aisle.ID})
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
		Item    itemJSON `json:"item"`
		Product string   `json:"product"`
		Done    bool     `json:"done"`
	}
	entries, err := a.Shopping.List(e.Request.Context())
	out := make([]entry, 0, len(entries))
	for _, l := range entries {
		out = append(out, entry{Item: toItem(l.Item), Product: l.Product, Done: l.Done})
	}
	return answer(e, out, err)
}

// addToList takes an item ID, with the product wanted if any, or a name for something that has just run out.
func (a API) addToList(e *core.RequestEvent) error {
	var in struct {
		ItemID    string `json:"itemId"`
		ProductID string `json:"productId"`
		Name      string `json:"name"`
	}
	if err := e.BindBody(&in); err != nil {
		return e.BadRequestError("", err)
	}
	if in.ItemID != "" {
		return answer(e, nil, a.Shopping.Add(e.Request.Context(), in.ItemID, in.ProductID))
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

// followedJSON is a product with the name of its family.
type followedJSON struct {
	Product string `json:"product"`
	Family  string `json:"family"`
}

func (a API) products(e *core.RequestEvent) error {
	items, err := a.Items.List(e.Request.Context())
	if err != nil {
		return answer(e, nil, err)
	}
	families := make(map[string]string, len(items))
	for _, i := range items {
		families[i.ID] = i.Name
	}
	products, err := a.Products.List(e.Request.Context())
	out := make([]followedJSON, 0, len(products))
	for _, p := range products {
		out = append(out, followedJSON{Product: p.Name, Family: families[p.ItemID]})
	}
	return answer(e, out, err)
}

func (a API) labels(e *core.RequestEvent) error {
	type use struct {
		Label      string   `json:"label"`
		Department string   `json:"department"`
		Count      int      `json:"count"`
		Last       string   `json:"last"`
		Product    string   `json:"product"`
		Family     string   `json:"family"`
		ToCheck    []string `json:"toCheck"`
		// FamilyToCheck tells that no need was recognised in the label.
		FamilyToCheck bool              `json:"familyToCheck"`
		Similar       []followedJSON    `json:"similar"`
		Retailers     []domain.Retailer `json:"retailers"`
	}
	uses, err := a.Sorting.Unsorted(e.Request.Context())
	out := make([]use, 0, len(uses))
	for _, u := range uses {
		similar := make([]followedJSON, 0, len(u.Similar))
		for _, s := range u.Similar {
			similar = append(similar, followedJSON{Product: s.Product, Family: s.Family})
		}
		out = append(out, use{Label: u.Label, Department: u.Department, Count: u.Count, Last: u.Last.Format(time.RFC3339),
			Product: u.Product, Family: u.Family, ToCheck: append([]string{}, u.ToCheck...), FamilyToCheck: u.FamilyToCheck, Similar: similar,
			Retailers: append([]domain.Retailer{}, u.Retailers...)})
	}
	return answer(e, out, err)
}

func (a API) ignoredLabels(e *core.RequestEvent) error {
	labels, err := a.Sorting.Ignored(e.Request.Context())
	return answer(e, labels, err)
}

func (a API) sortLabel(e *core.RequestEvent) error {
	var in struct {
		Label   string `json:"label"`
		Product string `json:"product"`
		Family  string `json:"family"`
		Ignore  bool   `json:"ignore"`
	}
	if err := e.BindBody(&in); err != nil {
		return e.BadRequestError("", err)
	}
	if in.Ignore {
		return answer(e, nil, a.Sorting.Ignore(e.Request.Context(), in.Label))
	}
	_, err := a.Sorting.Assign(e.Request.Context(), in.Label, in.Product, in.Family)
	return answer(e, nil, err)
}

func (a API) sortLabels(e *core.RequestEvent) error {
	var in struct {
		Labels []struct {
			Label   string `json:"label"`
			Product string `json:"product"`
			Family  string `json:"family"`
		} `json:"labels"`
	}
	if err := e.BindBody(&in); err != nil {
		return e.BadRequestError("", err)
	}
	batch := make([]application.LabelNames, 0, len(in.Labels))
	for _, l := range in.Labels {
		batch = append(batch, application.LabelNames{Label: l.Label, Product: l.Product, Family: l.Family})
	}
	return answer(e, nil, a.Sorting.AssignAll(e.Request.Context(), batch))
}

func (a API) forgetLabels(e *core.RequestEvent) error {
	var in struct {
		Labels []string `json:"labels"`
	}
	if err := e.BindBody(&in); err != nil {
		return e.BadRequestError("", err)
	}
	return answer(e, nil, a.Sorting.Forget(e.Request.Context(), in.Labels))
}

func (a API) itemInsight(e *core.RequestEvent) error {
	type bought struct {
		On string `json:"on"`
		// Quantity is in packs of the product.
		Quantity float64 `json:"quantity"`
	}
	type price struct {
		On    string `json:"on"`
		Cents int    `json:"cents"`
	}
	type source struct {
		Label    string          `json:"label"`
		Retailer domain.Retailer `json:"retailer"`
		Count    int             `json:"count"`
		// Number and At are those of the latest receipt.
		Number string `json:"number"`
		At     string `json:"at"`
	}
	type product struct {
		ID      string   `json:"id"`
		Name    string   `json:"name"`
		Labels  []string `json:"labels"`
		Sources []source `json:"sources"`
		Bought  []bought `json:"bought"`
		PerKilo bool     `json:"perKilo"`
		Prices  []price  `json:"prices"`
	}
	i, err := a.Insights.Item(e.Request.Context(), e.Request.PathValue("id"))
	if err != nil {
		return answer(e, nil, err)
	}
	products := make([]product, 0, len(i.Products))
	for _, p := range i.Products {
		purchases := make([]bought, 0, len(p.Bought))
		for _, b := range p.Bought {
			purchases = append(purchases, bought{On: b.On.String(), Quantity: b.Quantity})
		}
		prices := make([]price, 0, len(p.Prices))
		for _, at := range p.Prices {
			prices = append(prices, price{On: at.On.String(), Cents: at.Cents})
		}
		sources := make([]source, 0, len(p.Sources))
		for _, s := range p.Sources {
			sources = append(sources, source{Label: s.Label, Retailer: s.Retailer, Count: s.Count,
				Number: s.LastReceipt, At: s.LastAt.Format(time.RFC3339)})
		}
		products = append(products, product{ID: p.ID, Name: p.Name, Labels: p.Labels, Sources: sources, Bought: purchases, PerKilo: p.PerKilo, Prices: prices})
	}
	return e.JSON(http.StatusOK, map[string]any{
		"shelf": toShelf(application.Shelf{Forecast: i.Forecast}), "trend": string(i.Trend),
		"products": products, "listed": i.Listed,
	})
}

// placeSpendJSON is what was spent in an aisle, or in a department.
type placeSpendJSON struct {
	Name          string            `json:"name"`
	Cents         int               `json:"cents"`
	Families      []familySpendJSON `json:"families"`
	UnsortedCents int               `json:"unsortedCents"`
	IgnoredCents  int               `json:"ignoredCents"`
}

type familySpendJSON struct {
	ItemID string `json:"itemId"`
	Name   string `json:"name"`
	Cents  int    `json:"cents"`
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
	places := make([]placeSpendJSON, 0, len(o.Spending.Places))
	for _, p := range o.Spending.Places {
		place := placeSpendJSON{Name: p.Name, Cents: p.AmountCents, UnsortedCents: p.UnsortedCents,
			IgnoredCents: p.IgnoredCents, Families: []familySpendJSON{}}
		for _, f := range p.Families {
			place.Families = append(place.Families, familySpendJSON{ItemID: f.ItemID, Name: f.Name, Cents: f.AmountCents})
		}
		places = append(places, place)
	}
	since := ""
	if o.Since != nil {
		since = o.Since.String()
	}
	return e.JSON(http.StatusOK, map[string]any{
		"receipts": o.Receipts, "since": since, "averageBasketCents": o.AverageBasketCents,
		"tripsPerMonth": o.TripsPerMonth, "months": months,
		"spending": map[string]any{"cents": o.Spending.AmountCents, "places": places},
	})
}

// imports returns the mails that could not be read: a change of format must show.
func (a API) imports(e *core.RequestEvent) error {
	traces, err := a.Imports.List(e.Request.Context())
	failed, last := []mailJSON{}, ""
	for _, t := range traces {
		last = t.At.Format(time.RFC3339)
		if t.Status == domain.ImportFailed {
			failed = append(failed, toMail(t))
		}
	}
	return answer(e, map[string]any{"last": last, "failed": failed}, err)
}

// shownScans is the number of collections listed on screen.
const shownScans = 20

type stepJSON struct {
	Name  string `json:"name"`
	State string `json:"state"`
	Ms    int64  `json:"ms"`
}

type scanJSON struct {
	ID           string     `json:"id"`
	Origin       string     `json:"origin"`
	Status       string     `json:"status"`
	StartedAt    string     `json:"startedAt"`
	Ms           int64      `json:"ms"`
	Error        string     `json:"error"`
	Steps        []stepJSON `json:"steps"`
	Found        int        `json:"found"`
	New          int        `json:"new"`
	Read         int        `json:"read"`
	Unreadable   int        `json:"unreadable"`
	Imported     int        `json:"imported"`
	Known        int        `json:"known"`
	Removed      int        `json:"removed"`
	Reread       int        `json:"reread"`
	StillInvalid int        `json:"stillInvalid"`
	Shops        []shopJSON `json:"shops"`
}

type shopJSON struct {
	Retailer domain.Retailer `json:"retailer"`
	Banner   domain.Banner   `json:"banner"`
}

var stepNames = [domain.ScanSteps]string{"open", "search", "read", "save", "settle"}

func toScan(r domain.ScanRun) scanJSON {
	out := scanJSON{ID: r.ID, Origin: string(r.Origin), Status: string(r.Status), StartedAt: r.StartedAt.Format(time.RFC3339),
		Error: r.Error, Found: r.Counts.Found, New: r.Counts.New, Read: r.Counts.Read, Unreadable: r.Counts.Unreadable,
		Imported: r.Counts.Imported, Known: r.Counts.Known, Removed: r.Counts.Removed,
		Reread: r.Counts.Reread, StillInvalid: r.Counts.StillInvalid, Shops: []shopJSON{}}
	for _, s := range r.Shops {
		out.Shops = append(out.Shops, shopJSON(s))
	}
	if !r.EndedAt.IsZero() {
		out.Ms = r.EndedAt.Sub(r.StartedAt).Milliseconds()
	}
	for i, s := range r.Steps {
		out.Steps = append(out.Steps, stepJSON{Name: stepNames[i], State: string(s.State), Ms: s.Duration.Milliseconds()})
	}
	return out
}

// scan starts a collection and answers at once: the app follows it with scanRun.
func (a API) scan(e *core.RequestEvent) error {
	var in struct {
		WithoutDMARC bool `json:"withoutDmarc"`
	}
	if err := e.BindBody(&in); err != nil {
		return e.BadRequestError("", err)
	}
	if in.WithoutDMARC {
		run, err := a.Collect.StartWithoutDMARC(e.Request.Context(), a.Ended)
		return started(e, run, err)
	}
	run, err := a.Collect.Start(e.Request.Context(), domain.ScanFromApp, a.Ended)
	return started(e, run, err)
}

func (a API) rereadReceipts(e *core.RequestEvent) error {
	run, err := a.Collect.StartRereadingAll(e.Request.Context(), a.Ended)
	return started(e, run, err)
}

// started answers with the collection that runs from now on.
func started(e *core.RequestEvent, run domain.ScanRun, err error) error {
	if err != nil {
		return answer(e, nil, err)
	}
	return e.JSON(http.StatusAccepted, map[string]string{"id": run.ID})
}

func (a API) scans(e *core.RequestEvent) error {
	runs, err := a.Collect.List(e.Request.Context(), shownScans)
	out := make([]scanJSON, 0, len(runs))
	for _, r := range runs {
		out = append(out, toScan(r))
	}
	return answer(e, out, err)
}

func (a API) scanRun(e *core.RequestEvent) error {
	run, err := a.Collect.Get(e.Request.Context(), e.Request.PathValue("id"))
	return answer(e, toScan(run), err)
}
