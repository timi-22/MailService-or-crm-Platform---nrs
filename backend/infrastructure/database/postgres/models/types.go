package models

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

// JSONB stores a map[string]interface{} as PostgreSQL JSONB.
type JSONB map[string]interface{}

func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

func (j *JSONB) Scan(v interface{}) error {
	if v == nil {
		*j = nil
		return nil
	}
	b, ok := v.([]byte)
	if !ok {
		return fmt.Errorf("JSONB.Scan: expected []byte, got %T", v)
	}
	return json.Unmarshal(b, j)
}

// JSONDoc stores an ARBITRARY JSON document (struct / pointer / slice) as a
// PostgreSQL JSONB column. Where JSONB is specifically a map, JSONDoc preserves
// whatever shape was marshalled into it — used for the typed RCS body and the
// segment filter, whose mappers json.Marshal the domain value into these bytes
// and json.Unmarshal it back. An empty/zero doc stores SQL NULL.
type JSONDoc []byte

func (d JSONDoc) Value() (driver.Value, error) {
	if len(d) == 0 {
		return nil, nil
	}
	return []byte(d), nil
}

func (d *JSONDoc) Scan(v interface{}) error {
	if v == nil {
		*d = nil
		return nil
	}
	b, ok := v.([]byte)
	if !ok {
		return fmt.Errorf("JSONDoc.Scan: expected []byte, got %T", v)
	}
	cp := make([]byte, len(b))
	copy(cp, b)
	*d = cp
	return nil
}

// StringSlice stores a []string as PostgreSQL JSONB.
type StringSlice []string

func (s StringSlice) Value() (driver.Value, error) {
	if s == nil {
		return "[]", nil
	}
	return json.Marshal(s)
}

func (s *StringSlice) Scan(v interface{}) error {
	if v == nil {
		*s = StringSlice{}
		return nil
	}
	b, ok := v.([]byte)
	if !ok {
		return fmt.Errorf("StringSlice.Scan: expected []byte, got %T", v)
	}
	return json.Unmarshal(b, s)
}
