package service_test

import (
	"testing"

	"navLib/internal/service"
)

func TestPublicAngleAPI(t *testing.T) {
	angle := service.NewAngle(15.5 * 3600)
	if got := angle.AsDeg(); got != 15.5 {
		t.Fatalf("AsDeg() = %v, want 15.5", got)
	}

	parsed, err := service.AngleFromString("20°")
	if err != nil {
		t.Fatalf("AngleFromString() error = %v", err)
	}
	if !parsed.EqualsInDeg(20) {
		t.Fatalf("AngleFromString() = %v degrees, want 20", parsed.AsDeg())
	}
}
