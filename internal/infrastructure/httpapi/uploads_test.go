package httpapi

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"regexp"
	"testing"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tests"

	"github.com/yroffin/placard/internal/application"
	"github.com/yroffin/placard/internal/domain"
)

// receiptPDF takes the PDF out of the mail of the fixtures.
func receiptPDF(t *testing.T) []byte {
	t.Helper()
	if _, err := exec.LookPath("pdftotext"); err != nil {
		t.Skip("pdftotext is not installed (poppler-utils)")
	}
	raw, err := os.ReadFile("../receiptmail/testdata/receipt.eml")
	if err != nil {
		t.Fatal(err)
	}
	encoded := regexp.MustCompile(`(?s)JVBERi[A-Za-z0-9+/=\s]+`).Find(raw)
	pdf, err := base64.StdEncoding.DecodeString(string(bytes.Join(bytes.Fields(encoded), nil)))
	if err != nil {
		t.Fatal(err)
	}
	return pdf
}

func TestUploadInTwoSteps(t *testing.T) {
	pdf := receiptPDF(t)
	app, err := tests.NewTestApp(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(app.Cleanup)
	api := build(app, nil)
	play := func(handler func(*core.RequestEvent) error, files ...[]byte) []uploadedJSON {
		t.Helper()
		var body bytes.Buffer
		form := multipart.NewWriter(&body)
		for _, content := range files {
			part, err := form.CreateFormFile("files", "secret name.pdf")
			if err != nil {
				t.Fatal(err)
			}
			_, _ = part.Write(content)
		}
		_ = form.Close()
		e := &core.RequestEvent{App: app}
		e.Request = httptest.NewRequest("POST", "/", &body)
		e.Request.Header.Set("Content-Type", form.FormDataContentType())
		answer := httptest.NewRecorder()
		e.Response = answer
		if err := handler(e); err != nil || answer.Code != http.StatusOK {
			t.Fatalf("got %d, %v", answer.Code, err)
		}
		var out []uploadedJSON
		if err := json.Unmarshal(answer.Body.Bytes(), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	receipts := func() []application.PlacedReceipt {
		all, err := api.Archive.List(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		return all
	}

	got := play(api.analyseFiles, pdf, []byte("not a pdf"))
	if len(got) != 2 || got[0].State != "ready" || got[0].Receipt.TotalCents != 3530 || len(got[0].Lines) != 4 || len(got[0].NewLabels) != 4 ||
		got[1].State != "unknown" || got[1].Reason == "" {
		t.Fatalf("got %+v", got)
	}
	if len(receipts()) != 0 {
		t.Fatal("the analysis wrote a receipt")
	}
	if got = play(api.loadFiles, pdf); got[0].State != "loaded" {
		t.Fatalf("got %+v", got)
	}
	all := receipts()
	if len(all) != 1 || all[0].Channel != domain.ChannelUpload || !all[0].HasPDF || all[0].Text == "" {
		t.Errorf("got %+v", all)
	}
	runs, err := api.Collect.List(t.Context(), 5)
	if err != nil || len(runs) != 1 || runs[0].Origin != domain.ScanFromUpload || len(toScan(runs[0]).Shops) != 1 {
		t.Errorf("got %+v, %v", runs, err)
	}
	if got = play(api.analyseFiles, pdf); got[0].State != "known" {
		t.Errorf("got %+v", got)
	}
}

func TestUploadWithoutFile(t *testing.T) {
	for _, url := range []string{"/api/placard/uploads", "/api/placard/uploads/analyse"} {
		run(t, ann, "POST", url, http.StatusBadRequest, `"status":400`)
	}
}
