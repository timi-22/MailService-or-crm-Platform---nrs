package models

// RCS (Rich Communication Services) is the differentiator channel: unlike email
// (subject + HTML body) or SMS (one plain string), an RCS message is STRUCTURED
// rich content — a text bubble with suggestion chips, a single rich card, or a
// horizontal carousel of cards, each with media, a title/description and its own
// tappable suggestions. This file gives that content a TYPED domain shape (the
// reference notification-service left it an opaque map), so RCS templates,
// validation, param-merging and the gateway payload are all first-class.

// RCSContentType discriminates the three payload shapes the composer/templating
// and the gateway adapter branch on.
type RCSContentType string

const (
	RCSText     RCSContentType = "text"      // a text bubble, optionally with reply/action chips
	RCSRichCard RCSContentType = "rich_card" // one standalone card
	RCSCarousel RCSContentType = "carousel"  // 2–10 cards swiped horizontally
)

// RCSMessage is the full typed RCS payload carried by a template body and by a
// dispatched job. Exactly one of Text / RichCard / Carousel is populated per
// ContentType. Suggestions on the message itself attach to the text bubble.
type RCSMessage struct {
	ContentType RCSContentType  `json:"content_type"`
	Text        string          `json:"text,omitempty"`
	RichCard    *RCSCard        `json:"rich_card,omitempty"`
	Carousel    []RCSCard       `json:"carousel,omitempty"`
	Suggestions []RCSSuggestion `json:"suggestions,omitempty"`
}

// RCSCard is one rich card: an optional media banner above a title/description,
// with up to four tappable suggestions beneath it.
type RCSCard struct {
	Title       string          `json:"title"`
	Description string          `json:"description,omitempty"`
	Media       *RCSMedia       `json:"media,omitempty"`
	Suggestions []RCSSuggestion `json:"suggestions,omitempty"`
}

// RCSMedia is the image/video banner on a card. Height is the RBM thumbnail
// sizing hint; AltText is the accessibility fallback.
type RCSMedia struct {
	URL     string `json:"url"`
	Height  string `json:"height,omitempty"` // SHORT | MEDIUM | TALL
	AltText string `json:"alt_text,omitempty"`
}

// RCS media height hints (RBM card banner sizing).
const (
	RCSMediaShort  = "SHORT"
	RCSMediaMedium = "MEDIUM"
	RCSMediaTall   = "TALL"
)

// RCSSuggestionType splits the two chip kinds: a quick reply (sends PostbackData
// back to us when tapped) versus an action (opens a URL, dials, shows a map).
type RCSSuggestionType string

const (
	RCSSuggestionReply  RCSSuggestionType = "reply"
	RCSSuggestionAction RCSSuggestionType = "action"
)

// RCSSuggestion is a tappable chip. Text is the visible label (≤25 chars on most
// handsets); PostbackData is the opaque token returned for reply chips; Action is
// populated only for action chips.
type RCSSuggestion struct {
	Type         RCSSuggestionType `json:"type"`
	Text         string            `json:"text"`
	PostbackData string            `json:"postback_data,omitempty"`
	Action       *RCSAction        `json:"action,omitempty"`
}

// RCSActionKind enumerates the device capabilities an action chip can trigger.
type RCSActionKind string

const (
	RCSActionOpenURL       RCSActionKind = "open_url"
	RCSActionDial          RCSActionKind = "dial"
	RCSActionViewLocation  RCSActionKind = "view_location"
	RCSActionShareLocation RCSActionKind = "share_location"
)

// RCSAction is the payload behind an action suggestion. Only the fields relevant
// to Kind are set (URL for open_url, PhoneNumber for dial, lat/long for a map).
type RCSAction struct {
	Kind        RCSActionKind `json:"kind"`
	URL         string        `json:"url,omitempty"`
	PhoneNumber string        `json:"phone_number,omitempty"`
	Latitude    float64       `json:"latitude,omitempty"`
	Longitude   float64       `json:"longitude,omitempty"`
	Label       string        `json:"label,omitempty"`
}

// Validate checks the structural invariants the gateway requires, returning a
// human-readable reason on the first violation (empty string == valid). It is the
// shared guard for both RCS template creation and RCS dispatch.
func (m RCSMessage) Validate() string {
	switch m.ContentType {
	case RCSText:
		if m.Text == "" {
			return "rcs text content cannot be empty"
		}
		if len(m.Suggestions) > 11 {
			return "rcs text supports at most 11 suggestions"
		}
	case RCSRichCard:
		if m.RichCard == nil {
			return "rcs rich_card content is required"
		}
		if r := validateCard(*m.RichCard); r != "" {
			return r
		}
	case RCSCarousel:
		if len(m.Carousel) < 2 {
			return "rcs carousel requires at least 2 cards"
		}
		if len(m.Carousel) > 10 {
			return "rcs carousel supports at most 10 cards"
		}
		for i := range m.Carousel {
			if r := validateCard(m.Carousel[i]); r != "" {
				return r
			}
		}
	default:
		return "unknown rcs content_type: " + string(m.ContentType)
	}
	return ""
}

func validateCard(c RCSCard) string {
	if c.Title == "" {
		return "rcs card title is required"
	}
	if len(c.Suggestions) > 4 {
		return "an rcs card supports at most 4 suggestions"
	}
	return ""
}

// PreviewSummary renders a short human label for list/log views where the full
// structured payload would be noise (e.g. "Rich card: Payment due").
func (m RCSMessage) PreviewSummary() string {
	switch m.ContentType {
	case RCSText:
		return m.Text
	case RCSRichCard:
		if m.RichCard != nil {
			return "Rich card: " + m.RichCard.Title
		}
		return "Rich card"
	case RCSCarousel:
		return "Carousel (" + itoa(len(m.Carousel)) + " cards)"
	default:
		return string(m.ContentType)
	}
}

// itoa is a tiny stdlib-free int->string helper so this domain file keeps its
// import set empty (matching the other _cores models). Values here are small
// (suggestion/card counts), so the simple loop is sufficient.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		buf[i] = '-'
	}
	return string(buf[i:])
}
