package contacts

import (
	"context"

	"email-service-app/business/_cores/models"
	"email-service-app/business/crm/_shared/contracts"
)

// UseCase expands a saved audience (segment) into its current member contacts.
// Static segments resolve their frozen MemberIDs and paginate in-memory; dynamic
// segments run their stored Filter as a live, paginated contact query.
type UseCase struct {
	Segments contracts.SegmentRepo
	Contacts contracts.ContactRepo
}

// Execute loads the segment (ErrSegmentNotFound on a miss) and returns the
// requested page of member contacts plus the total membership count.
func (uc UseCase) Execute(ctx context.Context, in Input) (Output, error) {
	seg, err := uc.Segments.FindByID(ctx, in.SegmentID)
	if err != nil {
		return Output{}, err
	}

	page := in.Page
	if page < 1 {
		page = 1
	}
	limit := in.Limit
	if limit < 1 {
		limit = 20
	}

	if seg.Type == models.SegmentTypeStatic {
		cs, err := uc.Contacts.FindByIDs(ctx, seg.MemberIDs)
		if err != nil {
			return Output{}, err
		}
		total := int64(len(cs))

		start := (page - 1) * limit
		if start > len(cs) {
			start = len(cs)
		}
		end := start + limit
		if end > len(cs) {
			end = len(cs)
		}

		return Output{
			Contacts: cs[start:end],
			Total:    total,
			Page:     page,
			Limit:    limit,
		}, nil
	}

	cs, total, err := uc.Contacts.List(ctx, contracts.ContactQuery{
		OwnerID:     seg.OwnerID,
		Search:      seg.Filter.Search,
		Status:      seg.Filter.Status,
		ContactType: seg.Filter.ContactType,
		State:       seg.Filter.State,
		TaxOffice:   seg.Filter.TaxOffice,
		Channel:     seg.Filter.Channel,
		Tags:        seg.Filter.Tags,
		Page:        page,
		Limit:       limit,
	})
	if err != nil {
		return Output{}, err
	}

	return Output{Contacts: cs, Total: total, Page: page, Limit: limit}, nil
}
