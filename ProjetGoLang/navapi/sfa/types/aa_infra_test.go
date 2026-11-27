package types_test

import (
	"math"
	"testing"
)

const (
	tolerance = 1e-9
)

func assertCoordinateNear(t *testing.T, got, want float64) {
	t.Helper()
	if math.IsNaN(got) || math.IsInf(got, 0) || math.Abs(got-want) > 1e-9 {
		t.Errorf("valeur = %v, attendu %v", got, want)
	}
}
