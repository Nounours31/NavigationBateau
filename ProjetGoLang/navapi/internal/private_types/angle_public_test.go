package private_types_test

import (
	"navapi/internal/private_types"
	"testing"
)

func TestPublicAngleAPI(t *testing.T) {
	angle := private_types.NewAngle()
	angle.SetDeg(15.5)
	if got := angle.Deg(); got != 15.5 {
		t.Fatalf("AsDeg() = %v, want 15.5", got)
	}

	parsed, err := private_types.AngleFromString("20°")
	if err != nil {
		t.Fatalf("AngleFromString() error = %v", err)
	}
	if !parsed.EqualsFromDeg(20) {
		t.Fatalf("AngleFromString() = %v degrees, want 20", parsed.Deg())
	}
}
