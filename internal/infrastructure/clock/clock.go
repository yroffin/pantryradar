// Package clock gives the real time, in the household's time zone.
package clock

import (
	"time"
	_ "time/tzdata" // the final image has no time zone database
)

// Paris is the time zone of the receipts and of the household.
var Paris = mustLoad("Europe/Paris")

func mustLoad(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err) // the database is embedded: this cannot happen
	}
	return loc
}

// System is the clock of the machine.
type System struct{}

// Now returns the current time.
func (System) Now() time.Time { return time.Now() }

// Location returns the time zone of the household.
func (System) Location() *time.Location { return Paris }
