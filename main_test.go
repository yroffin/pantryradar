package main

import (
	"context"
	"errors"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/tests"

	"github.com/yroffin/placard/internal/domain"
	"github.com/yroffin/placard/internal/infrastructure/settings"
)

type closedBox struct{}

func (closedBox) Open(context.Context) (domain.MailSession, error) { return nil, errors.New("closed") }

func TestSchedule(t *testing.T) {
	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	api := buildAPI(app, closedBox{}, settings.Settings{}, domain.Needs{}, domain.Layout{})
	find := func() func() {
		for _, j := range app.Cron().Jobs() {
			if j.Id() == "scan-receipts" {
				return j.Run
			}
		}
		return nil
	}

	if err := schedule(app, api, ""); err != nil || find() != nil {
		t.Fatalf("no job must be registered: %v", err)
	}
	if err := schedule(app, api, "7 * * * *"); err != nil || find() == nil {
		t.Fatalf("the job is missing: %v", err)
	}
	find()()
	api.Collect.Wait()
	runs, err := api.Collect.List(t.Context(), 10)
	if err != nil || len(runs) != 1 || runs[0].Origin != domain.ScanFromSchedule || runs[0].Status != domain.ScanFailed {
		t.Errorf("got %+v, %v", runs, err)
	}
	if err := schedule(app, api, "every hour"); err == nil {
		t.Error("a wrong schedule must be refused")
	}
}
