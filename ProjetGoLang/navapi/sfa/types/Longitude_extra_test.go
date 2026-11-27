package types_test

import (
	"navapi/internal/private_types"
	"navapi/sfa/types"
	"testing"
)

func TestLongitudeEquals(t *testing.T) {
	parse := func(s string) *types.Longitude {
		t.Helper()
		lon, err := types.LongitudeFromString(s)
		if err != nil {
			t.Fatalf("LongitudeFromString(%q) : %v", s, err)
		}
		return lon
	}

	for _, tc := range []struct {
		name string
		a, b string
		want bool
	}{
		{name: "identiques", a: "15E", b: "15E", want: true},
		{name: "ouest identiques", a: "15W", b: "15W", want: true},
		{name: "sens différents", a: "15E", b: "15W", want: false},
		{name: "valeurs différentes", a: "15E", b: "16E", want: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := parse(tc.a).Equals(parse(tc.b)); got != tc.want {
				t.Errorf("%s.Equals(%s) = %v, attendu %v", tc.a, tc.b, got, tc.want)
			}
		})
	}
}

func TestLongitudeInverseSens(t *testing.T) {
	lon := types.NewLongitude().SetDeg(30)

	if lon.InverseSens() != lon {
		t.Error("InverseSens() devrait retourner la longitude (chaînage)")
	}
	assertCoordinateNear(t, lon.Deg(), -30)

	lon.InverseSens()
	assertCoordinateNear(t, lon.Deg(), 30)
}

func TestLongitudeSetDegBeyondAntimeridianIsFolded(t *testing.T) {
	// Au-delà de 180°, on repasse de l'autre côté : 190°E => 170°W, 350°E => 10°W.
	for _, tc := range []struct {
		input float64
		want  float64
	}{
		{input: 180, want: 180},
		{input: 190, want: -170},
		{input: 350, want: -10},
	} {
		got := types.NewLongitude().SetDeg(tc.input)
		assertCoordinateNear(t, got.Deg(), tc.want)
	}
}

func TestLongitudeNormalisePanicsOnNegativeAngle(t *testing.T) {
	lon := types.NewLongitude().SetDeg(10)
	lon.Angle().SetDeg(-5) // l'angle interne ne doit jamais être négatif
	lon.Normalise()
	assertCoordinateNear(t, lon.Deg(), 5)

	lon.Angle().SetDeg(-190) // l'angle interne ne doit jamais être négatif
	lon.Normalise()
	assertCoordinateNear(t, lon.Deg(), -170)

	lon.SetSens(types.E)
	lon.Angle().SetDeg(190) // l'angle interne ne doit jamais être négatif
	lon.Normalise()
	assertCoordinateNear(t, lon.Deg(), -170)

	lon.Angle().SetDeg(190) // l'angle interne ne doit jamais être négatif
	lon.SetSens(types.W)
	lon.Normalise()
	assertCoordinateNear(t, lon.Deg(), 170)
}

func TestLongitudeSetAngleKeepsSignAsSens(t *testing.T) {
	lon := types.NewLongitude().SetAngle(private_types.NewAngle().SetDeg(-45))

	assertCoordinateNear(t, lon.Deg(), -45)
	assertCoordinateNear(t, lon.Angle().Deg(), 45)
}
