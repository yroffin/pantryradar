package domain

import (
	"slices"
	"testing"
)

func TestDepartmentsAddUpInPrintedOrder(t *testing.T) {
	r := Receipt{TotalCents: 600, Lines: []Line{
		{Department: "OEUFS", AmountCents: 300, Quantity: 1}, {Department: "DIVERS", AmountCents: 100, Quantity: 2},
		{Department: "OEUFS", AmountCents: 200, Quantity: 3},
	}}
	want := []DepartmentAmount{{"OEUFS", 500}, {"DIVERS", 100}}
	if got := r.Departments(); !slices.Equal(got, want) || r.Pieces() != 6 {
		t.Errorf("got %+v, %d pieces", got, r.Pieces())
	}
}
