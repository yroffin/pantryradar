package domain

import (
	"cmp"
	"slices"
)

// Aisle is a part of the shop as the household draws it on the map (ADR 0021). Families stand in it.
type Aisle struct {
	ID   string
	Name string
	// Column and Rank are its place on the map: the ranks of a column go 0, 1, 2...
	Column int
	Rank   int
}

// MaxColumn is the last column of the map.
const MaxColumn = 99

// PlaceAisle puts an aisle at its column and rank among the others, which make room for it. An aisle
// already there leaves its former place. Without ID, it is the only one so in the result.
func PlaceAisle(aisles []Aisle, placed Aisle) []Aisle {
	return insertAisle(RemoveAisle(aisles, placed.ID), placed)
}

// AddAisles puts new aisles at their columns and ranks, one after the other. The others make room for them.
func AddAisles(aisles, added []Aisle) []Aisle {
	out := slices.Clone(aisles)
	for _, a := range added {
		out = insertAisle(out, a)
	}
	return out
}

func insertAisle(out []Aisle, placed Aisle) []Aisle {
	inColumn := 0
	for _, a := range out {
		if a.Column == placed.Column {
			inColumn++
		}
	}
	placed.Rank = min(max(placed.Rank, 0), inColumn)
	for i := range out {
		if out[i].Column == placed.Column && out[i].Rank >= placed.Rank {
			out[i].Rank++
		}
	}
	return append(out, placed)
}

// RemoveAisle takes an aisle out, and closes the gap in its column.
func RemoveAisle(aisles []Aisle, id string) []Aisle {
	out := slices.DeleteFunc(slices.Clone(aisles), func(a Aisle) bool { return a.ID == id })
	slices.SortStableFunc(out, func(a, b Aisle) int {
		return cmp.Or(cmp.Compare(a.Column, b.Column), cmp.Compare(a.Rank, b.Rank))
	})
	next := map[int]int{}
	for i := range out {
		out[i].Rank = next[out[i].Column]
		next[out[i].Column]++
	}
	return out
}

// AisleOf finds where a family stands: where someone placed it, else in the aisle named like the
// department where it is usually bought. False: nowhere, it waits in the reserve.
func AisleOf(item Item, department string, aisles []Aisle) (Aisle, bool) {
	i := slices.IndexFunc(aisles, func(a Aisle) bool { return a.ID == item.AisleID })
	if i < 0 && department != "" {
		i = slices.IndexFunc(aisles, func(a Aisle) bool { return SameName(a.Name, department) })
	}
	if i < 0 {
		return Aisle{}, false
	}
	return aisles[i], true
}

// AisleChange is a change of the map, written all or nothing.
type AisleChange struct {
	// Save lists the aisles to write. One without ID is created.
	Save []Aisle
	// Delete is the aisle to delete, if any.
	Delete string
	// ItemIDs are the families to place in the aisle Into, or in the one created when Into is "".
	// When none is created either, they go back to the reserve.
	ItemIDs []string
	Into    string
	// Stock places families in several aisles of Save at once.
	Stock []AisleStock
}

// AisleStock is the families to place in the aisle of this name.
type AisleStock struct {
	Aisle   string
	ItemIDs []string
}

// ProductMove puts a product in another family, all or nothing.
type ProductMove struct {
	Product Product
	// Family is created when it has no ID.
	Family Item
	// Emptied is the family to delete, "" when the former one stays.
	Emptied string
}
