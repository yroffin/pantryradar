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

// InvalidError is an input refused by a rule of the domain.
type InvalidError struct{ Reason string }

func (e InvalidError) Error() string { return e.Reason }

// Invalid returns an InvalidError.
func Invalid(reason string) error { return InvalidError{Reason: reason} }
