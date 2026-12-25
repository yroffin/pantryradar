package application

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/yroffin/placard/internal/domain"
)

// collectTimeout bounds a collection; the first one may read years of mail.
const collectTimeout = 30 * time.Minute

var errCollectTimeout = fmt.Errorf("stopped after %d minutes", int(collectTimeout.Minutes()))

// Collect reads the new receipt mails of the mailbox in the background, one collection at
// a time, and keeps the history of its steps.
type Collect struct {
	mailbox  domain.Mailbox
	importer *ImportReceipts
	scans    domain.Scans
	clock    domain.Clock

	running sync.Mutex
	active  sync.WaitGroup
	// life ends when the server stops.
	life context.Context
	end  context.CancelCauseFunc
}

// NewCollect builds the use case. mailbox may be nil: nothing can be collected then.
func NewCollect(mailbox domain.Mailbox, importer *ImportReceipts, scans domain.Scans, clock domain.Clock) *Collect {
	life, end := context.WithCancelCause(context.Background())
	return &Collect{mailbox: mailbox, importer: importer, scans: scans, clock: clock, life: life, end: end}
}

// HasMailbox tells whether a collection is possible.
func (u *Collect) HasMailbox() bool { return u.mailbox != nil }

// Start begins a collection and returns at once. ended, when given, receives its result,
// and the error met while saving its history.
func (u *Collect) Start(ctx context.Context, origin domain.ScanOrigin, ended func(domain.ScanRun, error)) (domain.ScanRun, error) {
	return u.start(ctx, origin, asked{}, ended)
}

// StartWithoutDMARC begins a collection that accepts the mails signed by their shop without DMARC
// verdict, those already refused included (ADR 0025). The next ones follow the setting again.
func (u *Collect) StartWithoutDMARC(ctx context.Context, ended func(domain.ScanRun, error)) (domain.ScanRun, error) {
	return u.start(ctx, domain.ScanFromApp, asked{withoutDMARC: true}, ended)
}

// StartRereadingAll begins a collection that first reads every receipt again (ADR 0018). A receipt
// counts as before until its new reading takes its place.
func (u *Collect) StartRereadingAll(ctx context.Context, ended func(domain.ScanRun, error)) (domain.ScanRun, error) {
	return u.start(ctx, domain.ScanFromApp, asked{everyReceipt: true}, ended)
}

// asked is what one collection does more than the others.
type asked struct {
	// everyReceipt asks to read the valid receipts again too.
	everyReceipt bool
	withoutDMARC bool
}

func (u *Collect) start(ctx context.Context, origin domain.ScanOrigin, asked asked, ended func(domain.ScanRun, error)) (domain.ScanRun, error) {
	if u.mailbox == nil {
		return domain.ScanRun{}, domain.ErrNoMailbox
	}
	run, err := u.begin(ctx, domain.NewScanRun(origin, u.clock.Now()))
	if err != nil {
		return run, err
	}
	u.active.Go(func() {
		defer u.running.Unlock()
		// The request that started it may end: only the server and the clock stop it.
		ctx, cancel := context.WithTimeoutCause(u.life, collectTimeout, errCollectTimeout)
		defer cancel()
		c := collection{Collect: u, run: run, asked: asked}
		c.collect(ctx)
		if ended != nil {
			ended(c.run, c.saveErr)
		}
	})
	return run, nil
}

// begin saves a run and keeps the others out, until running is unlocked.
func (u *Collect) begin(ctx context.Context, run domain.ScanRun) (domain.ScanRun, error) {
	if u.life.Err() != nil {
		return domain.ScanRun{}, domain.ErrInterrupted
	}
	if !u.running.TryLock() {
		return domain.ScanRun{}, domain.ErrBusy
	}
	run, err := u.scans.Save(ctx, run)
	if err == nil {
		err = u.scans.Prune(ctx, domain.ScanHistory)
	}
	if err != nil {
		u.running.Unlock()
		return domain.ScanRun{}, fmt.Errorf("start a collection: %w", err)
	}
	return run, nil
}

// Wait returns once no collection runs.
func (u *Collect) Wait() { u.active.Wait() }

// Stop interrupts the collection in progress and waits for it, until ctx ends.
func (u *Collect) Stop(ctx context.Context) {
	u.end(domain.ErrInterrupted)
	done := make(chan struct{})
	go func() { u.Wait(); close(done) }()
	select {
	case <-done:
	case <-ctx.Done():
	}
}

// Recover closes the collections a brutal stop left running. To call at start only.
func (u *Collect) Recover(ctx context.Context) error {
	runs, err := u.scans.List(ctx, domain.ScanHistory)
	if err != nil {
		return err
	}
	for _, run := range runs {
		if run.Status != domain.ScanRunning {
			continue
		}
		run.Interrupt(u.clock.Now(), domain.ErrInterrupted.Error())
		if _, err := u.scans.Save(ctx, run); err != nil {
			return err
		}
	}
	return nil
}

// List returns the last collections, newest first.
func (u *Collect) List(ctx context.Context, limit int) ([]domain.ScanRun, error) {
	return u.scans.List(ctx, limit)
}

// Get returns one collection.
func (u *Collect) Get(ctx context.Context, id string) (domain.ScanRun, error) {
	return u.scans.Get(ctx, id)
}

// collection is a collection in progress.
type collection struct {
	*Collect
	run     domain.ScanRun
	asked   asked
	saveErr error
}

func (c *collection) collect(ctx context.Context) { c.perform(ctx, c.readMails) }

// perform reads receipts, updates the list and closes the run.
func (c *collection) perform(ctx context.Context, read func(context.Context)) {
	// A bug met on one mail must not take the whole app down.
	defer func() {
		if r := recover(); r != nil {
			c.run.Interrupt(c.clock.Now(), fmt.Sprintf("unexpected error: %v", r))
			c.save(ctx)
		}
	}()
	read(ctx)
	// Receipts saved before a failure are kept: the list must reflect them.
	if c.run.Error == "" || c.run.Counts.Imported > 0 || c.run.Counts.Reread > 0 {
		_ = c.step(context.WithoutCancel(ctx), domain.StepSettle, func(ctx context.Context) error {
			removed, err := c.importer.settle.Run(ctx)
			c.run.Counts.Removed = removed
			return err
		})
	}
	c.run.Finish(c.clock.Now())
	c.save(ctx)
}

func (c *collection) readMails(ctx context.Context) {
	var session domain.MailSession
	err := c.step(ctx, domain.StepOpen, func(ctx context.Context) (err error) {
		session, err = c.mailbox.Open(ctx)
		return err
	})
	if err != nil {
		return
	}
	defer func() { _ = session.Close() }()

	var toRead []domain.MailRef
	var toReread []string
	err = c.step(ctx, domain.StepSearch, func(ctx context.Context) error {
		settled, err := c.importer.settledMails(ctx, c.asked.withoutDMARC)
		if err != nil {
			return err
		}
		if toReread, err = c.importer.toReread(ctx, c.asked.everyReceipt); err != nil {
			return err
		}
		found, err := session.Search(ctx)
		if err != nil {
			return err
		}
		for _, ref := range found {
			if !settled[ref.MessageID] {
				toRead = append(toRead, ref)
			}
		}
		c.run.Counts.Found, c.run.Counts.New = len(found), len(toRead)
		return nil
	})
	if err != nil {
		return
	}

	c.run.Steps[domain.StepRead].State = domain.StepRunning
	for _, number := range toReread {
		if err := c.reread(ctx, number); err != nil {
			return
		}
	}
	for _, ref := range toRead {
		if err := c.importMail(ctx, session, ref); err != nil {
			return
		}
	}
	c.allRead(ctx)
}

// allRead ends the two steps that go together.
func (c *collection) allRead(ctx context.Context) {
	for _, step := range []domain.ScanStep{domain.StepRead, domain.StepSave} {
		c.run.Steps[step].State = domain.StepDone
	}
	c.save(ctx)
}

// reread reads a stored receipt again. A receipt that cannot be read is not an error.
func (c *collection) reread(ctx context.Context, number string) error {
	return c.step(ctx, domain.StepRead, func(ctx context.Context) error {
		replaced, err := c.importer.reread(ctx, number)
		switch {
		case err != nil:
			return err
		case replaced:
			c.run.Counts.Reread++
		default:
			c.run.Counts.StillInvalid++
		}
		return nil
	})
}

// importMail reads one mail, then saves its receipt. An unreadable mail is not an error.
func (c *collection) importMail(ctx context.Context, session domain.MailSession, ref domain.MailRef) error {
	var outcome readOutcome
	present := false
	err := c.step(ctx, domain.StepRead, func(ctx context.Context) error {
		mail, ok, err := session.Read(ctx, ref)
		if err != nil || !ok {
			return err
		}
		present = true
		mail.WithoutDMARC = c.asked.withoutDMARC
		outcome, err = c.importer.read(ctx, mail)
		if err != nil {
			return err
		}
		if outcome.trace.Status == domain.ImportFailed {
			c.run.Counts.Unreadable++
			c.run.Met(domain.Shop{Retailer: outcome.trace.Retailer, Banner: outcome.trace.Banner})
			return nil
		}
		c.run.Counts.Read++
		return nil
	})
	if err != nil || !present { // not present: deleted meanwhile
		return err
	}
	return c.step(ctx, domain.StepSave, func(ctx context.Context) error {
		what, err := c.importer.save(ctx, outcome)
		if err != nil {
			return err
		}
		c.count(what, outcome.receipt)
		return nil
	})
}

// count notes what became of a receipt.
func (c *collection) count(what saved, receipt domain.Receipt) {
	switch what {
	case savedNew:
		c.run.Counts.Imported++
	case savedAgain:
		c.run.Counts.Reread++
	case savedKnown:
		c.run.Counts.Known++
		return
	}
	c.run.Met(domain.Shop{Retailer: receipt.Retailer, Banner: receipt.Banner})
}

// step runs a part of a step: it notes its state, its duration and its failure.
func (c *collection) step(ctx context.Context, step domain.ScanStep, do func(context.Context) error) error {
	progress := &c.run.Steps[step]
	if progress.State != domain.StepRunning {
		progress.State = domain.StepRunning
		c.save(ctx)
	}
	start := c.clock.Now()
	err := do(ctx)
	if ctx.Err() != nil {
		err = context.Cause(ctx)
	}
	progress.Duration += c.clock.Now().Sub(start)
	switch {
	case err != nil:
		c.run.Fail(step, err.Error())
	case step != domain.StepRead && step != domain.StepSave: // these two end with the last mail
		progress.State = domain.StepDone
	}
	c.save(ctx)
	return err
}

// save writes the progress. A failure to do so must not cost a receipt: it is told at the end.
func (c *collection) save(ctx context.Context) {
	if _, err := c.scans.Save(context.WithoutCancel(ctx), c.run); err != nil {
		c.saveErr = errors.Join(errors.New("save the history of the collection"), err)
	}
}
