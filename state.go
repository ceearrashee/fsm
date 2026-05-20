package fsm

import (
	"database/sql/driver"
	"log"
)

type (
	// State represents a named FSM state as a string value, compatible with
	// database scanning and driver interfaces.
	State string
)

// Scan implements the sql.Scanner interface to read a state value from a database column.
//
// Parameters:
//   - value: the raw database value, expected to be []uint8 or string
//
// Returns:
//   - error: always nil; panics via log.Fatalf on unexpected types
func (s *State) Scan(value interface{}) error {
	var str string
	switch t := value.(type) {
	case []uint8:
		str = string([]byte(value.([]uint8)))
	case string:
		str = value.(string)
	default:
		log.Fatalf("Scan(): unexpected type: %T for %#v", t, value)
	}
	*s = State(str)
	return nil
}

// Value implements the driver.Valuer interface for database serialization.
//
// Returns:
//   - driver.Value: the state as a string, or nil if the receiver is nil
//   - error: always nil
func (s *State) Value() (driver.Value, error) {
	if s == nil {
		return nil, nil //nolint:nilnil
	}

	return string(*s), nil
}
