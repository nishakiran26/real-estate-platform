package models

import (
	"database/sql/driver"
	"fmt"
)

// OptionalString is a string column that stores an empty value as SQL NULL.
//
// It exists for unique columns that are optional, such as a user's email: MySQL
// allows any number of NULLs under a unique index but only one empty string, so
// storing "" would let exactly one person register without an email. Reading
// NULL gives back "", so callers compare against "" as they would a plain string.
type OptionalString string

// Value implements driver.Valuer.
func (s OptionalString) Value() (driver.Value, error) {
	if s == "" {
		return nil, nil
	}
	return string(s), nil
}

// Scan implements sql.Scanner.
func (s *OptionalString) Scan(src any) error {
	switch v := src.(type) {
	case nil:
		*s = ""
	case string:
		*s = OptionalString(v)
	case []byte:
		*s = OptionalString(v)
	default:
		return fmt.Errorf("OptionalString: cannot scan %T", src)
	}
	return nil
}

// String returns the plain value.
func (s OptionalString) String() string { return string(s) }
