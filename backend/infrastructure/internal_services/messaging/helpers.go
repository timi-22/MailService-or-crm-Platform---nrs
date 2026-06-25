package messaging

import (
	"encoding/json"
	"strings"
	"unicode/utf8"
)

// Sanitise trims an overly long provider error / response body before it is
// persisted onto a MessageLog row (mirrors smtp.sanitiseError).
func Sanitise(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 500 {
		return s[:500] + " …(truncated)"
	}
	return s
}

// ExtractMessageID makes a best-effort attempt to pull a provider message id out
// of a gateway JSON response, trying the common key spellings. Adapters use it so
// a gateway's id is captured for delivery-receipt correlation without hard-coding
// one vendor's schema; an empty string is returned when none is found.
func ExtractMessageID(body []byte) string {
	var m map[string]interface{}
	if err := json.Unmarshal(body, &m); err != nil {
		return ""
	}
	for _, k := range []string{"message_id", "messageId", "messageID", "id", "msg_id", "reference", "ref"} {
		if v, ok := m[k]; ok {
			if s, ok := v.(string); ok && s != "" {
				return s
			}
		}
	}
	// Some gateways nest under a "data" / "result" object.
	for _, parent := range []string{"data", "result", "message"} {
		if nested, ok := m[parent].(map[string]interface{}); ok {
			for _, k := range []string{"message_id", "messageId", "id", "reference"} {
				if s, ok := nested[k].(string); ok && s != "" {
					return s
				}
			}
		}
	}
	return ""
}

// SMSSegmentCount returns how many SMS segments a body occupies, used for billing
// estimates on the MessageLog. A GSM-7 body fits 160 chars in one segment (153 per
// segment once concatenated); a body with any non-GSM character falls back to
// UCS-2 (70 single / 67 concatenated).
func SMSSegmentCount(text string) int {
	if text == "" {
		return 1
	}
	n := utf8.RuneCountInString(text)
	if isGSM7(text) {
		if n <= 160 {
			return 1
		}
		return (n + 152) / 153
	}
	if n <= 70 {
		return 1
	}
	return (n + 66) / 67
}

// isGSM7 reports whether every rune in s is in the GSM 03.38 default + extension
// set this estimate treats as single-byte. It is deliberately conservative: an
// unrecognised rune pushes the whole message to the UCS-2 (shorter) segment math.
func isGSM7(s string) bool {
	const base = "@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞ ÆæßÉ !\"#¤%&'()*+,-./0123456789:;<=>?¡ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÑÜ§¿abcdefghijklmnopqrstuvwxyzäöñüà"
	const ext = "^{}\\[~]|€"
	for _, r := range s {
		if !strings.ContainsRune(base, r) && !strings.ContainsRune(ext, r) {
			return false
		}
	}
	return true
}
