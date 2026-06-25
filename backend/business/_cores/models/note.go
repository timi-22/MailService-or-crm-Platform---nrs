package models

// Note is a free-text annotation a staff member attaches to a Contact — call
// summaries, context, reminders. Notes are the human memory of the relationship;
// they are distinct from Activity (the auto-generated event stream): a note is
// authored deliberately, an activity is recorded as a side effect.
type Note struct {
	BaseModel
	ContactID string `json:"contact_id"`
	AuthorID  string `json:"author_id"`
	AuthorTag string `json:"author_tag"` // human label (name/email)
	Body      string `json:"body"`
	Pinned    bool   `json:"pinned"`
}
