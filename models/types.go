// models/types.go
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
