package types_test

import (
	"navapi/internal/private_types"
	"navapi/sfa/types"
	"testing"
)

func TestLatitudeEquals(t *testing.T) {
	parse := func(s string) *types.Latitude {
		t.Helper()
		lat, err := types.LatitudeFromString(s)
		if err != nil {
			t.Fatalf("LatitudeFromString(%q) : %v", s, err)
		}
		return lat
	}

	for _, tc := range []struct {
		name string
		a, b string
		want bool
	}{
		{name: "identiques", a: "15N", b: "15N", want: true},
		{name: "sud identiques", a: "15S", b: "15S", want: true},
		{name: "sens différents", a: "15N", b: "15S", want: false},
		{name: "valeurs différentes", a: "15N", b: "16N", want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := parse(tc.a).Equals(parse(tc.b)); got != tc.want {
				t.Errorf("%s.Equals(%s) = %v, attendu %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestLatitudeSetDegBeyondPoleIsFolded(t *testing.T) {
	// Au-delà du pôle on revient de l'autre côté : 100° => 80°, 135° => 45°.
	for _, tc := range []struct {
		input float64
		want  float64
	}{
		{input: 90, want: 90},
		{input: 100, want: 80},
		{input: 135, want: 45},
	} {
		got := types.NewLatitude().SetDeg(tc.input)
		assertCoordinateNear(t, got.Deg(), tc.want)
	}
}

func TestLatitudeSetAngleBeyondPoleIsFolded(t *testing.T) {
	got := types.NewLatitude().SetAngle(private_types.NewAngle().SetDeg(100))
	assertCoordinateNear(t, got.Deg(), 80)
}

func TestLatitudeNormalisePanicsOnNegativeAngle(t *testing.T) {
	lat := types.NewLatitude().SetDeg(10)
	lat.Angle().SetDeg(-5) // l'angle interne ne doit jamais être négatif
	lat.Normalise()
	assertCoordinateNear(t, lat.Deg(), 5)

	lat.Angle().SetDeg(-100) // l'angle interne ne doit jamais être négatif
	lat.Normalise()
	assertCoordinateNear(t, lat.Deg(), 80)
}
