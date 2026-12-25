package httpapi

import (
	"ganigeorgiev.com/pocketbase/pocketbase/core"

	"github.com/yroffin/placard/internal/application"
	"github.com/yroffin/placard/internal/domain"
)

type aisleJSON struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	Column int    `json:"column"`
	Rank   int    `json:"rank"`
}

func toAisle(a domain.Aisle) aisleJSON {
	return aisleJSON{ID: a.ID, Name: a.Name, Column: a.Column, Rank: a.Rank}
}

func (a aisleJSON) domain(id string) domain.Aisle {
	return domain.Aisle{ID: id, Name: a.Name, Column: a.Column, Rank: a.Rank}
}

func (a API) aisles(e *core.RequestEvent) error {
	aisles, err := a.Arranging.Aisles(e.Request.Context())
	out := make([]aisleJSON, 0, len(aisles))
	for _, one := range aisles {
		out = append(out, toAisle(one))
	}
	return answer(e, out, err)
}

func (a API) createAisle(e *core.RequestEvent) error {
	var in aisleJSON
	if err := e.BindBody(&in); err != nil {
		return e.BadRequestError("", err)
	}
	aisle, err := a.Arranging.Create(e.Request.Context(), in.domain(""), nil)
	return answer(e, toAisle(aisle), err)
}

func (a API) updateAisle(e *core.RequestEvent) error {
	var in aisleJSON
	if err := e.BindBody(&in); err != nil {
		return e.BadRequestError("", err)
	}
	return answer(e, nil, a.Arranging.Update(e.Request.Context(), in.domain(e.Request.PathValue("id"))))
}

func (a API) deleteAisle(e *core.RequestEvent) error {
	return answer(e, nil, a.Arranging.Delete(e.Request.Context(), e.Request.PathValue("id")))
}

// placeItems takes the ID of an aisle, "" for the reserve, or a new aisle. It answers with the ID of
// the aisle.
func (a API) placeItems(e *core.RequestEvent) error {
	var in struct {
		ItemIDs []string   `json:"itemIds"`
		AisleID string     `json:"aisleId"`
		Aisle   *aisleJSON `json:"aisle"`
	}
	if err := e.BindBody(&in); err != nil {
		return e.BadRequestError("", err)
	}
	if in.Aisle != nil {
		aisle, err := a.Arranging.Create(e.Request.Context(), in.Aisle.domain(""), in.ItemIDs)
		return answer(e, map[string]string{"aisleId": aisle.ID}, err)
	}
	err := a.Arranging.Place(e.Request.Context(), in.ItemIDs, in.AisleID)
	return answer(e, map[string]string{"aisleId": in.AisleID}, err)
}

// stockProposal tells where the families of the reserve could stand. An aisle without ID would be new.
func (a API) stockProposal(e *core.RequestEvent) error {
	type family struct {
		ItemID string `json:"itemId"`
		Name   string `json:"name"`
		// OtherAisle is where the receipts tell otherwise, "" when they agree.
		OtherAisle string `json:"otherAisle"`
	}
	type stocked struct {
		aisleJSON
		Families []family `json:"families"`
	}
	proposal, err := a.Stocking.Propose(e.Request.Context())
	aisles, unknown := make([]stocked, 0, len(proposal.Aisles)), make([]family, 0, len(proposal.Unknown))
	for _, s := range proposal.Aisles {
		families := make([]family, 0, len(s.Families))
		for _, f := range s.Families {
			families = append(families, family{ItemID: f.Item.ID, Name: f.Item.Name, OtherAisle: f.OtherAisle})
		}
		aisles = append(aisles, stocked{toAisle(s.Aisle), families})
	}
	for _, i := range proposal.Unknown {
		unknown = append(unknown, family{ItemID: i.ID, Name: i.Name})
	}
	return answer(e, map[string]any{"aisles": aisles, "unknown": unknown}, err)
}

// stockAisles takes aisles, new without ID, each with the families to place. It answers with the IDs of those created.
func (a API) stockAisles(e *core.RequestEvent) error {
	var in struct {
		Aisles []struct {
			aisleJSON
			ItemIDs []string `json:"itemIds"`
		} `json:"aisles"`
	}
	if err := e.BindBody(&in); err != nil {
		return e.BadRequestError("", err)
	}
	chosen := make([]application.ChosenAisle, 0, len(in.Aisles))
	for _, one := range in.Aisles {
		chosen = append(chosen, application.ChosenAisle{Aisle: one.domain(one.ID), ItemIDs: one.ItemIDs})
	}
	created, err := a.Stocking.Stock(e.Request.Context(), chosen)
	return answer(e, map[string]any{"created": created}, err)
}

func (a API) reset(e *core.RequestEvent) error {
	return answer(e, nil, a.Arranging.Reset(e.Request.Context()))
}

func (a API) renameProduct(e *core.RequestEvent) error {
	var in struct {
		Name string `json:"name"`
	}
	if err := e.BindBody(&in); err != nil {
		return e.BadRequestError("", err)
	}
	return answer(e, nil, a.Arranging.RenameProduct(e.Request.Context(), e.Request.PathValue("id"), in.Name))
}

// moveProduct takes the ID of a family, or the name of a new one with its aisle, "" for the reserve.
// It answers with the ID of the family.
func (a API) moveProduct(e *core.RequestEvent) error {
	var in struct {
		ItemID  string `json:"itemId"`
		Family  string `json:"family"`
		AisleID string `json:"aisleId"`
	}
	if err := e.BindBody(&in); err != nil {
		return e.BadRequestError("", err)
	}
	ctx, id := e.Request.Context(), e.Request.PathValue("id")
	if in.ItemID != "" {
		item, err := a.Arranging.Join(ctx, id, in.ItemID)
		return answer(e, map[string]string{"itemId": item.ID}, err)
	}
	item, err := a.Arranging.Split(ctx, id, in.Family, in.AisleID)
	return answer(e, map[string]string{"itemId": item.ID}, err)
}
