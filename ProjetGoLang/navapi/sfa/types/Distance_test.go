package types_test

import (
	"fmt"
	"math"
	"testing"

	"navapi/sfa/types"
)

func assertDistanceNear(t *testing.T, got, want float64) {
	t.Helper()

	if math.IsNaN(got) || math.IsInf(got, 0) || math.Abs(got-want) > tolerance {
		t.Errorf("valeur = %v, attendu %v", got, want)
	}
}

func assertDistanceNear2(t *testing.T, got, want float64) {
	t.Helper()
	if got-want > tolerance || want-got > tolerance {
		t.Errorf("valeur = %v, attendu %v", got, want)
	}
}

func TestNewDistance(t *testing.T) {
	distance := types.NewDistance()
	if distance == nil {
		t.Fatal("NewDistance() a retourné nil")
	}
	if *distance != 0 {
		t.Errorf("valeur initiale = %v, attendu 0", *distance)
	}
}

func TestDistanceSetAsKm(t *testing.T) {
	var distance types.Distance

	got := distance.SetAsKm(10.5)
	if got != &distance {
		t.Fatal("SetAsKm doit retourner le pointeur sur la distance")
	}
	assertDistanceNear(t, distance.Km(), 10.5)
}

func TestDistanceSetAsMn(t *testing.T) {
	var distance types.Distance

	distance.SetAsMn(2)
	assertDistanceNear(t, distance.Mn(), 2)
	assertDistanceNear(t, distance.Km(), 3.704)
}

func TestDistanceKm(t *testing.T) {
	distance := types.Distance(12345)
	assertDistanceNear(t, distance.Km(), 12.345)
}

func TestDistanceMn(t *testing.T) {
	distance := types.Distance(3704)
	assertDistanceNear(t, distance.Mn(), 2)
}

func TestDistanceString(t *testing.T) {
	distance := types.Distance(1852)

	const want = "1.00 Mn [1.85 km]"
	if got := distance.String(); got != want {
		t.Errorf("String() = %q, attendu %q", got, want)
	}
}

func TestDistanceSettersEdgeCases(t *testing.T) {
	for _, value := range []float64{0, -2.5} {
		t.Run(fmt.Sprintf("km_%v", value), func(t *testing.T) {
			var distance types.Distance
			if got := distance.SetAsKm(value); got != &distance {
				t.Fatal("SetAsKm doit retourner le pointeur sur la distance")
			}
			assertDistanceNear(t, distance.Km(), value)
		})

		t.Run(fmt.Sprintf("mn_%v", value), func(t *testing.T) {
			var distance types.Distance
			if got := distance.SetAsMn(value); got != &distance {
				t.Fatal("SetAsMn doit retourner le pointeur sur la distance")
			}
			assertDistanceNear(t, distance.Mn(), value)
			assertDistanceNear(t, distance.Km(), value*1.852)
		})
	}
}

func TestDistanceConversionsEdgeCases(t *testing.T) {
	for _, tc := range []struct {
		name     string
		distance types.Distance
		km       float64
		mn       float64
	}{
		{name: "zero"},
		{name: "negative", distance: -3704, km: -3.704, mn: -2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			assertDistanceNear(t, tc.distance.Km(), tc.km)
			assertDistanceNear(t, tc.distance.Mn(), tc.mn)
		})
	}
}

func TestDistanceStringEdgeCases(t *testing.T) {
	for _, tc := range []struct {
		name     string
		distance types.Distance
		want     string
	}{
		{name: "negative", distance: -1852, want: "-1.00 Mn [-1.85 km]"},
		{name: "rounding", distance: 1499, want: "0.81 Mn [1.50 km]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.distance.String(); got != tc.want {
				t.Errorf("String() = %q, attendu %q", got, tc.want)
			}
		})
	}
}
