// Command placard is the composition root: it builds the adapters, gives them to the use
// cases and starts PocketBase (ADR 0001, ADR 0002).
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"ganigeorgiev.com/pocketbase/pocketbase"
	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"github.com/spf13/cobra"

	"github.com/yroffin/placard/internal/application"
	"github.com/yroffin/placard/internal/domain"
	"github.com/yroffin/placard/internal/infrastructure/clock"
	"github.com/yroffin/placard/internal/infrastructure/demo"
	"github.com/yroffin/placard/internal/infrastructure/httpapi"
	"github.com/yroffin/placard/internal/infrastructure/mail"
	"github.com/yroffin/placard/internal/infrastructure/needs"
	store "github.com/yroffin/placard/internal/infrastructure/pocketbase"
	"github.com/yroffin/placard/internal/infrastructure/receiptmail"
	"github.com/yroffin/placard/internal/infrastructure/settings"
	_ "github.com/yroffin/placard/migrations"
	"github.com/yroffin/placard/web"
)

const (
	discoveryTimeout = 15 * time.Second
	stopTimeout      = 3 * time.Second
)

func main() {
	app := pocketbase.New()
	app.OnServe().BindFunc(func(se *core.ServeEvent) error {
		s, err := settings.Load(os.Getenv)
		if err != nil {
			return err
		}
		if err := wire(se, s); err != nil {
			return err
		}
		return se.Next()
	})
	app.RootCmd.AddCommand(importCommand(app), demoCommand(app))
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
}

func wire(se *core.ServeEvent, s settings.Settings) error {
	app := se.App
	store.GuardSignIn(app, s)
	store.FollowName(app)
	var issuer store.Issuer
	if !s.Demo {
		ctx, cancel := context.WithTimeout(context.Background(), discoveryTimeout)
		defer cancel()
		found, err := store.DiscoverIssuer(ctx, http.DefaultClient, s.OIDCIssuer)
		if err != nil {
			return err
		}
		issuer = found
	}
	if err := store.ConfigureAuth(app, s, issuer); err != nil {
		return fmt.Errorf("configure sign-in: %w", err)
	}
	dist, err := web.Dist()
	if err != nil {
		return err
	}

	var mailbox domain.Mailbox
	if s.HasMailbox() {
		mailbox = mail.IMAP{Address: s.IMAPAddress, User: s.IMAPUser, Password: s.IMAPPassword,
			Folder: s.IMAPMailbox, Sender: receiptmail.ShopSender, Forward: s.ForwardAddress(), Allows: s.Allows, MaxDays: s.ScanMaxDays}
	}
	vocabulary, err := needs.Load(app.DataDir())
	if err != nil {
		return err
	}
	layout, err := needs.Layout()
	if err != nil {
		return err
	}
	api := buildAPI(app, mailbox, s, vocabulary, layout)
	api.Allows, api.ScanMaxDays, api.AcceptWithoutDMARC = s.Allows, s.ScanMaxDays, s.AcceptWithoutDMARC
	if mailbox != nil {
		api.ForwardTo = s.ForwardAddress()
	}
	api.Ended = func(run domain.ScanRun, err error) {
		if err != nil {
			app.Logger().Error("receipt collection", "error", err)
		}
		app.Logger().Info("receipt collection", "origin", run.Origin, "status", run.Status, "reason", run.Error,
			"imported", run.Counts.Imported, "unreadable", run.Counts.Unreadable)
	}
	if err := api.Collect.Recover(context.Background()); err != nil {
		return fmt.Errorf("close the interrupted collections: %w", err)
	}
	app.OnTerminate().BindFunc(func(e *core.TerminateEvent) error {
		// Before PocketBase closes its database.
		ctx, cancel := context.WithTimeout(context.Background(), stopTimeout)
		defer cancel()
		api.Collect.Stop(ctx)
		return e.Next()
	})
	api.Register(se)
	httpapi.RegisterStatic(se, dist)

	if mailbox == nil {
		app.Logger().Warn("no receipt can be collected: IMAP_USER and IMAP_PASSWORD are not set")
		return nil
	}
	return schedule(app, api, s.ScanCron)
}

// schedule registers the automatic collection. An empty cron leaves only the button of the app.
func schedule(app core.App, api httpapi.API, cron string) error {
	if cron == "" {
		return nil
	}
	return app.Cron().Add("scan-receipts", cron, func() {
		_, err := api.Collect.Start(context.Background(), domain.ScanFromSchedule, api.Ended)
		if err != nil && !errors.Is(err, domain.ErrBusy) {
			app.Logger().Error("receipt collection not started", "error", err)
		}
	})
}

func buildAPI(app core.App, mailbox domain.Mailbox, s settings.Settings, vocabulary domain.Needs, layout domain.Layout) httpapi.API {
	receipts, imports := store.Receipts{App: app}, store.Imports{App: app}
	items, labels := store.Items{App: app}, store.Labels{App: app}
	signals, list := store.Signals{App: app}, store.ShoppingList{App: app}
	now := clock.System{}
	products := store.Products{App: app}
	purchases := application.Purchases{Receipts: receipts, Labels: labels, Products: products}
	settle := application.NewSettleList(list, purchases)
	aisles := store.Aisles{App: app}
	sorting := application.NewSorting(purchases, items, signals, list, settle, vocabulary)
	importer := application.NewImportReceipts(receiptmail.Reader{Location: now.Location(), Allows: s.Allows, AcceptWithoutDMARC: s.AcceptWithoutDMARC}, receipts, receipts, imports, settle, now)
	collect := application.NewCollect(mailbox, importer, store.Scans{App: app}, now)
	pantry := application.NewPantry(purchases, items, aisles, signals, list, now)
	return httpapi.API{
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
		Items:     items,
		Products:  products,
		Imports:   imports,
		Users:     store.UsersCollection,
	}
}

// importCommand reads exported mails: handy to try the app on a real receipt before
// giving it a mailbox.
func importCommand(app core.App) *cobra.Command {
	return &cobra.Command{
		Use:          "import mail.eml...",
		Short:        "Import receipts from exported mails",
		Args:         cobra.MinimumNArgs(1),
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := app.RunAllMigrations(); err != nil {
				return err
			}
			mails, err := mail.ReadFiles(args)
			if err != nil {
				return err
			}
			household, err := settings.Household(os.Getenv)
			if err != nil {
				return err
			}
			api := buildAPI(app, nil, household, domain.Needs{}, domain.Layout{}) // nothing is sorted here
			result, err := api.Import.ImportMails(cmd.Context(), mails)
			if err != nil {
				return err
			}
			cmd.Printf("%d imported, %d read again, %d already known, %d failed\n", result.Imported, result.Reread, result.Known, result.Failed)
			if result.Failed == 0 {
				return nil
			}
			traces, err := api.Imports.List(cmd.Context())
			if err != nil {
				return err
			}
			for _, t := range traces {
				if t.Status == domain.ImportFailed {
					cmd.Printf("  %s: %s\n", t.MessageID, t.Error)
				}
			}
			return errors.New("some mails could not be read")
		},
	}
}

func demoCommand(app core.App) *cobra.Command {
	return &cobra.Command{
		Use:          "demo",
		Short:        "Fill an empty database with invented receipts",
		Args:         cobra.NoArgs,
		SilenceUsage: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := app.RunAllMigrations(); err != nil {
				return err
			}
			password, err := demo.Fill(cmd.Context(), app, time.Now(), clock.Paris)
			if err != nil {
				return err
			}
			cmd.Printf("Demo account: %s\nPassword: %s\n", demo.Email, password)
			return nil
		},
	}
}
