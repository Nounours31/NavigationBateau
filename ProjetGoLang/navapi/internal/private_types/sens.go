package private_types

import (
	"encoding/json"
	"fmt"
)

// Sens represents a cardinal direction.
type Sens string

// Value returns 1 for north and east, -1 for south and west, and 0 otherwise.
func (this Sens) Value() float64 {
	if this == Nord {
		return +1.0
	}
	if this == Sud {
		return -1.0
	}
	if this == Est {
		return +1.0
	}
	if this == West {
		return -1.0
	}
	return 0.0
}

func (this Sens) String() string {
	if this == Nord {
		return "N"
	}
	if this == Sud {
		return "S"
	}
	if this == Est {
		return "E"
	}
	if this == West {
		return "W"
	}
	return "X"
}

const (
	Nord Sens = "N"
	Sud  Sens = "S"
	Est  Sens = "E"
	West Sens = "W"
)

func (s Sens) MarshalJSON() ([]byte, error) {
	switch s {
	case Nord, Sud, Est, West:
		return json.Marshal(string(s))
	default:
		return nil, fmt.Errorf("sens invalide : %q", s)
	}
}

func (s *Sens) UnmarshalJSON(data []byte) error {
	var value string
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}

	parsed := Sens(value)
	switch parsed {
	case Nord, Sud, Est, West:
		*s = parsed
		return nil
	default:
		return fmt.Errorf("sens invalide : %q", value)
	}
}
