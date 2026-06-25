package models

// Tag is a reusable, colour-coded label applied to contacts for fast filtering
// and segmentation (e.g. "VAT", "Large Taxpayer", "Defaulter"). Tags are stored
// denormalised as name slices on Contact for cheap reads, with this table as the
// catalogue that powers the tag picker and usage counts.
type Tag struct {
	BaseModel
	Name        string `json:"name"`
	Color       string `json:"color"` // hex, e.g. "#b91c1c"
	Description string `json:"description,omitempty"`
	// OwnerID "" means a shared/org tag; otherwise the staff member who created it.
	OwnerID    string `json:"owner_id,omitempty"`
	UsageCount int    `json:"usage_count"`
}
