package httpapi

import (
	"errors"
	"io"
	"net/http"

	"ganigeorgiev.com/pocketbase/pocketbase/core"
	"ganigeorgiev.com/pocketbase/pocketbase/tools/filesystem"

	"github.com/yroffin/placard/internal/application"
	"github.com/yroffin/placard/internal/domain"
)

// maxUploadBody leaves room for the largest upload and what surrounds its files.
const maxUploadBody = application.MaxUploadFiles*application.MaxUploadSize + 1<<20

type uploadedJSON struct {
	State     application.UploadState `json:"state"`
	Reason    string                  `json:"reason"`
	Receipt   receiptJSON             `json:"receipt"`
	Lines     []lineJSON              `json:"lines"`
	Replaces  bool                    `json:"replaces"`
	NewLabels []string                `json:"newLabels"`
}

func toUploaded(files []application.UploadedFile) []uploadedJSON {
	out := make([]uploadedJSON, 0, len(files))
	for _, f := range files {
		out = append(out, uploadedJSON{State: f.State, Reason: f.Reason, Receipt: toReceipt(domain.ArchivedReceipt{Receipt: f.Receipt}),
			Lines: toLines(f.Receipt.Lines), Replaces: f.Replaces, NewLabels: append([]string{}, f.NewLabels...)})
	}
	return out
}

func (a API) analyseFiles(e *core.RequestEvent) error {
	files, err := uploaded(e)
	if err != nil {
		return err
	}
	read, err := a.Upload.Analyse(e.Request.Context(), files)
	return answer(e, toUploaded(read), err)
}

func (a API) loadFiles(e *core.RequestEvent) error {
	files, err := uploaded(e)
	if err != nil {
		return err
	}
	read, err := a.Upload.Load(e.Request.Context(), files, a.Ended)
	return answer(e, toUploaded(read), err)
}

// uploaded reads the files of a request, in order. Their names are ignored.
func uploaded(e *core.RequestEvent) ([][]byte, error) {
	files, err := e.FindUploadedFiles("files")
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return nil, e.Error(http.StatusRequestEntityTooLarge, "", nil)
	}
	if err != nil {
		return nil, e.BadRequestError("no file", nil)
	}
	out := make([][]byte, 0, len(files))
	for _, f := range files {
		content, err := contentOf(f)
		if err != nil {
			return nil, e.InternalServerError("", err)
		}
		out = append(out, content)
	}
	return out, nil
}

// contentOf stops after the limit: the use case refuses what is longer.
func contentOf(f *filesystem.File) ([]byte, error) {
	reader, err := f.Reader.Open()
	if err != nil {
		return nil, err
	}
	defer func() { _ = reader.Close() }()
	return io.ReadAll(io.LimitReader(reader, application.MaxUploadSize+1))
}
