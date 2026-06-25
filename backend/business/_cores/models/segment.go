package models

// Segment is a saved audience: either a DYNAMIC query over the contact book
// (evaluated live from Filter, so it always reflects current data) or a STATIC
// list (an explicit, frozen set of contact ids). Segments are the bridge between
// the CRM and bulk messaging — a campaign can target "all VAT defaulters in Lagos"
// by reference, and the dispatch flow expands the segment to recipients.
type Segment struct {
	BaseModel
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	OwnerID     string `json:"owner_id,omitempty"`
	Type        string `json:"type"` // dynamic | static

	// Filter is evaluated for dynamic segments (ignored for static ones).
	Filter SegmentFilter `json:"filter"`
	// MemberIDs is the frozen membership for static segments (ignored for dynamic).
	MemberIDs []string `json:"member_ids,omitempty"`

	// MemberCount is a cached count refreshed when the segment is saved/evaluated.
	MemberCount int `json:"member_count"`
}

// SegmentFilter is the typed query a dynamic segment matches contacts against.
// All set fields are AND-combined; empty fields are ignored. Tags match if the
// contact carries ANY of the listed tags.
type SegmentFilter struct {
	Tags        []string `json:"tags,omitempty"`
	State       string   `json:"state,omitempty"`
	TaxOffice   string   `json:"tax_office,omitempty"`
	ContactType string   `json:"contact_type,omitempty"`
	Status      string   `json:"status,omitempty"`
	Channel     string   `json:"channel,omitempty"` // preferred_channel match
	Search      string   `json:"search,omitempty"`  // name/email/company/tin substring
}

const (
	SegmentTypeDynamic = "dynamic"
	SegmentTypeStatic  = "static"
)
