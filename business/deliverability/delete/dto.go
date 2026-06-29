package delete

// Input identifies the ledger row to remove by its email address — the ledger's natural
// key. The repo normalises it (lower-cased / trimmed) before matching, so it need not be
// pre-canonicalised by the caller.
type Input struct {
	Email string
}
