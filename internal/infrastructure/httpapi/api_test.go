package httpapi

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"

	"github.com/yroffin/placard/internal/application"
	"github.com/yroffin/placard/internal/domain"
	"github.com/yroffin/placard/internal/infrastructure/clock"
	"github.com/yroffin/placard/internal/infrastructure/needs"
	store "github.com/yroffin/placard/internal/infrastructure/pocketbase"
	"github.com/yroffin/placard/internal/infrastructure/receiptmail"
	"github.com/yroffin/placard/internal/infrastructure/settings"
	_ "github.com/yroffin/placard/migrations"
)

// run plays one request as this user ("" for nobody) against a fresh app holding one
// receipt with the label BEURRE.
func run(t *testing.T, email, method, url string, status int, content ...string) {
	t.Helper()
	runWith(t, nil, email, method, url, status, content...)
}

func runWith(t *testing.T, box domain.Mailbox, email, method, url string, status int, content ...string) {
	t.Helper()
	runBody(t, box, "", email, method, url, status, content...)
}

func runBody(t *testing.T, box domain.Mailbox, body, email, method, url string, status int, content ...string) {
	t.Helper()
	runPrepared(t, nil, box, body, email, method, url, status, content...)
}

// runPrepared lets prepare, when given, add to the data of the app before the request.
func runPrepared(t *testing.T, prepare func(testing.TB, core.App), box domain.Mailbox, body, email, method, url string, status int, content ...string) {
	t.Helper()
	header := map[string]string{"Content-Type": "application/json"}
	(&tests.ApiScenario{
		Name: method + " " + url + " as " + email, Method: method, URL: url, Headers: header, Body: strings.NewReader(body),
		ExpectedStatus: status, ExpectedContent: content,
		TestAppFactory: func(tb testing.TB) *tests.TestApp {
			app, err := tests.NewTestApp(tb.TempDir())
			if err != nil {
				tb.Fatal(err)
			}
			if _, err := (store.Receipts{App: app}).Save(tb.Context(), domain.Reading{Receipt: domain.Receipt{Number: "1", PurchasedAt: time.Now(), Retailer: domain.RetailerCarrefour, Banner: domain.BannerMarket, Channel: domain.ChannelForwarded,
				TotalCents: 265, Lines: []domain.Line{{Label: "BEURRE", AmountCents: 265, Quantity: 1}}}}); err != nil {
				tb.Fatal(err)
			}
			if prepare != nil {
				prepare(tb, app)
			}
			// The production settings: closed users collection, our OpenID provider only.
			if err := store.ConfigureAuth(app, settings.Settings{OIDCClientID: "id", OIDCClientSecret: "dummy"},
				store.Issuer{URL: "https://team.example.com", AuthURL: "https://team.example.com/authorize",
					TokenURL: "https://team.example.com/token", JWKSURL: "https://team.example.com/keys"}); err != nil {
				tb.Fatal(err)
			}
			if email != "" {
				header["Authorization"] = token(tb, app, email)
			}
			app.OnServe().BindFunc(func(se *core.ServeEvent) error {
				api := build(se.App, box)
				api.Register(se)
				RegisterStatic(se, fstest.MapFS{
					"index.html":     {Data: []byte("<title>app</title>")},
					"assets/main.js": {Data: []byte("main")},
				})
				return se.Next()
			})
			return app
		},
		// A collection writes until it opens the mailbox: the database must live until then.
		AfterTestFunc: func(testing.TB, *tests.TestApp, *http.Response) {
			if slow, ok := box.(slowBox); ok {
				<-slow.opened
			}
		},
	}).Test(t)
}

func token(tb testing.TB, app core.App, email string) string {
	users, err := app.FindCollectionByNameOrId(store.UsersCollection)
	if err != nil {
		tb.Fatal(err)
	}
	user := core.NewRecord(users)
	user.SetEmail(email)
	user.SetRandomPassword()
	if err := app.Save(user); err != nil {
		tb.Fatal(err)
	}
	value, err := user.NewAuthToken()
	if err != nil {
		tb.Fatal(err)
	}
	return value
}

func build(app core.App, box domain.Mailbox) API {
	receipts, items, labels := store.Receipts{App: app}, store.Items{App: app}, store.Labels{App: app}
	signals, list, imports := store.Signals{App: app}, store.ShoppingList{App: app}, store.Imports{App: app}
	now := clock.System{}
	products := store.Products{App: app}
	purchases := application.Purchases{Receipts: receipts, Labels: labels, Products: products}
	settle := application.NewSettleList(list, purchases)
	aisles := store.Aisles{App: app}
	sorting := application.NewSorting(purchases, items, signals, list, settle, domain.Needs{})
	importer := application.NewImportReceipts(receiptmail.Reader{Location: clock.Paris}, receipts, receipts, imports, settle, now)
	collect := application.NewCollect(box, importer, store.Scans{App: app}, now)
	layout, err := needs.Layout()
	if err != nil {
		panic(err)
	}
	pantry := application.NewPantry(purchases, items, aisles, signals, list, now)
	return API{
		Pantry:    pantry,
		Shopping:  application.NewShopping(purchases, items, list, signals, now),
		Sorting:   sorting,
		Arranging: application.NewArranging(aisles, items, products, store.Arrangement{App: app}, sorting, settle),
		Stocking:  application.NewStocking(pantry, sorting, aisles, layout),
		Insights:  application.NewInsights(purchases, items, aisles, signals, list, now),
		Import:    importer,
		Collect:   collect,
		Upload:    application.NewUpload(collect, labels),
		Archive:   application.NewArchive(receipts, imports, purchases, items, aisles, now),
		Search:    application.NewSearch(receipts, labels, products, items),
		Items:     items, Products: products, Imports: imports, Users: store.UsersCollection,
		Allows: func(email string) bool { return email == "ann@example.com" },
	}
}

const ann = "ann@example.com"

func TestEveryRouteNeedsTheHousehold(t *testing.T) {
	for _, r := range [][2]string{
		{"GET", "me"}, {"GET", "pantry"}, {"GET", "items"}, {"PATCH", "items/x"}, {"GET", "items/x/insight"},
		{"POST", "items/x/signals"}, {"GET", "list"}, {"POST", "list"}, {"PATCH", "list/x"}, {"DELETE", "list/x"},
		{"GET", "labels"}, {"POST", "labels"}, {"POST", "labels/batch"}, {"GET", "labels/ignored"}, {"POST", "labels/forget"}, {"GET", "products"},
		{"GET", "aisles"}, {"POST", "aisles"}, {"GET", "aisles/proposal"}, {"POST", "aisles/stock"}, {"PATCH", "aisles/x"}, {"DELETE", "aisles/x"}, {"POST", "items/place"}, {"PATCH", "products/x"}, {"POST", "reset"}, {"POST", "products/x/move"},
		{"GET", "overview"}, {"GET", "imports"}, {"POST", "scan"}, {"POST", "uploads"}, {"POST", "uploads/analyse"},
		{"GET", "scans"}, {"GET", "scans/x"}, {"GET", "receipts"}, {"GET", "receipts/search?q=beurre"}, {"GET", "receipts/1"}, {"GET", "receipts/1/pdf"},
		{"POST", "receipts/1/invalidate"}, {"POST", "receipts/reread"}, {"GET", "imports/x/pdf"}, {"GET", "imports/x/text"}, {"GET", "imports/x/mail"},
	} {
		run(t, "", r[0], "/api/placard/"+r[1], http.StatusUnauthorized, `"status":401`)
		run(t, "eve@example.com", r[0], "/api/placard/"+r[1], http.StatusForbidden, "not allowed")
	}
}

func TestAnswers(t *testing.T) {
	run(t, ann, "GET", "/api/placard/labels", http.StatusOK, `"label":"BEURRE"`, `"count":1`, `"product":"beurre"`, `"family":"beurre"`, `"toCheck":[]`, `"familyToCheck":true`, `"similar":[]`, `"retailers":["carrefour"]`)
	run(t, ann, "GET", "/api/placard/labels/ignored", http.StatusOK, "[]")
	run(t, ann, "GET", "/api/placard/products", http.StatusOK, "[]")
	run(t, ann, "POST", "/api/placard/labels/forget", http.StatusBadRequest, `"status":400`)
	run(t, ann, "GET", "/api/placard/pantry", http.StatusOK, "[]")
	run(t, ann, "GET", "/api/placard/overview", http.StatusOK, `"receipts":1`, `"averageBasketCents":265`,
		`"spending":{`, `"cents":265`, `"places":[{"name":`, `"families":[]`, `"unsortedCents":265`, `"ignoredCents":0`)
	run(t, ann, "GET", "/api/placard/items/ghost/insight", http.StatusNotFound, `"status":404`)
	run(t, ann, "POST", "/api/placard/scan", http.StatusConflict, "mailbox")
	run(t, ann, "POST", "/api/placard/receipts/reread", http.StatusConflict, "mailbox")
	run(t, ann, "GET", "/api/placard/scans", http.StatusOK, "[]")
	run(t, ann, "GET", "/api/placard/scans/ghost", http.StatusNotFound, `"status":404`)
	run(t, ann, "GET", "/api/placard/me", http.StatusOK, `"canScan":false`, `"scanMaxDays":0`, `"acceptWithoutDmarc":false`, `"forwardTo":""`)
}

func TestThePantryNamesTheProducts(t *testing.T) {
	const at = "/api/placard/pantry"
	runPrepared(t, func(tb testing.TB, app core.App) {
		sorting := build(app, nil).Sorting
		if _, err := sorting.Assign(tb.Context(), "BEURRE", "beurre doux 250g", "beurre"); err != nil {
			tb.Fatal(err)
		}
	}, nil, "", ann, "GET", at, http.StatusOK, `"name":"beurre"`, `"products":[{"id":"`, `","name":"beurre doux 250g","family":"beurre"}]`)
	runPrepared(t, func(tb testing.TB, app core.App) {
		if err := build(app, nil).Shopping.AddByName(tb.Context(), "miel"); err != nil {
			tb.Fatal(err)
		}
	}, nil, "", ann, "GET", at, http.StatusOK, `"name":"miel"`, `"products":[]`, `"department":""`)
}

func TestBatchAnswers(t *testing.T) {
	const at = "/api/placard/labels/batch"
	row := func(label, product string) string {
		return `{"labels":[{"label":"` + label + `","product":"` + product + `","family":"beurre"}]}`
	}
	runBody(t, nil, row("BEURRE", "beurre doux"), ann, "POST", at, http.StatusNoContent)
	runBody(t, nil, row("BEURRE", ""), ann, "POST", at, http.StatusBadRequest, `"label":"BEURRE"`, `"reason":"name"`)
	runBody(t, nil, row("GHOST", "x"), ann, "POST", at, http.StatusNotFound, `"label":"GHOST"`, `"reason":"unknown"`)
	twice := strings.Replace(row("BEURRE", "x"), `]}`, `,{"label":"BEURRE","product":"x","family":"x"}]}`, 1)
	runBody(t, nil, twice, ann, "POST", at, http.StatusConflict, `"reason":"sorted"`)
	runBody(t, nil, `{"labels":[]}`, ann, "POST", at, http.StatusBadRequest, `"status":400`)
}

func TestReceiptAnswers(t *testing.T) {
	const at = "/api/placard/receipts"
	run(t, ann, "GET", at, http.StatusOK, `"number":"1"`, `"totalCents":265`, `"places":[{"name":"","cents":265}]`, `"invalidated":false`,
		`"retailer":"carrefour"`, `"banner":"market"`, `"channel":"forwarded"`)
	// No mail, text nor PDF: it opens all the same.
	run(t, ann, "GET", at+"/1", http.StatusOK, `"banner":"market"`, `"label":"BEURRE"`, `"unitPriceCents":265`, `"hasPdf":false`, `"text":""`, `"mails":[]`, `"readAt":""`)
	run(t, ann, "GET", at+"/1/pdf", http.StatusNotFound, `"status":404`)
	run(t, ann, "GET", at+"/ghost", http.StatusNotFound, `"status":404`)
	run(t, ann, "POST", at+"/1/invalidate", http.StatusNoContent)
	run(t, ann, "POST", at+"/ghost/invalidate", http.StatusNotFound, `"status":404`)
	for _, kind := range []string{"pdf", "text", "mail", "other"} {
		run(t, ann, "GET", "/api/placard/imports/ghost/"+kind, http.StatusNotFound, `"status":404`)
	}
}

func TestSearchAnswers(t *testing.T) {
	const at = "/api/placard/receipts/search"
	run(t, ann, "GET", at+"?q=beurre", http.StatusOK, `"place":"unsorted"`, `"itemId":""`, `"count":1`, `"cents":265`,
		`"label":"BEURRE"`, `"number":"1"`, `"retailer":"carrefour"`, `"banner":"market"`, `"invalidated":false`)
	run(t, ann, "GET", at+"?q=papier", http.StatusOK, "[]")
	run(t, ann, "GET", at, http.StatusBadRequest, `"status":400`)
	runPrepared(t, func(tb testing.TB, app core.App) {
		if _, err := build(app, nil).Sorting.Assign(tb.Context(), "BEURRE", "beurre doux 250g", "crèmerie"); err != nil {
			tb.Fatal(err)
		}
	}, nil, "", ann, "GET", at+"?q=doux", http.StatusOK, `"place":"jar"`, `"item":"crèmerie"`, `"product":"beurre doux 250g"`)
}

func TestSourceAnswers(t *testing.T) {
	const at = "/api/placard/items/family000000001/insight"
	runPrepared(t, func(tb testing.TB, app core.App) {
		items, err := app.FindCollectionByNameOrId("item")
		if err != nil {
			tb.Fatal(err)
		}
		family := core.NewRecord(items)
		family.Id = "family000000001"
		family.Set("name", "beurre")
		family.Set("kind", "cyclic")
		if err := app.Save(family); err != nil {
			tb.Fatal(err)
		}
		if _, err := build(app, nil).Sorting.Assign(tb.Context(), "BEURRE", "beurre doux", "beurre"); err != nil {
			tb.Fatal(err)
		}
	}, nil, "", ann, "GET", at, http.StatusOK, `"sources":[{"label":"BEURRE","retailer":"carrefour","count":1,"number":"1","at":"`)
	runPrepared(t, func(tb testing.TB, app core.App) {
		if err := (store.Imports{App: app}).Record(tb.Context(), domain.MailImport{MessageID: "m", Status: domain.ImportFailed, Error: "why",
			Channel: domain.ChannelForwarded, At: time.Now()}, domain.Sources{Subject: "Mon ticket", SentAt: time.Date(2026, 12, 18, 17, 0, 0, 0, time.UTC)}); err != nil {
			tb.Fatal(err)
		}
	}, nil, "", ann, "GET", "/api/placard/imports", http.StatusOK, `"subject":"Mon ticket","sentAt":"2026-12-18T17:00:00Z"`, `"retailer":""`, `"channel":"forwarded"`)
}

func TestDownload(t *testing.T) {
	answer := httptest.NewRecorder()
	e := &core.RequestEvent{}
	e.Response = answer
	if err := download(e, []byte("%PDF"), "application/pdf", "1.pdf", nil); err != nil {
		t.Fatal(err)
	}
	h := answer.Header()
	if answer.Body.String() != "%PDF" || h.Get("Content-Disposition") != "attachment; filename=1.pdf" ||
		h.Get("Content-Type") != "application/pdf" || h.Get("X-Content-Type-Options") != "nosniff" || h.Get("Cache-Control") != "private, no-store" {
		t.Errorf("got %q, %v", answer.Body, h)
	}
}

// oneMail holds the same mail for every collection.
type oneMail struct{ raw []byte }

func (b oneMail) Open(context.Context) (domain.MailSession, error) { return b, nil }
func (oneMail) Close() error                                       { return nil }
func (oneMail) Search(context.Context) ([]domain.MailRef, error) {
	return []domain.MailRef{{MessageID: "m"}}, nil
}
func (b oneMail) Read(context.Context, domain.MailRef) (domain.Mail, bool, error) {
	return domain.Mail{MessageID: "m", Raw: b.raw}, true, nil
}

func TestScanAcceptsMailsWithoutDMARCWhenAsked(t *testing.T) {
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext is not installed (poppler-utils)")
	}
	raw, err := os.ReadFile("../receiptmail/testdata/receipt.eml")
	if err != nil {
		t.Fatal(err)
	}
	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	api := build(app, oneMail{bytes.Replace(raw, []byte("dmarc=pass"), []byte("other=pass"), 1)})
	for _, c := range []struct {
		body string
		want domain.ImportStatus
	}{{"", domain.ImportFailed}, {`{"withoutDmarc":false}`, domain.ImportFailed}, {`{"withoutDmarc":true}`, domain.ImportDone}} {
		e := &core.RequestEvent{App: app}
		e.Request = httptest.NewRequest("POST", "/api/placard/scan", strings.NewReader(c.body))
		e.Request.Header.Set("Content-Type", "application/json")
		answer := httptest.NewRecorder()
		e.Response = answer
		if err := api.scan(e); err != nil || answer.Code != http.StatusAccepted {
			t.Fatalf("%q: got %d, %v", c.body, answer.Code, err)
		}
		api.Collect.Wait()
		if trace, err := api.Imports.Find(t.Context(), "m"); err != nil || trace.Status != c.want {
			t.Errorf("%q: got %+v, %v", c.body, trace, err)
		}
	}
}

// slowBox never answers before the test ends.
type slowBox struct{ opened, free chan struct{} }

func (b slowBox) Open(context.Context) (domain.MailSession, error) {
	close(b.opened)
	<-b.free
	return nil, errors.New("closed")
}

func TestScanAnswersBeforeTheMailboxDoes(t *testing.T) {
	// The database must outlive the collection: it is left running until the process ends.
	box := slowBox{make(chan struct{}), make(chan struct{})}
	runWith(t, box, ann, "POST", "/api/placard/scan", http.StatusAccepted, `"id":"`)
}

func TestReadingEveryReceiptAgainAnswersAtOnce(t *testing.T) {
	box := slowBox{make(chan struct{}), make(chan struct{})}
	runWith(t, box, ann, "POST", "/api/placard/receipts/reread", http.StatusAccepted, `"id":"`)
}

func TestCollectionsAreClosed(t *testing.T) {
	for _, c := range []string{"receipt", "receipt_line", "item", "product", "label", "stock_signal", "list_entry", "mail_import", "scan_run", "users"} {
		run(t, ann, "GET", "/api/collections/"+c+"/records", http.StatusForbidden, `"status":403`)
	}
}

func TestStaticFiles(t *testing.T) {
	run(t, "", "GET", "/", http.StatusOK, "<title>app</title>")
	run(t, "", "GET", "/habitudes", http.StatusOK, "<title>app</title>")
	run(t, "", "GET", "/api/nothing", http.StatusNotFound, `"status":404`)
}

func mustCollection(tb testing.TB, app core.App, name string) *core.Collection {
	tb.Helper()
	collection, err := app.FindCollectionByNameOrId(name)
	if err != nil {
		tb.Fatal(err)
	}
	return collection
}

func TestTheMapOverHTTP(t *testing.T) {
	prepare := func(tb testing.TB, app core.App) {
		item, err := (store.Items{App: app}).Save(tb.Context(), domain.Item{Name: "beurre", Kind: domain.KindCyclic})
		if err != nil {
			tb.Fatal(err)
		}
		honey := core.NewRecord(mustCollection(tb, app, "item"))
		honey.Id = "honey0000000001"
		honey.Set("name", "miel")
		honey.Set("kind", "cyclic")
		if err := app.Save(honey); err != nil {
			tb.Fatal(err)
		}
		for id, name := range map[string]string{"butter000000001": "beurre 250g", "butter000000002": "beurre 500g"} {
			product := core.NewRecord(mustCollection(tb, app, "product"))
			product.Id = id
			product.Set("name", name)
			product.Set("item", item.ID)
			if err := app.Save(product); err != nil {
				tb.Fatal(err)
			}
		}
		if err := (store.Aisles{App: app}).Change(tb.Context(), domain.AisleChange{
			Save: []domain.Aisle{{Name: "crémerie", Column: 1}}, ItemIDs: []string{item.ID}}); err != nil {
			tb.Fatal(err)
		}
	}
	withBread := func(tb testing.TB, app core.App) {
		prepare(tb, app)
		bread := core.NewRecord(mustCollection(tb, app, "item"))
		bread.Id = "bread0000000001"
		bread.Set("name", "pain")
		bread.Set("kind", "cyclic")
		aisles, err := (store.Aisles{App: app}).List(tb.Context())
		if err != nil {
			tb.Fatal(err)
		}
		bread.Set("aisle", aisles[0].ID)
		if err := app.Save(bread); err != nil {
			tb.Fatal(err)
		}
	}
	runPrepared(t, withBread, nil, `{"aisles":[{"name":"four","itemIds":["bread0000000001"]}]}`, ann, "POST", "/api/placard/aisles/stock", 409, `"moved":"pain"`)
	play := func(method, url, body string, status int, content ...string) {
		t.Helper()
		runPrepared(t, prepare, nil, body, ann, method, "/api/placard/"+url, status, content...)
	}
	play("GET", "aisles", "", 200, `"name":"crémerie"`, `"column":1`, `"rank":0`)
	play("GET", "pantry", "", 200, `"aisle":"crémerie"`, `"placed":true`)
	play("POST", "aisles", `{"name":"Eaux"}`, 200, `"name":"eaux"`)
	play("POST", "aisles", `{"name":"CREMERIE"}`, 409, `"taken":"crémerie"`)
	play("PATCH", "aisles/x", `{"name":"eaux"}`, 404, `"status":404`)
	play("DELETE", "aisles/x", "", 404, `"status":404`)
	play("GET", "aisles/proposal", "", 200, `"aisles":[]`, `"unknown":[{"itemId":"honey0000000001","name":"miel"`)
	play("POST", "aisles/stock", `{"aisles":[{"name":"Épicerie","column":2,"itemIds":["honey0000000001"]}]}`, 200, `"created":["`)
	play("POST", "aisles/stock", `{"aisles":[{"name":"CREMERIE","itemIds":["honey0000000001"]}]}`, 409, `"taken":"crémerie"`)
	play("POST", "aisles/stock", `{"aisles":[]}`, 400, `"status":400`)
	play("POST", "items/place", `{"itemIds":[]}`, 400, `"status":400`)
	play("POST", "items/place", `{"itemIds":["x"],"aisle":{"name":"eaux"}}`, 404, `"status":404`)
	play("PATCH", "products/butter000000001", `{"name":"Beurre doux 250g"}`, 204)
	play("PATCH", "products/butter000000001", `{"name":"BEURRE 500G"}`, 409, `"taken":"beurre 500g"`)
	play("PATCH", "products/butter000000001", `{"name":" "}`, 400, `"status":400`)
	play("PATCH", "products/x", `{"name":"miel"}`, 404, `"status":404`)
	play("POST", "products/x/move", `{"family":"BEURRE"}`, 409, `"taken":"beurre"`)
	play("POST", "reset", "", 204)
	play("PATCH", "items/honey0000000001", `{"name":"Miel de fleurs","kind":"cyclic"}`, 200, `"name":"miel de fleurs"`)
	play("PATCH", "items/honey0000000001", `{"name":"BEURRE","kind":"cyclic"}`, 409, `"taken":"beurre"`)
	play("POST", "products/x/move", `{"family":"sirop"}`, 404, `"status":404`)
}
