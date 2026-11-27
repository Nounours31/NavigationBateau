package types_test

import (
	"math"
	"navapi/sfa/types"
	"testing"
	"time"
)

func TestVitesseConversions(t *testing.T) {
	v := types.NewVitesse().SetAsKnots(10)

	assertCoordinateNear(t, v.Knots(), 10)
	// 1 noeud = 1,852 km/h
	assertCoordinateNear(t, v.Kmh(), 10*1.852)

	if got := v.SetAsKmh(36).Kmh(); math.Abs(got-36.0) > 1e-9 {
		t.Errorf("SetAsKmh(36).Kmh() = %v, attendu 36", got)
	}
	// 36 km/h = 19,438... noeuds
	assertCoordinateNear(t, v.Knots(), 36/1.852)
	assertCoordinateNear(t, v.SetAsKmh(5).Kmh(), 5)
}

func TestVitesseDistanceOver(t *testing.T) {
	v := *types.NewVitesse().SetAsKnots(12)

	d := v.DistanceOver(30 * time.Minute)
	if math.Abs(d.Mn()-6) > 1e-9 {
		t.Errorf("DistanceOver(30 min) = %v Mn, attendu 6", d.Mn())
	}
	if got := v.DistanceOver(0); got != 0 {
		t.Errorf("DistanceOver(0) = %v, attendu 0", got)
	}
}

func TestVitesseString(t *testing.T) {
	v := types.NewVitesse().SetAsKnots(10)
	if got, want := v.String(), "10.00 kn [18.52 km/h]"; got != want {
		t.Errorf("String() = %q, attendu %q", got, want)
	}
}
