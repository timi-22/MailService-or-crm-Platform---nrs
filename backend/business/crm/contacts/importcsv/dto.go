package importcsv

// Row is one parsed CSV record to import.
type Row struct {
	FullName    string
	Email       string
	Phone       string
	TIN         string
	Company     string
	Title       string
	TaxOffice   string
	State       string
	ContactType string
	Status      string
}

// Input is the batch of rows plus the importing staff member's tag.
type Input struct {
	Rows     []Row
	ActorTag string
}

// Output reports how many contacts were inserted.
type Output struct {
	Imported int
}
