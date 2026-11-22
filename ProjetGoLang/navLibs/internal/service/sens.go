package service

// Sens represents a cardinal direction.
type Sens string

// Value returns 1 for north and east, -1 for south and west, and 0 otherwise.
func (this Sens) Value() float64 {
	if this == Nord {
		return +1.0
	}
	if this == S {
		return -1.0
	}
	if this == E {
		return +1.0
	}
	if this == W {
		return -1.0
	}
	return 0.0
}

const (
	Nord Sens = "N"
	S    Sens = "S"
	E    Sens = "E"
	W    Sens = "W"
)
