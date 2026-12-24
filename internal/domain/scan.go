package domain

import "time"

// ScanHistory is the number of collections kept.
const ScanHistory = 100

// ScanOrigin tells who started a collection.
type ScanOrigin string

// The origins of a collection.
const (
	ScanFromApp      ScanOrigin = "app"
	ScanFromSchedule ScanOrigin = "schedule"
)

// ScanStatus is the result of a collection.
type ScanStatus string

// The results of a collection. It is incomplete when it reached the end with mails or
// receipts that could not be read.
const (
	ScanRunning    ScanStatus = "running"
	ScanDone       ScanStatus = "done"
	ScanIncomplete ScanStatus = "incomplete"
	ScanFailed     ScanStatus = "failed"
)

// StepState is where a step stands.
type StepState string

// The states of a step. A step is skipped when a previous one failed.
const (
	StepWaiting StepState = "waiting"
	StepRunning StepState = "running"
	StepDone    StepState = "done"
	StepFailed  StepState = "failed"
	StepSkipped StepState = "skipped"
)

// ScanStep is the position of a step in a collection.
type ScanStep int

// The steps of a collection, in order. Reading and saving go together, mail by mail.
const (
	StepOpen ScanStep = iota
	StepSearch
	StepRead
	StepSave
	StepSettle
	ScanSteps // the number of steps
)

// StepProgress is the state of a step and the time spent in it.
type StepProgress struct {
	State    StepState
	Duration time.Duration
}

// ScanCounts is what a collection found and did.
type ScanCounts struct {
	// Found mails are in the mailbox; New ones have to be read.
	Found, New int
	// Read and Unreadable share the new mails.
	Read, Unreadable int
	// Imported and Known share the mails read.
	Imported, Known int
	// Reread receipts were replaced by a new reading; StillInvalid ones could not be read again,
	// and stay as they were: invalidated, or valid when every receipt is read again.
	Reread, StillInvalid int
	// Removed is the number of entries taken off the shopping list.
	Removed int
}

// ScanRun is one collection of the receipt mails.
type ScanRun struct {
	ID        string
	Origin    ScanOrigin
	Status    ScanStatus
	StartedAt time.Time
	// EndedAt is zero while the collection runs.
	EndedAt time.Time
	// Error is the reason of a failure.
	Error  string
	Steps  [ScanSteps]StepProgress
	Counts ScanCounts
}

// NewScanRun starts a collection.
func NewScanRun(origin ScanOrigin, now time.Time) ScanRun {
	run := ScanRun{Origin: origin, Status: ScanRunning, StartedAt: now}
	for i := range run.Steps {
		run.Steps[i].State = StepWaiting
	}
	return run
}

// Fail notes the reason of a failure and the step where it happened.
func (r *ScanRun) Fail(step ScanStep, reason string) {
	r.Steps[step].State = StepFailed
	if r.Error == "" {
		r.Error = reason
	}
}

// Finish closes the collection: its result follows from its steps and its counts.
func (r *ScanRun) Finish(now time.Time) {
	r.EndedAt = now
	r.Status = ScanDone
	if r.Counts.Unreadable > 0 || r.Counts.StillInvalid > 0 {
		r.Status = ScanIncomplete
	}
	for i := range r.Steps {
		switch r.Steps[i].State {
		case StepFailed:
			r.Status = ScanFailed
		case StepWaiting:
			r.Steps[i].State = StepSkipped
		case StepRunning:
			r.Steps[i].State = StepDone
		}
	}
}

// Interrupt closes a collection that could not reach its end.
func (r *ScanRun) Interrupt(now time.Time, reason string) {
	for i := range r.Steps {
		if s := r.Steps[i].State; s == StepRunning || s == StepWaiting {
			r.Fail(ScanStep(i), reason)
			break
		}
	}
	r.Finish(now)
	r.Status = ScanFailed
}
