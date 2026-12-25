package domain

import "errors"

// ErrNotFound is returned when an item or a list entry does not exist.
var ErrNotFound = errors.New("not found")

// ErrBusy is returned when a scan is already running.
var ErrBusy = errors.New("a scan is already running")

// ErrNumberTaken is returned when a new reading gives the number of another receipt.
var ErrNumberTaken = errors.New("the new reading gives the number of another receipt")

// ErrInterrupted is the reason of a collection cut by a stop of the server.
var ErrInterrupted = errors.New("interrupted: the server stopped")

// ErrNoMailbox is returned when no mailbox is configured.
var ErrNoMailbox = errors.New("no mailbox configured")

// Refusal is why a label of a batch cannot be sorted.
type Refusal string

const (
	// RefusedUnknown is a label that was never printed.
	RefusedUnknown Refusal = "unknown"
	// RefusedSorted is a label already sorted or ignored, or given twice.
	RefusedSorted Refusal = "sorted"
	// RefusedName is a name empty or too long.
	RefusedName Refusal = "name"
	// RefusedFamily is a new product given two families.
	RefusedFamily Refusal = "family"
)

// LabelError tells which label of a batch is refused, and why.
type LabelError struct {
	Label  string
	Reason Refusal
}

func (e LabelError) Error() string { return "label " + e.Label + ": " + string(e.Reason) }

// TakenError refuses a name that another aisle, family or product has.
type TakenError struct{ Name string }

func (e TakenError) Error() string { return "the name is taken: " + e.Name }

// MovedError refuses a family that left the reserve since it was proposed.
type MovedError struct{ Name string }

func (e MovedError) Error() string { return "the family has left the reserve: " + e.Name }

// InvalidError is an input refused by a rule of the domain.
type InvalidError struct{ Reason string }

func (e InvalidError) Error() string { return e.Reason }

// Invalid returns an InvalidError.
func Invalid(reason string) error { return InvalidError{Reason: reason} }
