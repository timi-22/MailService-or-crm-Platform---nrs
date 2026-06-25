package profileupdate

// Input carries the editable profile fields plus the authenticated user's id.
type Input struct {
	UserID    string
	Rank      string
	Unit      string
	TaxOffice string
	IsHead    string
}
