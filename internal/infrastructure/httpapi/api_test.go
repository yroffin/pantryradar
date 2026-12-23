package httpapi

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"testing/fstest"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"

	"github.com/yroffin/placard/internal/application"
	"github.com/yroffin/placard/internal/domain"
	"github.com/yroffin/placard/internal/infrastructure/clock"
	store "github.com/yroffin/placard/internal/infrastructure/pocketbase"
	"github.com/yroffin/placard/internal/infrastructure/settings"
	"github.com/yroffin/placard/internal/infrastructure/uticket"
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
	header := map[string]string{}
	(&tests.ApiScenario{
		Name: method + " " + url + " as " + email, Method: method, URL: url, Headers: header,
		ExpectedStatus: status, ExpectedContent: content,
		TestAppFactory: func(tb testing.TB) *tests.TestApp {
			app, err := tests.NewTestApp(tb.TempDir())
			if err != nil {
				tb.Fatal(err)
			}
			if _, err := (store.Receipts{App: app}).Save(tb.Context(), domain.Receipt{Number: "1", PurchasedAt: time.Now(),
				TotalCents: 265, Lines: []domain.Line{{Label: "BEURRE", AmountCents: 265, Quantity: 1}}}, nil); err != nil {
				tb.Fatal(err)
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
	settle := application.NewSettleList(list, receipts, labels)
	importer := application.NewImportReceipts(uticket.Reader{Location: clock.Paris}, receipts, imports, settle, now)
	return API{
		Pantry:   application.NewPantry(receipts, items, labels, signals, list, now),
		Shopping: application.NewShopping(items, list, signals, now),
		Sorting:  application.NewSorting(receipts, items, labels, settle),
		Insights: application.NewInsights(receipts, items, labels, signals, now),
		Import:   importer,
		Collect:  application.NewCollect(box, importer, store.Scans{App: app}, now),
		Items:    items, Imports: imports, Users: store.UsersCollection,
		Allows: func(email string) bool { return email == "ann@example.com" },
	}
}

const ann = "ann@example.com"

func TestEveryRouteNeedsTheHousehold(t *testing.T) {
	for _, r := range [][2]string{
		{"GET", "me"}, {"GET", "pantry"}, {"GET", "items"}, {"PATCH", "items/x"}, {"GET", "items/x/insight"},
		{"POST", "items/x/signals"}, {"GET", "list"}, {"POST", "list"}, {"PATCH", "list/x"}, {"DELETE", "list/x"},
		{"GET", "labels"}, {"POST", "labels"}, {"GET", "overview"}, {"GET", "imports"}, {"POST", "scan"},
		{"GET", "scans"}, {"GET", "scans/x"},
	} {
		run(t, "", r[0], "/api/placard/"+r[1], http.StatusUnauthorized, `"status":401`)
		run(t, "eve@example.com", r[0], "/api/placard/"+r[1], http.StatusForbidden, "not allowed")
	}
}

func TestAnswers(t *testing.T) {
	run(t, ann, "GET", "/api/placard/labels", http.StatusOK, `"label":"BEURRE"`, `"count":1`)
	run(t, ann, "GET", "/api/placard/pantry", http.StatusOK, "[]")
	run(t, ann, "GET", "/api/placard/overview", http.StatusOK, `"receipts":1`, `"averageBasketCents":265`)
	run(t, ann, "GET", "/api/placard/items/ghost/insight", http.StatusNotFound, `"status":404`)
	run(t, ann, "POST", "/api/placard/scan", http.StatusConflict, "mailbox")
	run(t, ann, "GET", "/api/placard/scans", http.StatusOK, "[]")
	run(t, ann, "GET", "/api/placard/scans/ghost", http.StatusNotFound, `"status":404`)
	run(t, ann, "GET", "/api/placard/me", http.StatusOK, `"canScan":false`, `"scanMaxDays":0`)
}

// slowBox never answers before the test ends.
type slowBox struct{ free chan struct{} }

func (b slowBox) Open(context.Context) (domain.MailSession, error) {
	<-b.free
	return nil, errors.New("closed")
}

func TestScanAnswersBeforeTheMailboxDoes(t *testing.T) {
	// The database must outlive the collection: it is left running until the process ends.
	runWith(t, slowBox{make(chan struct{})}, ann, "POST", "/api/placard/scan", http.StatusAccepted, `"id":"`)
}

func TestCollectionsAreClosed(t *testing.T) {
	for _, c := range []string{"receipt", "receipt_line", "item", "label", "stock_signal", "list_entry", "mail_import", "scan_run", "users"} {
		run(t, ann, "GET", "/api/collections/"+c+"/records", http.StatusForbidden, `"status":403`)
	}
}

func TestStaticFiles(t *testing.T) {
	run(t, "", "GET", "/", http.StatusOK, "<title>app</title>")
	run(t, "", "GET", "/habitudes", http.StatusOK, "<title>app</title>")
	run(t, "", "GET", "/api/nothing", http.StatusNotFound, `"status":404`)
}
