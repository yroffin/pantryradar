package application

import (
	"context"
	"errors"

	"github.com/yroffin/placard/internal/domain"
)

// The limits of an upload.
const (
	MaxUploadFiles = 20
	MaxUploadSize  = 5 << 20
)

// UploadState is what becomes of a file given in the app.
type UploadState string

// The states of a file.
const (
	// UploadReady is a receipt that can be loaded.
	UploadReady UploadState = "ready"
	// UploadLoaded is a receipt just written.
	UploadLoaded UploadState = "loaded"
	// UploadKnown is a receipt already there, or given twice.
	UploadKnown UploadState = "known"
	// UploadRefused is a file whose content cannot be trusted. Its reason tells why.
	UploadRefused UploadState = "refused"
	// UploadUnknown is a file of no known format.
	UploadUnknown UploadState = "unknown"
)

// UploadedFile is what was read in a file.
type UploadedFile struct {
	State  UploadState
	Reason string
	// Receipt tells only its retailer and banner when the file is refused.
	Receipt domain.Receipt
	// Replaces tells that it takes the place of an invalidated receipt.
	Replaces bool
	// NewLabels are the labels that nobody sorted nor ignored yet, each once.
	NewLabels []string
}

// Upload loads receipts from files, in two steps (ADR 0027): the analysis writes nothing, the loading
// analyses again and writes what is ready.
type Upload struct {
	collect *Collect
	labels  domain.Labels
}

// NewUpload builds the use case. It shares the history of the collections, and never runs beside one.
func NewUpload(collect *Collect, labels domain.Labels) *Upload {
	return &Upload{collect: collect, labels: labels}
}

func checkFiles(files [][]byte) error {
	if len(files) == 0 {
		return domain.Invalid("no file")
	}
	if len(files) > MaxUploadFiles {
		return domain.Invalid("too many files")
	}
	return nil
}

// Analyse tells what each file holds, in the same order. Nothing is written.
func (u *Upload) Analyse(ctx context.Context, files [][]byte) ([]UploadedFile, error) {
	if err := checkFiles(files); err != nil {
		return nil, err
	}
	links, err := u.labels.List(ctx)
	if err != nil {
		return nil, err
	}
	out, seen := make([]UploadedFile, 0, len(files)), map[string]bool{}
	for _, content := range files {
		file, _, err := u.examine(ctx, content, links)
		if err != nil {
			return nil, err
		}
		if file.State == UploadReady {
			if seen[file.Receipt.Number] {
				file.State = UploadKnown
			}
			seen[file.Receipt.Number] = true
		}
		out = append(out, file)
	}
	return out, nil
}

// Load writes the receipts of the files, each one whole or not at all. Someone who closes the app does not
// stop it. ended is that of Collect.Start.
func (u *Upload) Load(ctx context.Context, files [][]byte, ended func(domain.ScanRun, error)) ([]UploadedFile, error) {
	if err := checkFiles(files); err != nil {
		return nil, err
	}
	links, err := u.labels.List(ctx)
	if err != nil {
		return nil, err
	}
	run, err := u.collect.begin(ctx, domain.NewUploadRun(u.collect.clock.Now()))
	if err != nil {
		return nil, err
	}
	defer u.collect.running.Unlock()
	u.collect.active.Add(1)
	defer u.collect.active.Done()
	work, cancel := context.WithTimeoutCause(u.collect.life, collectTimeout, errCollectTimeout)
	defer cancel()

	c := collection{Collect: u.collect, run: run}
	c.run.Counts.Found, c.run.Counts.New = len(files), len(files)
	out := make([]UploadedFile, 0, len(files))
	c.perform(work, func(ctx context.Context) {
		for _, content := range files {
			file, err := u.loadOne(ctx, &c, content, links)
			if err != nil {
				return
			}
			out = append(out, file)
		}
		c.allRead(ctx)
	})
	if ended != nil {
		ended(c.run, c.saveErr)
	}
	if c.run.Error != "" {
		return nil, errors.New(c.run.Error)
	}
	return out, nil
}

func (u *Upload) loadOne(ctx context.Context, c *collection, content []byte, links map[string]string) (UploadedFile, error) {
	var file UploadedFile
	var reading domain.Reading
	err := c.step(ctx, domain.StepRead, func(ctx context.Context) (err error) {
		if file, reading, err = u.examine(ctx, content, links); err != nil {
			return err
		}
		switch file.State {
		case UploadRefused, UploadUnknown:
			c.run.Counts.Unreadable++
			c.run.Met(domain.Shop{Retailer: file.Receipt.Retailer, Banner: file.Receipt.Banner})
		default:
			c.run.Counts.Read++
		}
		if file.State == UploadKnown {
			c.run.Counts.Known++
		}
		return nil
	})
	if err != nil || file.State != UploadReady {
		return file, err
	}
	err = c.step(ctx, domain.StepSave, func(ctx context.Context) error {
		what, err := c.importer.saveReceipt(ctx, "", reading)
		if err != nil {
			return err
		}
		c.count(what, reading.Receipt)
		file.State = UploadLoaded
		if what == savedKnown {
			file.State = UploadKnown
		}
		return nil
	})
	return file, err
}

// examine reads a file and compares it with the receipts already there. It never fails on a bad file.
func (u *Upload) examine(ctx context.Context, content []byte, links map[string]string) (UploadedFile, domain.Reading, error) {
	importer := u.collect.importer
	if len(content) > MaxUploadSize {
		return UploadedFile{State: UploadRefused, Reason: "the file is too big"}, domain.Reading{}, nil
	}
	receipt, sources, err := importer.reader.ReadPDF(ctx, content)
	if ctx.Err() != nil {
		return UploadedFile{}, domain.Reading{}, ctx.Err()
	}
	file := UploadedFile{State: UploadReady, Receipt: receipt}
	if err != nil {
		file.State, file.Reason = UploadRefused, err.Error()
		if receipt.Retailer == "" { // no format recognised it
			file.State = UploadUnknown
		}
		return file, domain.Reading{}, nil
	}
	old, err := importer.archive.Get(ctx, receipt.Number)
	switch {
	case errors.Is(err, domain.ErrNotFound):
	case err != nil:
		return UploadedFile{}, domain.Reading{}, err
	case old.Invalidated:
		file.Replaces = true
	default:
		file.State = UploadKnown
	}
	seen := map[string]bool{}
	for _, l := range receipt.Lines {
		if _, sorted := links[l.Label]; !sorted && !seen[l.Label] {
			seen[l.Label] = true
			file.NewLabels = append(file.NewLabels, l.Label)
		}
	}
	receipt.Channel = domain.ChannelUpload
	return file, domain.Reading{Receipt: receipt, Sources: sources, ReaderVersion: importer.reader.Version(), At: u.collect.clock.Now()}, nil
}
